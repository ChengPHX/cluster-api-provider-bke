package patchutil

import (
	"testing"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/json"

	"gitcode.com/openfuyao/cluster-api-provider-bke/pkg/kube"
)

func TestDiff(t *testing.T) {
	oldobj := kube.ProductStatus{
		Name: "test",
		StartTime: &metav1.Time{
			Time: time.Now(),
		},
		UpdateTime: &metav1.Time{
			Time: time.Now().Add(time.Minute),
		},
		CompletionTime: &metav1.Time{
			// 未来一个小时
			Time: time.Now().Add(time.Hour),
		},
		Health: true,
		Component: []kube.ComponentStatus{
			{
				Name:     "test",
				Resource: "",
				Health:   true,
				Message:  "ok",
			},
		},
		Reason: "no reason",
	}

	newobj := kube.ProductStatus{
		Name: "test",
		StartTime: &metav1.Time{
			Time: time.Now(),
		},
		UpdateTime: &metav1.Time{
			Time: time.Now().Add(time.Minute),
		},
		CompletionTime: &metav1.Time{
			// 未来一个小时
			Time: time.Now().Add(time.Hour),
		},
		Health: true,
		Component: []kube.ComponentStatus{
			{
				Name:     "test",
				Resource: "",
				Health:   true,
				Message:  "ok",
			},
			{
				Name:     "test2",
				Resource: "",
				Health:   true,
				Message:  "ok",
			},
		},
		Reason: "no reason",
	}

	diff, err := Diff(oldobj, newobj)
	if err != nil {
		t.Error(err)
		return
	}

	for _, d := range diff {
		switch d.Kind() {
		case "add":
			valueInterface, err := d.ValueInterface()
			if err != nil {
				return
			}
			//valueInterface （map[string]interface） 转为 ProductStatus
			value, err := json.Marshal(valueInterface)
			if err != nil {
				return
			}
			var component kube.ComponentStatus
			err = json.Unmarshal(value, &component)
			if err != nil {
				return
			}
			t.Logf("component: %v, health: %v, msg: %v", component.Name, component.Health, component.Message)
		}
	}
}
