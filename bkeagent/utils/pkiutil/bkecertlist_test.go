package pkiutil

import (
	"testing"
	"time"
)

func Test_parseDuration(t *testing.T) {

	tests := []struct {
		name  string
		input string
		want  time.Duration
	}{
		{
			"correct test",
			"87600h",
			87600 * time.Hour,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parseDuration(tt.input); got != tt.want {
				t.Errorf("parseDuration() = %v, want %v", got, tt.want)
			}
		})
	}
}

//func TestGetUserCustomCerts(t *testing.T) {
//	wantCerts := Certificates{}
//
//	n := 10
//	for i := 0; i < n; i++ {
//		csr := GetCSRSpec()
//		signPolicy := GetSigningPolicy()
//
//		cert := &BKECert{
//			Name:     csr.CN,
//			CAName:   "cluster-ca",
//			LongName: "",
//			BaseName: "",
//			PkiPath:  KubernetesDir,
//			Config: CertConfig{
//				Config: certutil.Config{
//					CommonName:   csr.CN,
//					Organization: extractField(csr.Names, "O"),
//					Usages:       []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
//				},
//				Validity:           parseDuration(signPolicy.Expiry),
//				PublicKeyAlgorithm: x509.RSA,
//				KeySize:            csr.Key.Size,
//				Country:            extractField(csr.Names, "C"),
//				Province:           extractField(csr.Names, "ST"),
//				Locality:           extractField(csr.Names, "L"),
//				OrganizationalUnit: extractField(csr.Names, "OU"),
//			},
//		}
//
//		wantCerts = append(wantCerts, cert)
//	}
//
//	tests := []struct {
//		name string
//		want Certificates
//	}{
//		{
//			name: "generate 10 user custom certs",
//			want: wantCerts,
//		},
//	}
//
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//			if got := GetUserCustomCerts(); !reflect.DeepEqual(got, tt.want) {
//				t.Errorf("GetUserCustomCerts() = %v, want %v", got, tt.want)
//			}
//		})
//	}
//}
