package kube

import (
	"context"
	"time"
	"unsafe"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
)

type Token struct {
	C                      *kubernetes.Clientset
	ServiceAccountName     string
	ClusterRoleBindingRole string
	Namespace              string
	Ctx                    context.Context
}

// NewTokenGenerator 用于创建一个Kubernetes服务账户令牌生成器 的实例。该生成器可用于在指定命名空间中为服务账户创建具有特定集群角色权限的令牌。
func NewTokenGenerator(ctx context.Context, c *kubernetes.Clientset) *Token {
	return &Token{
		C:                      c,                  // 传入的K8s客户端
		ServiceAccountName:     "management-admin", // 默认服务账户名
		ClusterRoleBindingRole: "cluster-admin",    // 默认集群管理员角色
		Namespace:              "kube-system",      // 默认系统命名空间
		Ctx:                    ctx,                // 传入的上下文
	}
}

func (c *Client) NewK8sToken() (string, error) {
	return NewTokenGenerator(c.Ctx, c.ClientSet).LookupOrCreateToken()
}

func (t *Token) LookupOrCreateToken() (string, error) {
	token, err := t.GetToken()
	if err != nil {
		return "", err
	}
	if token != "" {
		return token, nil
	}
	return t.NewToken()
}

func (t *Token) GetToken() (string, error) {
	secret, err := t.getTokenSecret()
	if err != nil {
		return "", client.IgnoreNotFound(err)
	}
	// []uint8 to string
	token := b2s(secret.Data["token"])
	// base64 decode the token
	//token, err := base64.StdEncoding.DecodeString(tt)
	//if err != nil {
	//	return "", err
	//}
	return token, nil
}

func (t *Token) NewToken() (string, error) {
	if err := t.createServiceAccount(); err != nil {
		return "", err
	}
	time.Sleep(1 * time.Second)
	if err := t.createServiceSecret(); err != nil {
		return "", err
	}
	time.Sleep(1 * time.Second)

	if err := t.createClusterRoleBinding(); err != nil {
		return "", err
	}
	time.Sleep(1 * time.Second)
	secret, err := t.getTokenSecret()
	if err != nil {
		return "", err
	}
	// []uint8 to string
	token := b2s(secret.Data["token"])
	// base64 decode the token
	//token, err := base64.StdEncoding.DecodeString(tt)
	//if err != nil {
	//	return "", err
	//}
	return token, nil
}

func b2s(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

// createServiceAccount creates a service account with the given name in the given namespace.
func (t *Token) createServiceAccount() error {
	sa := &corev1.ServiceAccount{
		ObjectMeta: metav1.ObjectMeta{
			Name:      t.ServiceAccountName,
			Namespace: t.Namespace,
		},
	}

	if _, err := t.C.CoreV1().ServiceAccounts(t.Namespace).Create(t.Ctx, sa, metav1.CreateOptions{}); err != nil {
		return err
	}

	return nil
}

func (t *Token) createServiceSecret() error {
	secret := &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      t.ServiceAccountName,
			Namespace: t.Namespace,
			Annotations: map[string]string{
				corev1.ServiceAccountNameKey: t.ServiceAccountName,
			},
		},
		Type: corev1.SecretTypeServiceAccountToken,
	}

	if _, err := t.C.CoreV1().Secrets(t.Namespace).Create(t.Ctx, secret, metav1.CreateOptions{}); err != nil {
		return err
	}

	return nil
}

func (t *Token) createClusterRoleBinding() error {
	crb := &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{
			Name: t.ServiceAccountName,
		},

		Subjects: []rbacv1.Subject{
			{
				Kind:      "ServiceAccount",
				Name:      t.ServiceAccountName,
				Namespace: t.Namespace,
			},
		},
		RoleRef: rbacv1.RoleRef{
			Kind: "ClusterRole",
			Name: t.ClusterRoleBindingRole,
		},
	}

	if _, err := t.C.RbacV1().ClusterRoleBindings().Create(t.Ctx, crb, metav1.CreateOptions{}); err != nil {
		return err
	}

	return nil
}

func (t *Token) getTokenSecret() (*corev1.Secret, error) {
	secret, err := t.C.CoreV1().Secrets(t.Namespace).Get(t.Ctx, t.ServiceAccountName, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	if secret.Data == nil {
		return nil, errors.Errorf("no sa secret data found in secret  %s", utils.ClientObjNS(secret))
	}
	if v, ok := secret.Data["token"]; !ok || v == nil {
		return nil, errors.Errorf("no token data found in secret  %s", utils.ClientObjNS(secret))
	}

	//sa, err := t.C.CoreV1().ServiceAccounts(t.Namespace).Get(t.Ctx, t.ServiceAccountName, metav1.GetOptions{})
	//if err != nil {
	//	return nil, err
	//}
	//
	//if len(sa.Secrets) == 0 {
	//	return nil, errors.Errorf("no secret found in service account %s", t.ServiceAccountName)
	//}
	//
	//secretName := sa.Secrets[0].Name
	//sc, err := t.C.CoreV1().Secrets(t.Namespace).Get(t.Ctx, secretName, metav1.GetOptions{})
	//if err != nil {
	//	return nil, err
	//}
	return secret, nil
}
