/*
 *
 * Copyright (c) 2025 Bocloud Technologies Co., Ltd.
 * installer is licensed under Mulan PSL v2.
 * You can use this software according to the terms and conditions of the Mulan PSL v2.
 * You may obtain n copy of Mulan PSL v2 at:
 *          http://license.coscl.org.cn/MulanPSL2
 * THIS SOFTWARE IS PROVIDED ON AN "AS IS" BASIS, WITHOUT WARRANTIES OF ANY KIND,
 * EITHER EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO NON-INFRINGEMENT,
 * MERCHANTABILITY OR FIT FOR A PARTICULAR PURPOSE.
 * See the Mulan PSL v2 for more details.
 *
 */
package record

import (
	"testing"
	"fmt"

	bkev1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"github.com/pkg/errors"

	metricsv1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/metrics"
)

var initBkeCluster = bkev1beta1.BKECluster{
	ObjectMeta: metav1.ObjectMeta{
		Name:      "bkecluster",
		Namespace: "kube-system",
		UID:       "test",
	},
}
var initKey = fmt.Sprintf("%s/%s", initBkeCluster.Namespace, initBkeCluster.Name)

func init() {
	metricsv1beta1.MetricRegister.Register(initKey)
}
func TestMetricsRecord(t *testing.T) {
	t.Run("MetricsRecord", func(t *testing.T) {
		arFun := AddonInstallRecord(&initBkeCluster, "bkecluster", "v1.29.1", nil)
		arFun()

		arFun = AddonInstallRecord(&initBkeCluster, "bkecluster", "v1.29.1", errors.New("this is test"))
		arFun()
	})
}
