package phases

import (
	"fmt"
	"os"
	"strings"
	"time"

	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"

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

// NeedExecute 判断是否需要执行自升级
func (p *EnsureProviderSelfUpgrade) NeedExecute(old, new *bkev1beta1.BKECluster) bool {
	// 通用拦截
	if !p.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}

	// 是否需要升级 provider
	if !p.isProviderNeedUpgrade(old, new) {
		return false
	}

	p.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}

// isProviderNeedUpgrade 判断 provider 是否需要升级
func (p *EnsureProviderSelfUpgrade) isProviderNeedUpgrade(old, new *bkev1beta1.BKECluster) bool {
	ctx, c, _, _, log := p.Ctx.Untie()

	if new.Status.OpenFuyaoVersion != "" &&
		new.Status.OpenFuyaoVersion == new.Spec.ClusterConfig.Cluster.OpenFuyaoVersion {
		log.Info(constant.ProviderSelfUpgradeReason, "版本未变化，跳过自升级")
		return false
	}

	// 获取目标镜像
	targetImage, err := p.getProviderTargetImage(new)
	if err != nil || targetImage == "" {
		log.Info(constant.ProviderSelfUpgradeReason, "无法解析 provider 目标镜像，跳过自升级, err: %v", err)
		return false
	}

	// 读取当前 Deployment 镜像
	currentImage, err := phaseutil.GetDeploymentImage(
		ctx, c,
		providerNamespace,
		providerDeploymentName,
		providerContainerName,
	)
	if err != nil {
		log.Error(constant.ProviderSelfUpgradeFailed, "读取当前 Deployment 镜像失败, err: %v", err)
		return false
	}

	// 镜像一致则跳过（幂等）
	if currentImage == targetImage {
		log.Info(constant.ProviderSelfUpgradeReason, "当前镜像已是目标镜像，跳过自升级, image: %s", currentImage)
		return false
	}

	log.Info(constant.ProviderSelfUpgradeReason, "检测到镜像不一致，需要自升级, current: %s, target: %s", currentImage, targetImage)
	return true
}

// Execute 执行自升级
func (p *EnsureProviderSelfUpgrade) Execute() (ctrl.Result, error) {
	return p.rolloutProvider()
}

func (p *EnsureProviderSelfUpgrade) rolloutProvider() (ctrl.Result, error) {
	ctx, c, bkeCluster, _, log := p.Ctx.Untie()

	// 获取目标镜像
	targetImage, err := p.getProviderTargetImage(bkeCluster)
	if err != nil || targetImage == "" {
		errMsg := fmt.Sprintf("无法解析目标镜像: %v", err)
		log.Error(constant.ProviderSelfUpgradeFailed, errMsg)
		return ctrl.Result{}, fmt.Errorf(errMsg)
	}

	// Patch Deployment 镜像
	log.Info(constant.ProviderSelfUpgradeReason, "开始 patch Deployment 镜像, target: %s", targetImage)
	if err := phaseutil.PatchDeploymentImage(
		ctx, c,
		providerNamespace,
		providerDeploymentName,
		providerContainerName,
		targetImage,
	); err != nil {
		errMsg := fmt.Sprintf("patch Deployment 失败: %v", err)
		log.Error(constant.ProviderSelfUpgradeFailed, errMsg)
		return ctrl.Result{}, fmt.Errorf(errMsg)
	}

	// 等待 Deployment Available 与新 Pod Ready
	log.Info(constant.ProviderSelfUpgradeReason, "等待新版本 Pod 就绪...")
	if err := phaseutil.WaitDeploymentReady(
		ctx, c,
		providerNamespace,
		providerDeploymentName,
		targetImage,
		deploymentReadyTimeout,
	); err != nil {
		errMsg := fmt.Sprintf("等待 Deployment 就绪失败: %v", err)
		log.Error(constant.ProviderSelfUpgradeFailed, errMsg)
		return ctrl.Result{}, fmt.Errorf(errMsg)
	}

	log.Info(constant.ProviderSelfUpgradeSuccess, "provider 自升级完成")

	// 成功返回 Requeue，本轮不再执行后续 phase
	return ctrl.Result{Requeue: true}, nil
}

// PostHook 在 Report 成功后立即退出旧进程
func (p *EnsureProviderSelfUpgrade) PostHook(err error) error {
	// 调用默认 PostHook（Report 状态）
	if hookErr := p.DefaultPostHook(err); hookErr != nil {
		return hookErr
	}

	// 仅在成功时退出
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
	ctx, c, _, _, log := p.Ctx.Untie()

	// 获取 patch 配置
	patchCfg, err := p.getPatchConfig(bkeCluster)
	if err != nil {
		return "", err
	}

	// 从 PatchConfig 中查找 cluster-api-provider-bke 镜像
	for _, repo := range patchCfg.Repos {
		for _, subImage := range repo.SubImages {
			for _, image := range subImage.Images {
				// 匹配 provider 镜像
				if p.isProviderImage(image) {
					if len(image.Tag) == 0 {
						return "", fmt.Errorf("provider 镜像 %s 没有 tag", image.Name)
					}
					// 构造完整镜像地址
					fullImage := p.buildFullImage(patchCfg.Registry.ImageAddress, subImage.TargetRepo, image.Name, image.Tag[0])
					log.Info(constant.ProviderSelfUpgradeReason, "找到 provider 目标镜像: %s", fullImage)
					return fullImage, nil
				}
			}
		}
	}

	return "", fmt.Errorf("未在 patch 配置中找到 provider 镜像")
}

// getPatchConfig 获取 patch 配置
func (p *EnsureProviderSelfUpgrade) getPatchConfig(bkeCluster *bkev1beta1.BKECluster) (*phaseutil.PatchConfig, error) {
	ctx, c, _, _, log := p.Ctx.Untie()
	openFuyaoVersion := bkeCluster.Spec.ClusterConfig.Cluster.OpenFuyaoVersion
	log.Info(constant.ProviderSelfUpgradeReason, "openFuyaoVersion: %v", openFuyaoVersion)

	// 获取 ConfigMap
	localConfigMap := &corev1.ConfigMap{}
	if err := c.Get(ctx, constant.GetLocalConfigMapObjectKey(), localConfigMap); err != nil {
		log.Error(constant.ProviderSelfUpgradeFailed, "failed to get local cluster bke-config cm, err: %v", err)
		return nil, fmt.Errorf("get cm failed %v", err)
	}

	// 读取对应版本的 patchFile
	cmKey := fmt.Sprintf("patchFile.%s", openFuyaoVersion)
	log.Info(constant.ProviderSelfUpgradeReason, "读取 patch 配置文件 key: %v", cmKey)

	patchFilePath, ok := localConfigMap.Data[cmKey]
	if !ok {
		return nil, fmt.Errorf("patchFile %s not found in config", cmKey)
	}

	log.Info(constant.ProviderSelfUpgradeReason, "patch 配置文件路径: %v", patchFilePath)
	return phaseutil.GetPatchConfig(patchFilePath)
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

// buildFullImage 构造完整镜像地址
func (p *EnsureProviderSelfUpgrade) buildFullImage(registry, repo, name, tag string) string {
	// registry/repo/name:tag
	registry = strings.TrimSuffix(registry, "/")
	repo = strings.Trim(repo, "/")
	name = strings.TrimPrefix(name, "/")

	if repo != "" {
		return fmt.Sprintf("%s/%s/%s:%s", registry, repo, name, tag)
	}
	return fmt.Sprintf("%s/%s:%s", registry, name, tag)
}
