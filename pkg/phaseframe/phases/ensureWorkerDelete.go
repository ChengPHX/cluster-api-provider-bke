/******************************************************************
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 ******************************************************************/

package phases

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/pkg/errors"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/wait"
	kubedrain "k8s.io/kubectl/pkg/drain"
	"k8s.io/utils/pointer"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	"sigs.k8s.io/cluster-api/util"
	"sigs.k8s.io/cluster-api/util/conditions"
	ctrl "sigs.k8s.io/controller-runtime"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/capbke/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/kube"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/mergecluster"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe/phaseutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/statusmanage"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/capbke"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/capbke/constant"
	l "gopkg.openfuyao.cn/cluster-api-provider-bke/utils/capbke/log"
)

const (
	EnsureWorkerDeleteName confv1beta1.BKEClusterPhase = "EnsureWorkerDelete"
)

type EnsureWorkerDelete struct {
	phaseframe.BasePhase
	machinesAndNodesToDelete     map[string]phaseutil.MachineAndNode
	machinesAndNodesToWaitDelete map[string]phaseutil.MachineAndNode
}

func NewEnsureWorkerDelete(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	ctx.Log.NormalLogger = l.Named(EnsureWorkerDeleteName.String())
	base := phaseframe.NewBasePhase(ctx, EnsureWorkerDeleteName)
	return &EnsureWorkerDelete{
		BasePhase:                    base,
		machinesAndNodesToWaitDelete: make(map[string]phaseutil.MachineAndNode),
		machinesAndNodesToDelete:     make(map[string]phaseutil.MachineAndNode),
	}
}

func (e *EnsureWorkerDelete) Execute() (_ ctrl.Result, err error) {
	res, err := e.reconcileWorkerDelete()
	if err != nil {
		return res, err
	}
	return res, e.waitWorkerDelete()
}

func (e *EnsureWorkerDelete) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) (needExecute bool) {
	if !e.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}

	// 获取需要删除的worker节点
	nodes := phaseutil.GetNeedDeleteWorkerNodes(new)
	if nodes.Length() == 0 {
		return false
	}
	e.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}

func (e *EnsureWorkerDelete) reconcileWorkerDelete() (req ctrl.Result, err error) {
	ctx, c, bkeCluster, _, log := e.Ctx.Untie()
	nodes := phaseutil.GetNeedDeleteWorkerNodes(bkeCluster)

	log.Info(constant.WorkerDeletingReason, "Start delete worker nodes process")
	log.Info(constant.WorkerDeletingReason, "Check whether the node has been associated with a Machine to avoid duplicate deletion")

	nodesInfos := []string{}
	nodesCount := 0
	// machineName -> machineAndNode
	machineToNodeDeleteMap := map[string]phaseutil.MachineAndNode{}
	machineToNodeWaitDeleteMap := map[string]phaseutil.MachineAndNode{}

	// 遍历所有需要删除的节点，如果节点已经被删除了，需要从status中删除
	log.Debug("get associated machine for nodes, to avoid duplicate deletion")
	for _, node := range nodes {
		// 正常应该是能够找到machine的，如果找不到，说明节点已经被删除了，需要从status中删除
		if machine, err := phaseutil.NodeToMachine(ctx, c, bkeCluster, node); err != nil {
			log.Warn(constant.WorkerDeletedReason, "Node %s has not been associated with a Machine, skip delete it", phaseutil.NodeInfo(node))
			// 如果节点已经在status中，但是没有关联machine，需要从status中删除
			bkeCluster.RemoveNodeState(node.IP)
			// 将节点从状态管理器中删除
			statusmanage.BKEClusterStatusManager.RemoveSingleNodeStatusCache(bkeCluster, node.IP)
			// remove node from AppointmentDeletedNodesAnnotationKey
			patchFunc := func(cluster *bkev1beta1.BKECluster) {
				phaseutil.RemoveAppointmentDeletedNodes(cluster, node.IP)
			}
			if err = mergecluster.SyncStatusUntilComplete(c, bkeCluster, patchFunc); err != nil {
				log.Error(constant.WorkerJoinedReason, "Sync status failed. err: %v", err)
				return ctrl.Result{}, err
			}
		} else {
			if machine.Status.Phase == string(clusterv1.MachinePhaseDeleting) {
				log.Info(constant.WorkerDeletingReason, "node %s is in deleting phase, need wait to delete", phaseutil.NodeInfo(node))
				machineToNodeWaitDeleteMap[machine.Name] = phaseutil.MachineAndNode{Machine: machine, Node: node}
				continue
			}
			if machine.Status.Phase == string(clusterv1.MachinePhaseDeleted) {
				log.Info(constant.WorkerDeletedReason, "node %s is in deleted phase, skip delete it", phaseutil.NodeInfo(node))
				continue
			}
			nodesInfos = append(nodesInfos, phaseutil.NodeInfo(node))
			nodesCount++
			machineToNodeDeleteMap[machine.Name] = phaseutil.MachineAndNode{Machine: machine, Node: node}
		}
	}

	// for wait
	e.machinesAndNodesToWaitDelete = machineToNodeWaitDeleteMap

	// 如果没有需要删除的节点，直接返回
	if nodesCount == 0 {
		log.Info(constant.WorkerDeleteSucceedReason, "No worker nodes need to be deleted")
		return ctrl.Result{}, nil
	}

	log.Info(constant.WorkerDeletingReason, "%d nodes need to deleted, nodes: %v", nodesCount, strings.Join(nodesInfos, ", "))
	log.Debug("get machine deployment")
	scope, err := phaseutil.GetClusterAPIAssociateObjs(ctx, c, e.Ctx.Cluster)
	if err != nil || scope.MachineDeployment == nil {
		log.Error(constant.WorkerDeleteFailedReason, "Get cluster-api associate objs failed. err: %v", err)
		// cluster api object error, no need to continue
		return ctrl.Result{}, err
	}

	// 暂停 MachineDeployment的运行，以便我们能设置注释指定删除某些节点
	log.Debug("pause machine deployment")
	if err = phaseutil.PauseClusterAPIObj(ctx, c, scope.MachineDeployment); err != nil {
		log.Error(constant.WorkerDeleteFailedReason, "Pause MachineDeployment failed. err: %v", err)
		return ctrl.Result{}, err
	}
	log.Debug("Pause MachineDeployment success")

	specCopy := scope.MachineDeployment.Spec.DeepCopy()
	currentReplicas := specCopy.Replicas
	// 如果节点删除过程中出现异常，需要将节点数量恢复到删除前的状态
	defer func() {
		if err != nil {
			log.Debug(constant.WorkerDeleteFailedReason, "Rollback: scale up MachineDeployment replicas to %d.", *currentReplicas)
			scope.MachineDeployment.Spec.Replicas = currentReplicas
			if err := phaseutil.ResumeClusterAPIObj(ctx, c, scope.MachineDeployment); err != nil {
				log.Error(constant.WorkerDeleteFailedReason, "Rollback MachineDeployment replicas failed. err: %v", err)
			}
		}
	}()

	canNotDeleteMachinesAndNodes := map[string]phaseutil.MachineAndNode{}

	clientSet, dynamicClient, _ := kube.GetTargetClusterClient(ctx, c, bkeCluster)
	drainer := phaseutil.NewDrainer(ctx, clientSet, dynamicClient, true, log)
	// 缩容前对节点进行驱逐(dry-run)，代替cluster-api的驱逐功能为了获取日志，将驱逐成功的node保留到machineToNodeDeleteMap
	for machineName, machineAndNode := range machineToNodeDeleteMap {
		remoteNode, err := phaseutil.GetRemoteNodeByBKENode(ctx, clientSet, machineAndNode.Node)
		if err != nil {
			if apierrors.IsNotFound(err) {
				// 找不到也需要删除
				log.Warn(constant.WorkerDeleteFailedReason, "Node %s not found in remote cluster, delete directly", phaseutil.NodeInfo(machineAndNode.Node))
				continue
			}
			//todo 这种情况需要考虑下，先让后面能删除的先删除
			bkeCluster.SetNodeStateWithMessage(machineAndNode.Node.IP, bkev1beta1.NodeDeleteFailed, "Failed to get node from remote cluster")
			canNotDeleteMachinesAndNodes[machineName] = machineAndNode
			delete(machineToNodeDeleteMap, machineName)
			log.Warn(constant.WorkerDeleteFailedReason, "unable to get remote node %q, err: %v", phaseutil.NodeInfo(machineAndNode.Node), err)
		}

		// drain
		podsList, errs := drainer.GetPodsForDeletion(remoteNode.Name)
		if errs != nil {
			bkeCluster.SetNodeStateWithMessage(machineAndNode.Node.IP, bkev1beta1.NodeDeleteFailed, "Failed to get need evict pods")
			log.Warn(constant.WorkerDeleteFailedReason, "unable to drain remote node %q, err: %v", phaseutil.NodeInfo(machineAndNode.Node), errs)
			canNotDeleteMachinesAndNodes[machineName] = machineAndNode
			delete(machineToNodeDeleteMap, machineName)
		}

		podsWaitForEvict := []string{}
		for _, pod := range podsList.Pods() {
			podsWaitForEvict = append(podsWaitForEvict, utils.ClientObjNS(&pod))
		}
		log.Info(constant.WorkerDeletingReason, "All of %d pods need to be drained from node %s, pods: %v", len(podsList.Pods()), remoteNode.Name, strings.Join(podsWaitForEvict, ", "))

		if err := kubedrain.RunNodeDrain(drainer, remoteNode.Name); err != nil {
			// todo 驱逐失败时则不删除了报错就好了，先让后面能删除的先删除
			bkeCluster.SetNodeStateWithMessage(machineAndNode.Node.IP, bkev1beta1.NodeDeleteFailed, "Failed to drain remote node")
			log.Warn(constant.WorkerDeleteFailedReason, "unable to drain remote node %q, err: %v", phaseutil.NodeInfo(machineAndNode.Node), err)
			canNotDeleteMachinesAndNodes[machineName] = machineAndNode
			delete(machineToNodeDeleteMap, machineName)
		}
	}

	// 标记需要删除的节点关联的machine,将标记成功的machine保留到machineToNodeDeleteMap
	log.Debug("mark machine for deletion")
	for machineName, machineAndNode := range machineToNodeDeleteMap {
		machine := machineAndNode.Machine
		if err = phaseutil.MarkMachineForDeletion(ctx, c, machine); err != nil {
			log.Error(constant.WorkerDeleteFailedReason, "Can't delete node %s", phaseutil.NodeInfo(machineAndNode.Node))
			log.Error(constant.WorkerDeleteFailedReason, "Mark machine %s for deletion failed. err: %v", utils.ClientObjNS(machine), err)
			canNotDeleteMachinesAndNodes[machineName] = machineAndNode
			delete(machineToNodeDeleteMap, machineName)
			bkeCluster.SetNodeStateWithMessage(machineAndNode.Node.IP, bkev1beta1.NodeDeleteFailed, "Failed to mark acssociated machine for deletion")
		}
	}

	// need requeue
	if len(canNotDeleteMachinesAndNodes) > 0 {
		req = ctrl.Result{RequeueAfter: 10 * time.Second}
	}

	// 如果没有需要删除的节点，直接返回
	if len(machineToNodeDeleteMap) == 0 {
		log.Info(constant.WorkerDeleteFailedReason, "Some nodes cannot be completely deleted")
		return ctrl.Result{}, errors.Errorf("some nodes cannot be completely deleted")
	}

	e.machinesAndNodesToDelete = machineToNodeDeleteMap

	// 缩容MachineDeployment的副本数，以便删除节点
	exceptReplicas := *currentReplicas - int32(len(machineToNodeDeleteMap))
	// 无论如何 md的副本数都不能为负数
	if exceptReplicas < 0 {
		exceptReplicas = 0
	}
	scope.MachineDeployment.Spec.Replicas = &exceptReplicas

	log.Info(constant.WorkerDeletingReason, "Scale down MachineDeployment replicas to %d.", exceptReplicas)

	// 重新启动并更新MachineDeployment副本数
	if err = phaseutil.ResumeClusterAPIObj(ctx, c, scope.MachineDeployment); err != nil {
		log.Error(constant.WorkerJoinFailedReason, "Scale down MachineDeployment replicas failed. err: %v", err)
		// cluster api object error, no need to continue
		return req, err
	}

	return req, nil
}

func (e *EnsureWorkerDelete) waitWorkerDelete() (err error) {
	machinesAndNodesToWaitDelete := e.machinesAndNodesToWaitDelete
	if len(e.machinesAndNodesToDelete) != 0 && e.machinesAndNodesToDelete != nil {
		for k, v := range e.machinesAndNodesToDelete {
			machinesAndNodesToWaitDelete[k] = v
		}
	}
	if len(machinesAndNodesToWaitDelete) == 0 || machinesAndNodesToWaitDelete == nil {
		return nil
	}

	ctx, c, bkeCluster, _, log := e.Ctx.Untie()
	successDeletedNode := map[string]confv1beta1.Node{}
	ctxTimeout, cancel := context.WithTimeout(ctx, 4*time.Minute)
	defer cancel()
	err = wait.PollImmediateUntil(2*time.Second, func() (done bool, err error) {
		for machineName, machineWithNode := range machinesAndNodesToWaitDelete {
			if _, ok := successDeletedNode[machineName]; ok {
				continue
			}
			machine := machineWithNode.Machine
			if err = c.Get(ctx, util.ObjectKey(machine), machine); err != nil {
				if apierrors.IsNotFound(err) {
					log.Info(constant.WorkerDeleteSucceedReason, "Machine %s has been deleted", utils.ClientObjNS(machine))
					successDeletedNode[machineName] = machineWithNode.Node
					continue
				}
				log.Error(constant.WorkerDeleteFailedReason, "Get machine %s failed. err: %v", utils.ClientObjNS(machine), err)
				return false, err
			}

			drainCondition := conditions.Get(machine, clusterv1.DrainingSucceededCondition)
			if drainCondition != nil && drainCondition.Status == corev1.ConditionFalse {
				if drainCondition.Reason == clusterv1.DrainingFailedReason {
					log.Warn(drainCondition.Reason, "node: %s %s", phaseutil.NodeInfo(machineWithNode.Node), drainCondition.Message)
				} else {
					log.Info(drainCondition.Reason, "node: %s %s", phaseutil.NodeInfo(machineWithNode.Node), drainCondition.Message)
				}
			}

			volumeDetachCondition := conditions.Get(machine, clusterv1.VolumeDetachSucceededCondition)
			if volumeDetachCondition != nil && volumeDetachCondition.Status == corev1.ConditionFalse {
				log.Info(volumeDetachCondition.Reason, "node: %s %s", phaseutil.NodeInfo(machineWithNode.Node), volumeDetachCondition.Message)
			}

			nodeHealthyCondition := conditions.Get(machine, clusterv1.MachineNodeHealthyCondition)
			if nodeHealthyCondition != nil && nodeHealthyCondition.Status == corev1.ConditionFalse {
				if nodeHealthyCondition.Reason == clusterv1.DeletionFailedReason {
					log.Warn(nodeHealthyCondition.Reason, "node: %s %s", phaseutil.NodeInfo(machineWithNode.Node), nodeHealthyCondition.Message)
				} else {
					log.Info(nodeHealthyCondition.Reason, "node: %s %s", phaseutil.NodeInfo(machineWithNode.Node), nodeHealthyCondition.Reason)
				}
			}

		}
		if len(successDeletedNode) != len(machinesAndNodesToWaitDelete) {
			return false, nil
		}
		return true, nil
	}, ctxTimeout.Done())

	if errors.Is(err, wait.ErrWaitTimeout) {
		return errors.Errorf("Wait worker node delete failed")
	}
	if err != nil {
		return err
	}
	log.Info(constant.WorkerDeleteSucceedReason, "Worker nodes delete success")

	if len(successDeletedNode) != 0 {
		log.Info(constant.WorkerDeletedReason, "Attempt to clean the legacy daemonset pod of the removed node")
		remoteClient, err := kube.NewRemoteClientByBKECluster(ctx, c, e.Ctx.BKECluster)
		if err != nil {
			log.Warn(constant.WorkerDeletedReason, "Get remote client failed. err: %v", err)
			return nil
		}

		clientSet, _ := remoteClient.KubeClient()
		for _, node := range successDeletedNode {
			// 顺便从bkecluster中删除节点
			bkeCluster.RemoveNodeState(node.IP)
			// 将节点从状态管理器中删除
			statusmanage.BKEClusterStatusManager.RemoveSingleNodeStatusCache(bkeCluster, node.IP)

			nodeName := node.Hostname
			// list all pods in the node
			pods, err := clientSet.CoreV1().Pods("").List(ctx, metav1.ListOptions{
				FieldSelector: fmt.Sprintf("spec.nodeName=%s", nodeName),
			})
			if err != nil {
				log.Warn(constant.WorkerDeletedReason, "List pods in node %s failed. err: %v", nodeName, err)
				continue
			}
			for _, pod := range pods.Items {
				// force delete the pod
				err = clientSet.CoreV1().Pods(pod.Namespace).Delete(ctx, pod.Name, metav1.DeleteOptions{
					GracePeriodSeconds: pointer.Int64(0),
				})
				if err != nil {
					log.Warn(constant.WorkerDeletedReason, "Delete pod %s failed. err: %v", utils.ClientObjNS(&pod), err)
					continue
				}
			}
		}
		return mergecluster.SyncStatusUntilComplete(c, bkeCluster)
	}
	return nil
}
