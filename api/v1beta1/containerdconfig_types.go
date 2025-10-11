/*
Copyright 2025.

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
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/containerd/api/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// ContainerdConfig is the Schema for the containerdconfigs API
type ContainerdConfig struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitempty,omitzero"`

	// spec defines the desired state of ContainerdConfig
	// +required
	Spec confv1beta1.ContainerdConfigSpec `json:"spec"`
}

// +kubebuilder:object:root=true

// ContainerdConfigList contains a list of ContainerdConfig
type ContainerdConfigList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ContainerdConfig `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ContainerdConfig{}, &ContainerdConfigList{})
}
