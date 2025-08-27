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

package phaseutil

import (
	"context"
	"fmt"
	"strings"
	"time"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	cmdutil "k8s.io/kubectl/pkg/cmd/util"
	kubedrain "k8s.io/kubectl/pkg/drain"
)

type UpgradeStrategy string

const (
	UpgradePolicyRolling UpgradeStrategy = "rolling"
	UpgradePolicyDrain   UpgradeStrategy = "proportion"
)

// writer implements io.Writer interface as a pass-through for klog.
type writer struct {
	logFunc func(reason, msg string, args ...interface{})
}

// Write passes string(p) into writer's logFunc and always returns len(p).
func (w writer) Write(p []byte) (n int, err error) {
	msg := string(p)
	msg = strings.TrimSuffix(msg, "\n")
	w.logFunc(constant.DrainNodeReason, msg)
	return len(p), nil
}

func NewDrainer(ctx context.Context, cs kubernetes.Interface, dynamicClient dynamic.Interface, dryRun bool, log *bkev1beta1.BKELogger) *kubedrain.Helper {
	var dryRunStrategy cmdutil.DryRunStrategy
	if dryRun {
		dryRunStrategy = cmdutil.DryRunServer
	}
	return &kubedrain.Helper{
		Client:              cs,
		Ctx:                 ctx,
		Force:               true,
		IgnoreAllDaemonSets: true,
		DeleteEmptyDirData:  true,
		GracePeriodSeconds:  -1,
		DryRunStrategy:      dryRunStrategy,
		// If a pod is not evicted in 20 seconds, retry the eviction next time the
		// machine gets reconciled again (to allow other machines to be reconciled).
		Timeout: 20 * time.Second,
		OnPodDeletedOrEvicted: func(pod *corev1.Pod, usingEviction bool) {
			verbStr := "Deleted"
			if usingEviction {
				verbStr = "Evicted"
			}
			log.Info(constant.DrainNodeReason, fmt.Sprintf("%s pod %q from Node", verbStr, utils.ClientObjNS(pod)))
		},
		Out:    writer{log.Info},
		ErrOut: writer{log.Error},
	}
}
