/*
 * Copyright (c) 2025 Huawei Technologies Co., Ltd.
 * openFuyao is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain a copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 */

package phases

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-semver/semver"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe/phaseutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
)

const (
	EnsureProviderSelfUpgradeName confv1beta1.BKEClusterPhase = "EnsureProviderSelfUpgrade"
	providerNamespace                                         = "cluster-system"
	providerDeploymentName                                    = "bke-controller-manager"
	providerContainerName                                     = "manager"

	deploymentReadyTimeout   = 5 * time.Minute
	gracefulShutdownDuration = 2 * time.Second
)

type EnsureProviderSelfUpgrade struct {
	phaseframe.BasePhase
}

func NewEnsureProviderSelfUpgrade(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	base := phaseframe.NewBasePhase(ctx, EnsureProviderSelfUpgradeName)
	return &EnsureProviderSelfUpgrade{BasePhase: base}
}

// getProviderDeploymentTarget 返回 provider Deployment 目标信息
func getProviderDeploymentTarget() phaseutil.DeploymentTarget {
	return phaseutil.DeploymentTarget{
		Namespace: providerNamespace,
		Name:      providerDeploymentName,
		Container: providerContainerName,
	}
}

// NeedExecute 判断是否需要执行自升级
func (p *EnsureProviderSelfUpgrade) NeedExecute(old, new *bkev1beta1.BKECluster) bool {
	if !p.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}

	if !p.isProviderNeedUpgrade(old, new) {
		return false
	}

	p.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}

// isProviderNeedUpgrade 判断 provider 是否需要升级
func (p *EnsureProviderSelfUpgrade) isProviderNeedUpgrade(old, new *bkev1beta1.BKECluster) bool {
	ctx, c, _, _, log := p.Ctx.Untie()

	// 初次安装（Status.OpenFuyaoVersion 为空）
	if new.Status.OpenFuyaoVersion == "" {
		if !p.isPatchVersion(new.Spec.ClusterConfig.Cluster.OpenFuyaoVersion) {
			log.Debug(constant.ProviderSelfUpgradeReason, "初次安装且非补丁版本，跳过自升级")
			return false
		}
	} else {
		// 非初次安装，版本未变化则跳过
		if new.Status.OpenFuyaoVersion == new.Spec.ClusterConfig.Cluster.OpenFuyaoVersion {
			log.Debug(constant.ProviderSelfUpgradeReason, "provider-bke版本未变化")
			return false
		}
	}

	// 先检查 Deployment 镜像
	target := getProviderDeploymentTarget()
	currentImage, err := phaseutil.GetDeploymentImage(ctx, c, target)
	if err != nil {
		log.Error(constant.ProviderSelfUpgradeFailed, "读取当前 Deployment 镜像失败, err: %v", err)
		return false
	}

	targetImage, err := p.getProviderTargetImage(new)
	if err != nil {
		log.Info(constant.ProviderSelfUpgradeReason, "无法解析 provider 目标镜像，跳过自升级, err: %v", err)
		return false
	}

	if targetImage == "" {
		log.Info(constant.ProviderSelfUpgradeReason, "目标镜像为空，跳过自升级")
		return false
	}

	if currentImage == targetImage {
		log.Info(constant.ProviderSelfUpgradeReason, "当前镜像已是目标镜像，跳过自升级, image: %s", currentImage)
		return false
	}

	log.Info(constant.ProviderSelfUpgradeReason, "检测到镜像不一致，需要自升级, current: %s, target: %s", currentImage, targetImage)
	return true
}

func (p *EnsureProviderSelfUpgrade) isPatchVersion(version string) bool {
	cleanVersion := strings.TrimPrefix(version, "v")
	v, err := semver.NewVersion(cleanVersion)
	if err != nil {
		return false
	}
	return v.Patch > 0 && v.PreRelease == ""
}

// Execute 执行自升级
func (p *EnsureProviderSelfUpgrade) Execute() (ctrl.Result, error) {
	return p.rolloutProvider()
}

func (p *EnsureProviderSelfUpgrade) rolloutProvider() (ctrl.Result, error) {
	ctx, c, bkeCluster, _, log := p.Ctx.Untie()
	target := getProviderDeploymentTarget()

	targetImage, err := p.getProviderTargetImage(bkeCluster)
	if err != nil || targetImage == "" {
		errMsg := fmt.Sprintf("无法解析目标镜像: %v", err)
		log.Error(constant.ProviderSelfUpgradeFailed, errMsg)
		return ctrl.Result{}, fmt.Errorf(errMsg)
	}

	log.Info(constant.ProviderSelfUpgradeReason, "开始 patch Deployment 镜像, target: %s", targetImage)
	if err := phaseutil.PatchDeploymentImage(ctx, c, target, targetImage); err != nil {
		errMsg := fmt.Sprintf("patch Deployment 失败: %v", err)
		log.Error(constant.ProviderSelfUpgradeFailed, errMsg)
		return ctrl.Result{}, fmt.Errorf(errMsg)
	}

	log.Info(constant.ProviderSelfUpgradeReason, "等待新版本 Pod 就绪...")
	if err := phaseutil.WaitDeploymentReady(ctx, c, target, targetImage, deploymentReadyTimeout); err != nil {
		// 检查是否为 context canceled 且镜像已更新
		if strings.Contains(err.Error(), "context canceled") {
			currentImage, getErr := phaseutil.GetDeploymentImage(context.Background(), c, target)
			if getErr == nil && currentImage == targetImage {
				log.Info(constant.ProviderSelfUpgradeSuccess, "检测到 context canceled 但镜像已更新，判定为自升级成功")
				return ctrl.Result{Requeue: true}, nil
			}
		}

		errMsg := fmt.Sprintf("等待 Deployment 就绪失败: %v", err)
		log.Error(constant.ProviderSelfUpgradeFailed, errMsg)
		return ctrl.Result{}, fmt.Errorf(errMsg)
	}

	log.Info(constant.ProviderSelfUpgradeSuccess, "provider 自升级完成")
	return ctrl.Result{Requeue: true}, nil
}

// PostHook 在 Report 成功后立即退出旧进程
func (p *EnsureProviderSelfUpgrade) PostHook(err error) error {
	if hookErr := p.DefaultPostHook(err); hookErr != nil {
		return hookErr
	}

	if err == nil {
		_, _, _, _, log := p.Ctx.Untie()
		log.Info(constant.ProviderSelfUpgradeSuccess, "自升级成功，旧进程即将退出")
		time.Sleep(gracefulShutdownDuration)
		os.Exit(0)
	}

	return nil
}

// getProviderTargetImage 从 PatchConfig 中获取 provider 目标镜像
func (p *EnsureProviderSelfUpgrade) getProviderTargetImage(bkeCluster *bkev1beta1.BKECluster) (string, error) {
	_, _, _, _, log := p.Ctx.Untie()

	patchCfg, err := p.getPatchConfig(bkeCluster)
	if err != nil {
		return "", err
	}

	fullImage, err := p.findProviderImageInPatchConfig(patchCfg)
	if err != nil {
		return "", err
	}

	log.Info(constant.ProviderSelfUpgradeReason, "找到 provider 目标镜像: %s", fullImage)
	return fullImage, nil
}

// findProviderImageInPatchConfig 从 PatchConfig 中查找 provider 镜像
func (p *EnsureProviderSelfUpgrade) findProviderImageInPatchConfig(patchCfg *phaseutil.PatchConfig) (string, error) {
	for _, repo := range patchCfg.Repos {
		for _, subImage := range repo.SubImages {
			if image, found := p.findProviderImageInSubImage(subImage); found {
				return image, nil
			}
		}
	}
	return "", fmt.Errorf("未在 patch 配置中找到 provider 镜像")
}

// findProviderImageInSubImage 在 SubImage 中查找 provider 镜像
func (p *EnsureProviderSelfUpgrade) findProviderImageInSubImage(subImage phaseutil.SubImage) (string, bool) {
	for _, image := range subImage.Images {
		if p.isProviderImage(image) {
			if len(image.Tag) == 0 {
				continue
			}
			fullImage := fmt.Sprintf("%s/%s:%s",
				strings.TrimSuffix(subImage.SourceRepo, "/"),
				strings.TrimPrefix(image.Name, "/"),
				image.Tag[0])
			return fullImage, true
		}
	}
	return "", false
}

// getPatchConfig 获取 patch 配置
func (p *EnsureProviderSelfUpgrade) getPatchConfig(bkeCluster *bkev1beta1.BKECluster) (*phaseutil.PatchConfig, error) {
	ctx, c, _, _, log := p.Ctx.Untie()
	openFuyaoVersion := bkeCluster.Spec.ClusterConfig.Cluster.OpenFuyaoVersion
	log.Info(constant.ProviderSelfUpgradeReason, "openFuyaoVersion: %v", openFuyaoVersion)

	bkeCmKey := fmt.Sprintf("patch.%s", openFuyaoVersion)
	patchCmKey := fmt.Sprintf("cm.%s", openFuyaoVersion)

	localConfigMap := &corev1.ConfigMap{}
	if err := c.Get(ctx, constant.GetLocalConfigMapObjectKey(), localConfigMap); err != nil {
		log.Error(constant.ProviderSelfUpgradeFailed, "failed to get local cluster bke-config cm, err: %v", err)
		return nil, fmt.Errorf("get cm failed %v", err)
	}

	// 检查 patch.<version> key 是否存在
	if _, ok := localConfigMap.Data[bkeCmKey]; !ok {
		log.Info(constant.ProviderSelfUpgradeReason, "patch 配置 %s 不存在（可能是基础版本），跳过", bkeCmKey)
		return nil, fmt.Errorf("patch info %s not found (non-patch version)", bkeCmKey)
	}

	// 读取 openfuyao-patch/cm.<version> ConfigMap
	cmKey := client.ObjectKey{
		Namespace: "openfuyao-patch",
		Name:      patchCmKey,
	}
	patchConfigMap := &corev1.ConfigMap{}
	if err := c.Get(ctx, cmKey, patchConfigMap); err != nil {
		log.Error(constant.ProviderSelfUpgradeFailed, "failed to get patch cm, err: %v", err)
		return nil, fmt.Errorf("get cm failed %v", err)
	}

	// 解析 yaml 配置
	if _, ok := patchConfigMap.Data[openFuyaoVersion]; !ok {
		return nil, fmt.Errorf("patch info %s not found in patch config", openFuyaoVersion)
	}

	log.Info(constant.ProviderSelfUpgradeReason, "get patch config data length: %d", len(patchConfigMap.Data[openFuyaoVersion]))
	return phaseutil.GetPatchConfig(patchConfigMap.Data[openFuyaoVersion])
}

// isProviderImage 判断是否为 provider 镜像
func (p *EnsureProviderSelfUpgrade) isProviderImage(image phaseutil.Image) bool {
	// 通过镜像名匹配
	if strings.Contains(image.Name, "cluster-api-provider-bke") {
		return true
	}

	// 通过 PodInfo 匹配
	for _, podInfo := range image.UsedPodInfo {
		if podInfo.PodPrefix == providerDeploymentName && podInfo.NameSpace == providerNamespace {
			return true
		}
	}

	return false
}
