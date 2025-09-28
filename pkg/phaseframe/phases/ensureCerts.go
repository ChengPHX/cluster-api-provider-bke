package phases

import (
	"crypto/x509"
	"github.com/pkg/errors"
	"gopkg.openfuyao.cn/bkeagent/utils/pkiutil"
	confv1beta1 "gopkg.openfuyao.cn/bkecommon/cluster/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/kube"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe/phaseutil"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/utils/constant"
	ctrl "sigs.k8s.io/controller-runtime"
	"time"

	bkev1beta1 "gopkg.openfuyao.cn/cluster-api-provider-bke/api/v1beta1"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/certs"
	"gopkg.openfuyao.cn/cluster-api-provider-bke/pkg/phaseframe"
)

const (
	EnsureCertsName confv1beta1.BKEClusterPhase = "EnsureCerts"
)

type EnsureCerts struct {
	phaseframe.BasePhase

	certsGenerator *certs.BKEKubernetesCertGenerator
}

func NewEnsureCerts(ctx *phaseframe.PhaseContext) phaseframe.Phase {
	base := phaseframe.NewBasePhase(ctx, EnsureCertsName)
	return &EnsureCerts{
		BasePhase:      base,
		certsGenerator: certs.NewKubernetesCertGenerator(ctx.Context, ctx.Client, ctx.BKECluster),
	}
}

func (e *EnsureCerts) Execute() (_ ctrl.Result, err error) {
	isCustomeCert := e.isCustomeCert()

	caCert, err := e.loadCustomeCert()
	if err !=nil {
		return ctrl.Result{}, errors.Errorf("failed to get custome certs, err: %v", err)
	}

	if err = e.certsGenerator.LookUpOrGenerateCustome(isCustomeCert, caCert); err != nil {
		return ctrl.Result{}, errors.Errorf("failed to generate certs, err: %v", err)
	}

	need, err := e.certsGenerator.NeedGenerate()
	if err != nil {
		return ctrl.Result{}, err
	}
	if need {
		return ctrl.Result{}, errors.Errorf("certs need generate again, err: %v", err)
	}

	return ctrl.Result{}, nil
}

func (e *EnsureCerts) NeedExecute(old *bkev1beta1.BKECluster, new *bkev1beta1.BKECluster) (needExecute bool) {
	if !e.BasePhase.DefaultNeedExecute(old, new) {
		return false
	}
	need, err := e.certsGenerator.NeedGenerate()
	if err != nil || !need {
		return false
	}
	e.SetStatus(bkev1beta1.PhaseWaiting)
	return true
}

func (e *EnsureCerts) isCustomeCert() bool {
	ctx, _, bkecluster, _, log := e.Ctx.Untie()

	localClient, err := kube.NewClientFromRestConfig(ctx, e.Ctx.RestConfig)
	if err != nil {
		log.Error(constant.ClusterAPIObjNotReadyReason, "Failed to create kube client: %v", err)
		return false
	}
	_, localDynamicClient := localClient.KubeClient()
	bkeCertList, err := phaseutil.GetRemoteBKECertList(ctx, localDynamicClient)
	if err != nil {
		log.Error(constant.InternalErrorReason, "failed to get BKECluster %q remote cluster bkecert cr, err: %v", utils.ClientObjNS(bkecluster), err)
		return false
	}

	if len(bkeCertList.Items) > 0 {
		return true
	}

	return false
}

func (e *EnsureCerts) loadCustomeCert() (pkiutil.Certificates, error) {
	ctx, _, bkecluster, _, log := e.Ctx.Untie()

	localClient, err := kube.NewClientFromRestConfig(ctx, e.Ctx.RestConfig)
	if err != nil {
		log.Error(constant.ClusterAPIObjNotReadyReason, "Failed to create kube client: %v", err)
		return nil, err
	}
	_, localDynamicClient := localClient.KubeClient()
	bkeCertList, err := phaseutil.GetRemoteBKECertList(ctx, localDynamicClient)
	if err != nil {
		log.Error(constant.InternalErrorReason, "failed to get BKECluster %q remote cluster bkecert cr, err: %v", utils.ClientObjNS(bkecluster), err)
		return nil, err
	}

	bkeCaCerts := pkiutil.GetCACerts()
	if len(bkeCertList.Items) > 0 {
		for _, customeCert := range bkeCertList.Items {
			for index, bkeCert := range bkeCaCerts {
				if customeCert.Name == bkeCert.Name {
					bkeCaCerts[index].Config.Config.CommonName = customeCert.Spec.CommonName
					bkeCaCerts[index].Config.Config.NotBefore = time.Now().Add(customeCert.Spec.Duration)
					bkeCaCerts[index].Config.Config.Organization = append(bkeCaCerts[index].Config.Config.Organization, customeCert.Spec.Subject.Organization)
					
					// Convert string usages to x509.ExtKeyUsage
					for _, usage := range customeCert.Spec.Usages {
						bkeCaCerts[index].Config.Config.Usages = append(bkeCaCerts[index].Config.Config.Usages, stringToExtKeyUsage(usage))
					}
				}
			}
		}
	}
	
	return bkeCaCerts, nil
}

// stringToExtKeyUsage converts a string usage to x509.ExtKeyUsage
func stringToExtKeyUsage(usage string) x509.ExtKeyUsage {
	switch usage {
	case "server auth":
		return x509.ExtKeyUsageServerAuth
	case "client auth":
		return x509.ExtKeyUsageClientAuth
	case "code signing":
		return x509.ExtKeyUsageCodeSigning
	case "email protection":
		return x509.ExtKeyUsageEmailProtection
	case "s/mime":
		return x509.ExtKeyUsageEmailProtection
	case "ipsec end system":
		return x509.ExtKeyUsageIPSECEndSystem
	case "ipsec tunnel":
		return x509.ExtKeyUsageIPSECTunnel
	case "ipsec user":
		return x509.ExtKeyUsageIPSECUser
	case "timestamping":
		return x509.ExtKeyUsageTimeStamping
	case "ocsp signing":
		return x509.ExtKeyUsageOCSPSigning
	case "microsoft sgc":
		return x509.ExtKeyUsageMicrosoftServerGatedCrypto
	case "netscape sgc":
		return x509.ExtKeyUsageNetscapeServerGatedCrypto
	default:
		// Return a default usage for unknown strings
		return x509.ExtKeyUsageServerAuth
	}
}