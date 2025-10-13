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

package pkiutil

import (
	"fmt"
)

// KeySpec 代表私钥信息
type KeySpec struct {
	Algo string
	Size int
}

// NameSpec 代表证书组织信息
type NameSpec struct {
	C  string
	ST string
	L  string
	O  string
	OU string
}

// SigningPolicy 代表整个签发策略
type SigningPolicy struct {
	Expiry string
	Usages []string
}

// CSRSpec 代表 CSR 配置
type CSRSpec struct {
	CN    string
	Hosts []string
	Key   KeySpec
	Names []NameSpec
}

// CACert 模拟 CA 的证书和私钥
type CACert struct {
	Name string
	Cert string // PEM 格式字符串
	Key  string // PEM 格式字符串
}

// 模拟获取 CA
func GetCA(name string) *CACert {
	// 这里直接返回一个示例 CA
	return &CACert{
		Name: name,
		Cert: fmt.Sprintf("-----BEGIN CERTIFICATE-----\n%s-CA-CERT\n-----END CERTIFICATE-----", name),
		Key:  fmt.Sprintf("-----BEGIN PRIVATE KEY-----\n%s-CA-KEY\n-----END PRIVATE KEY-----", name),
	}
}

// 模拟获取私钥信息
func GetKeySpec() KeySpec {
	return KeySpec{
		Algo: "rsa",
		Size: 2048,
	}
}

// 模拟获取 CSR 配置
func GetCSRSpec() CSRSpec {
	return CSRSpec{
		CN: "kubernetes",
		Hosts: []string{
			"127.0.0.1",
			"10.0.0.1",
			"kubernetes.default.svc.cluster.local",
		},
		Key: GetKeySpec(),
		Names: []NameSpec{
			{
				C:  "CN",
				ST: "Shanghai",
				L:  "Shanghai",
				O:  "k8s",
				OU: "openFuyao",
			},
		},
	}
}

// 模拟获取签发策略
func GetSigningPolicy() SigningPolicy {
	return SigningPolicy{
		Expiry: "876000h",
		Usages: []string{"cert sign", "crl sign", "server auth", "client auth"},
	}
}
