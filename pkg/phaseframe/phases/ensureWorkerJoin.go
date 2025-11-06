/******************************************************************
 * Copyright (c) 2024 Bocloud Technologies Co., Ltd.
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
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	bkenode "gopkg.openfuyao.cn/bkecommon/cluster/node"
	"k8s.io/apimachinery/pkg/util/wait"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
	"sigs.k8s.io/cluster-api/util/conditions"
	ctrl "sigs.k8s.io/controller-runtime"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/mergecluster"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe/phaseutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/clusterutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
)

const (
	EnsureWorkerJoinName confv1beta1.BKEClusterPhase = "EnsureWorkerJoin"
)

type EnsureWorkerJoin struct {
	phaseframe.BasePhase
	nodesToJoin bkenode.Nodes
}

func NewEnsureWorkerJoin(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	base := phaseframe.NewBasePhase(ctx, EnsureWorkerJoinName)
	return &EnsureWorkerJoin{BasePhase: base}
}

func (e *EnsureWorkerJoin) Execute() (_ ctrl.Result, err error) {
	if err = e.reconcileWorkerJoin(); err != nil {
		return ctrl.Result{}, err
	}
	return ctrl.Result{}, nil
}

func (e *EnsureWorkerJoin) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) (needExecute bool) {
	if !e.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}

	// cluster没有初始化的condition，不需要执行
	if err := e.Ctx.RefreshCtxCluster(); err == nil {
		if !conditions.IsTrue(e.Ctx.Cluster, clusterv1.ControlPlaneInitializedCondition) {
			return false
		}
	}

	nodes := phaseutil.GetNeedJoinWorkerNodes(new)
	if nodes.Length() == 0 {
		return false
	}

	e.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}

func (e *EnsureWorkerJoin) getExceptJoinNodes() bkenode.Nodes {
	_, _, bkeCluster, _, log := e.Ctx.Untie()
	nodes := phaseutil.GetNeedJoinWorkerNodes(bkeCluster)
	exceptJoinNodes := bkenode.Nodes{}
	for _, node := range nodes {
		// 检查是否需要跳过该节点
		if bkeCluster.GetNodeStateNeedSkip(node.IP) {
			log.Info(constant.WorkerNodeSkipReason, "Node is marked as skip, skip join node. node: %v", phaseutil.NodeInfo(node))
			continue
		}
		if !bkeCluster.GetNodeStateFlag(node.IP, bkev1beta1.NodeEnvFlag) || !bkeCluster.GetNodeStateFlag(node.IP, bkev1beta1.NodeAgentReadyFlag) {
			continue
		}
		exceptJoinNodes = append(exceptJoinNodes, node)
	}
	return exceptJoinNodes
}

func (e *EnsureWorkerJoin) reconcileWorkerJoin() error {

	ctx, c, bkeCluster, _, log := e.Ctx.Untie()

	if conditions.IsFalse(e.Ctx.Cluster, clusterv1.ControlPlaneInitializedCondition) {
		log.Warn(constant.MasterNotInitReason, "master is not initialized, skip join worker nodes process")
		return nil
	}

	exceptJoinNodes := e.getExceptJoinNodes()
	if exceptJoinNodes.Length() == 0 {
		return nil
	}

	bkeNodes := bkenode.Nodes(bkeCluster.Spec.ClusterConfig.Nodes)

	log.Info(constant.WorkerJoiningReason, "Start join worker nodes process")
	log.Info(constant.WorkerJoiningReason, "Check whether the node has been associated with a Machine to avoid duplicate creation")
	// step 1 get machine ,to avoid duplicate creation
	nodesInfos, nodesCount, err2 := e.getJoinableNodesInfo(exceptJoinNodes)
	if err2 != nil {
		return err2
	}

	if clusterutil.IsBocloudCluster(bkeCluster) {
		log.Info(constant.WorkerJoiningReason, "bocloud cluster need to distribute kube-proxy kubeconfig")
		if err := phaseutil.DistributeKubeProxyKubeConfig(ctx, c, bkeCluster, e.nodesToJoin, log); err != nil {
			return err
		}
	}

	log.Info(constant.WorkerJoiningReason, "%d nodes will be joined, nodes: %v", nodesCount, strings.Join(nodesInfos, ", "))
	scope, err := phaseutil.GetClusterAPIAssociateObjs(ctx, c, e.Ctx.Cluster)
	if err != nil || scope.MachineDeployment == nil {
		log.Error(constant.WorkerJoinFailedReason, "Get cluster-api associate objs failed. err: %v", err)
		// cluster api object error, no need to continue
		return err
	}

	specCopy := scope.MachineDeployment.Spec.DeepCopy()
	currentReplicas := specCopy.Replicas
	// 如果节点加入过程中出现异常，需要将节点数量恢复到加入前的状态
	defer func() {
		if err != nil {
			log.Info(constant.WorkerJoinFailedReason, "Scale down MachineDeployment replicas to %d.", *currentReplicas)
			scope.MachineDeployment.Spec.Replicas = currentReplicas
			if err = phaseutil.ResumeClusterAPIObj(ctx, c, scope.MachineDeployment); err != nil {
				log.Error(constant.WorkerJoinFailedReason, "Rollback MachineDeployment replicas failed. err: %v", err)
			}
		}
	}()

	workerNodes := bkeNodes.Worker()

	exceptReplicas := *currentReplicas + int32(nodesCount)
	// 无论如何不能超过bkecluster的worker数量
	if exceptReplicas > int32(workerNodes.Length()) {
		exceptReplicas = int32(workerNodes.Length())
	}

	scope.MachineDeployment.Spec.Replicas = &exceptReplicas

	log.Info(constant.WorkerJoiningReason, "Scale up MachineDeployment replicas %d to %d", *currentReplicas, exceptReplicas)

	if err = phaseutil.ResumeClusterAPIObj(ctx, c, scope.MachineDeployment); err != nil {
		log.Error(constant.WorkerJoinFailedReason, "Scale up MachineDeployment replicas failed. err: %v", err)
		// cluster api object error, no need to continue
		return err
	}
	// wait for machine deployment scale up
	if err = e.waitWorkerJoin(); err != nil {
		log.Error(constant.WorkerJoinFailedReason, "Wait for worker join failed. err: %v", err)
		return err
	}
	return nil
}

func (e *EnsureWorkerJoin) getJoinableNodesInfo(exceptJoinNodes bkenode.Nodes) ([]string, int, error) {
	ctx, c, bkeCluster, _, log := e.Ctx.Untie()

	var nodesInfos []string
	nodesCount := 0
	for _, node := range exceptJoinNodes {
		// 正常应该是找不到关联的machine的
		if _, err := phaseutil.NodeToMachine(ctx, c, bkeCluster, node); err == nil {
			log.Warn(constant.WorkerJoinedReason, "Node already exists, skip join node. node: %v", node.Hostname)
			bkeCluster.MarkNodeStateFlag(node.IP, bkev1beta1.NodeBootFlag)
		} else {
			nodesInfos = append(nodesInfos, phaseutil.NodeInfo(node))
			nodesCount++
			e.nodesToJoin = append(e.nodesToJoin, node)
		}
	}
	if nodesCount == 0 {
		log.Info(constant.WorkerJoinedReason, "All nodes have been joined, skip join node.")
		if err := mergecluster.SyncStatusUntilComplete(c, bkeCluster); err != nil {
			return nil, 0, err
		}
		return nil, 0, nil
	}
	return nodesInfos, nodesCount, nil
}

func (e *EnsureWorkerJoin) waitWorkerJoin() error {
	if len(e.nodesToJoin) == 0 || e.nodesToJoin == nil {
		return nil
	}
	ctx, c, _, _, log := e.Ctx.Untie()

	// 获取超时设置
	timeOut, err := phaseutil.GetBootTimeOut(e.Ctx.BKECluster)
	if err != nil {
		log.Warn(constant.MasterNotInitReason, "Get boot timeout failed. err: %v", err)
	}

	ctxTimeout, cancel := context.WithTimeout(ctx, timeOut)
	defer cancel()

	// 调用轮询函数
	successJoinNode, err := e.pollWorkerJoinStatus(ctxTimeout)
	if err != nil {
		log.Warn("pollWorkerJoinStatus", "pollWorkerJoinStatus failed. err: %v", err)
	}

	// get failed node
	failedNodes := bkenode.Nodes{}
	successNodes := bkenode.Nodes{}
	var success []string
	var failed []string
	for i, node := range e.nodesToJoin {
		if _, ok := successJoinNode.Load(i); !ok {
			failedNodes = append(failedNodes, node)
			failed = append(failed, phaseutil.NodeInfo(node))
		} else {
			successNodes = append(successNodes, node)
			success = append(success, phaseutil.NodeInfo(node))
		}
	}

	// 修补status的node信息
	if successNodes.Length() > 0 {
		if err := e.Ctx.RefreshCtxBKECluster(); err != nil {
			return err
		}
		for _, node := range successNodes {
			e.Ctx.BKECluster.SetNodeStateWithMessage(
				node.IP, bkev1beta1.NodeNotReady, "Join worker nodes success")
		}
		if err := mergecluster.SyncStatusUntilComplete(c, e.Ctx.BKECluster); err != nil {
			return err
		}
	}

	// 处理失败节点
	if len(failedNodes) > 0 {
		log.Warn(constant.WorkerNodeSkipReason, "=========================================")
		log.Warn(constant.WorkerNodeSkipReason, "Some worker nodes failed to join cluster")
		log.Warn(constant.WorkerNodeSkipReason, "=========================================")
		log.Warn(constant.WorkerNodeSkipReason, "Failed nodes count: %d, Success nodes count: %d, Total: %d",
			len(failedNodes), len(successNodes), len(e.nodesToJoin))

		// 设置失败节点的NeedSkip为true，并详细记录每个失败节点
		for _, node := range failedNodes {
			e.Ctx.BKECluster.SetNodeStateNeedSkip(node.IP, true)
			nodeState := e.Ctx.BKECluster.GetNodeState(node.IP)
			log.Warn(constant.WorkerNodeSkipReason,
				"Skipping failed worker node: %s (state: %s)",
				phaseutil.NodeInfo(node), nodeState)
		}

		log.Warn(constant.WorkerNodeSkipReason,
			"These nodes have been marked as 'NeedSkip' and will be excluded from subsequent operations")
		log.Info(constant.WorkerNodeSkipReason,
			"You can check the BKEAgent log on failed nodes (/var/log/bkeagent.log) to troubleshoot")
		log.Info(constant.WorkerNodeSkipReason,
			"Or delete the failed node config from BKECluster.spec.clusterConfig.Nodes and re-add them later")

		// 同步失败节点的状态
		if err := mergecluster.SyncStatusUntilComplete(c, e.Ctx.BKECluster); err != nil {
			log.Error(constant.WorkerNodeSkipReason, "Failed to sync status for skipped nodes: %v", err)
		}

		log.Warn(constant.WorkerNodeSkipReason, "=========================================")
	}

	// 如果有成功加入的节点，则认为集群可以继续
	if len(successNodes) > 0 {
		log.Info(constant.WorkerJoinSucceedReason, "=========================================")
		log.Info(constant.WorkerJoinSucceedReason, "Worker nodes join completed successfully")
		log.Info(constant.WorkerJoinSucceedReason, "=========================================")
		log.Info(constant.WorkerJoinSucceedReason, "Success: %d nodes, Failed: %d nodes, Total: %d nodes",
			len(successNodes), len(failedNodes), len(e.nodesToJoin))

		if len(failedNodes) > 0 {
			log.Info(constant.WorkerJoinSucceedReason,
				"Cluster installation will continue with %d available worker node(s)",
				len(successNodes))
			log.Info(constant.WorkerJoinSucceedReason, "Failed nodes have been skipped and can be fixed later")
		}
		log.Info(constant.WorkerJoinSucceedReason, "=========================================")
		return nil
	}

	// 如果所有节点都失败了，但不是超时错误，则返回错误
	if len(failedNodes) > 0 && !errors.Is(err, wait.ErrWaitTimeout) {
		log.Error(constant.WorkerJoinFailedReason, "All worker nodes failed to join, error: %v", err)
		return err
	}

	// 如果是超时错误且没有成功节点，记录警告但不返回错误（让集群继续）
	if errors.Is(err, wait.ErrWaitTimeout) && len(successNodes) == 0 && len(failedNodes) > 0 {
		log.Warn(constant.WorkerNodeSkipReason, "=========================================")
		log.Warn(constant.WorkerNodeSkipReason, "Wait worker join timeout")
		log.Warn(constant.WorkerNodeSkipReason, "=========================================")
		log.Warn(constant.WorkerNodeSkipReason,
			"All %d worker node(s) have been skipped due to timeout or failures",
			len(failedNodes))
		log.Warn(constant.WorkerNodeSkipReason, "Cluster control plane is already initialized")
		log.Info(constant.WorkerNodeSkipReason, "Cluster installation will continue without these worker nodes")
		log.Info(constant.WorkerNodeSkipReason,
			"You can troubleshoot and add these nodes back to the cluster later")
		log.Warn(constant.WorkerNodeSkipReason, "=========================================")
		return nil
	}

	log.Info(constant.WorkerJoinSucceedReason, "Worker nodes join process completed successfully")
	return nil
}

func (e *EnsureWorkerJoin) pollWorkerJoinStatus(ctxTimeout context.Context) (*sync.Map, error) {
	ctx, c, bkeCluster, _, log := e.Ctx.Untie()
	successJoinNode := sync.Map{}
	failedJoinNode := sync.Map{}

	pollCount := 0
	err := wait.PollImmediateUntil(1*time.Second, func() (done bool, err error) {
		pollCount++
		wg := sync.WaitGroup{}

		// 刷新 BKECluster 状态以获取最新的节点状态
		if err := e.Ctx.RefreshCtxBKECluster(); err != nil {
			log.Warn("pollWorkerJoinStatus", "Failed to refresh BKECluster: %v", err)
		}
		bkeCluster = e.Ctx.BKECluster

		for i, node := range e.nodesToJoin {
			wg.Add(1)
			go func(index int, n confv1beta1.Node) {
				defer wg.Done()

				// 已处理的节点直接跳过
				if _, ok := successJoinNode.Load(index); ok {
					return
				}
				if _, ok := failedJoinNode.Load(index); ok {
					return
				}

				// 检查节点是否被标记为失败（由 StatusManager 标记）
				if bkeCluster.GetNodeStateFlag(n.IP, bkev1beta1.NodeFailedFlag) {
					log.Warn(constant.WorkerNodeSkipReason,
						"Node %s has been marked with NodeFailedFlag, skip this node",
						phaseutil.NodeInfo(n))
					bkeCluster.SetNodeStateNeedSkip(n.IP, true)
					failedJoinNode.Store(index, n)
					return
				}

				// 检查节点失败状态
				nodeState := bkeCluster.GetNodeState(n.IP)
				if nodeState == bkev1beta1.NodeBootStrapFailed ||
					nodeState == bkev1beta1.NodeInitFailed {
					log.Warn(constant.WorkerNodeSkipReason,
						"Node %s is in failed state: %s, skip this node",
						phaseutil.NodeInfo(n), nodeState)
					bkeCluster.SetNodeStateNeedSkip(n.IP, true)
					failedJoinNode.Store(index, n)
					return
				}

				// 检查节点是否成功加入
				machine, err := phaseutil.NodeToMachine(ctx, c, bkeCluster, n)
				if err != nil {
					return
				}
				if machine.Status.NodeRef != nil {
					successJoinNode.Store(index, n)
				}
			}(i, node)
		}
		wg.Wait()

		// 统计完成数量
		success := 0
		failed := 0
		successJoinNode.Range(func(key, value interface{}) bool { success++; return true })
		failedJoinNode.Range(func(key, value interface{}) bool { failed++; return true })

		// 所有节点都已处理完毕（成功或失败）
		if success+failed == len(e.nodesToJoin) {
			log.Info(constant.WorkerJoiningReason,
				"Wait worker join completed. success: %d, failed: %d, total: %d",
				success, failed, len(e.nodesToJoin))
			return true, nil
		}

		// 定期输出进度日志
		const logFrequency = 10
		if pollCount%logFrequency == 0 {
			log.Info(constant.WorkerJoiningReason,
				"Wait worker join. success: %d, failed: %d, total: %d",
				success, failed, len(e.nodesToJoin))
		}
		return false, nil
	}, ctxTimeout.Done())
	return &successJoinNode, err
}
