package main

import (
	"gopkg.openfuyao.cn/cluster-api-provider-bke/testutils"
	corev1 "k8s.io/api/core/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"testing"
)

func TestMainEventAggregatorByMessageFunc(t *testing.T) {
	t.Run("EventAggregatorByMessageFunc", func(t *testing.T) {
		e := &corev1.Event{}
		EventAggregatorByMessageFunc(e)

		concurrency(1)

		mgr, _ := testutils.TestGetManagerClient(nil)
		options := ctrl.Options{
			Scheme: mgr.GetScheme(),
			Logger: mgr.GetLogger(),
		}

		m, err := ctrl.NewManager(mgr.GetConfig(), options)
		if err != nil {
			t.Error(err)
		}
		registerMetric(m)

		registerProfiler(m)
	})
}
