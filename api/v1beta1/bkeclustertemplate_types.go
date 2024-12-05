/*
Copyright 2022.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1beta1

import (
	confv1beta1 "gitee.com/openfuyao/bkecommon/cluster/api/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	clusterv1 "sigs.k8s.io/cluster-api/api/v1beta1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// BKEClusterTemplateSpec defines the desired state of BKEClusterTemplate
type BKEClusterTemplateSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	Template BKEClusterTemplateResource `json:"template"`
}

//+kubebuilder:object:root=true
//+kubebuilder:metadata:labels={"cluster.x-k8s.io/provider=infrastructure-bke", "cluster.x-k8s.io/v1beta1=v1beta1"}

// BKEClusterTemplate is the Schema for the bkeclustertemplates API
type BKEClusterTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec BKEClusterTemplateSpec `json:"spec,omitempty"`
}

//+kubebuilder:object:root=true

// BKEClusterTemplateList contains a list of BKEClusterTemplate
type BKEClusterTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BKEClusterTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BKEClusterTemplate{}, &BKEClusterTemplateList{})
}

type BKEClusterTemplateResource struct {
	// Standard object's metadata.
	// More info: https://git.k8s.io/community/contributors/devel/sig-architecture/api-conventions.md#metadata
	// +optional
	ObjectMeta clusterv1.ObjectMeta       `json:"metadata,omitempty"`
	Spec       confv1beta1.BKEClusterSpec `json:"spec"`
}
