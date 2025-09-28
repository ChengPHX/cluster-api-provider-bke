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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"time"
)

// SecretReference represents a reference to a secret that contains certificate data
type SecretReference struct {
	// Name of the secret
	Name string `json:"name"`
	// Namespace of the secret
	Namespace string `json:"namespace,omitempty"`
}

// BKECertSpec defines the desired state of BKECert
type BKECertSpec struct {
	CommonName string `json:"commonName,omitempty"`

	Hosts []string `json:"hosts,omitempty"`

	KeyConfig KeyConfig `json:"keyConfig,omitempty"`

	Subject Subject `json:"names,omitempty"`

	// ca证书两种使用方式,
	// 1.以字符串形式存储到cr中
	// 2.存储到secert中,cr中引用secert
	CaString  string `json:"ca,omitempty"`
	KeyString string `json:"key,omitempty"`
	CaSecret  *SecretReference `json:"caSecret,omitempty"`
	KeySecret *SecretReference `json:"keySecret,omitempty"`
	IsCA      bool `json:"isCA,omitempty"`

	Usages   []string         `json:"usages,omitempty"`
	Duration time.Duration `json:"duration,omitempty"`
}

type KeyConfig struct {
	Algo string `json:"algo,omitempty"` // "rsa"
	Size int    `json:"size,omitempty"` // 2048
}
type Subject struct {
	Country            string `json:"country,omitempty"`
	Province           string `json:"province,omitempty"`
	Locality           string `json:"locality,omitempty"`
	Organization       string `json:"organization,omitempty"`
	OrganizationalUnit string `json:"organizational_unit,omitempty"`
}

// BKECertStatus defines the observed state of BKECert
type BKECertStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

//+kubebuilder:object:root=true
//+kubebuilder:subresource:status

// BKECert is the Schema for the bkecerts API
type BKECert struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BKECertSpec   `json:"spec,omitempty"`
	Status BKECertStatus `json:"status,omitempty"`
}

//+kubebuilder:object:root=true

// BKECertList contains a list of BKECert
type BKECertList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BKECert `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BKECert{}, &BKECertList{})
}
