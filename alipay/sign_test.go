package alipay

import (
	"testing"

	"github.com/go-pay/gopay"
)

func TestSyncVerifySignRejectsInvalidKey(t *testing.T) {
	err := verifySign(`{"code":"10000","msg":"Success"}`, "invalid-signature", RSA2, "invalid-public-key")
	if err == nil {
		t.Fatal("invalid public key accepted")
	}
}

func TestVerifySignRejectsInvalidKey(t *testing.T) {
	bm := gopay.BodyMap{
		"sign":      "invalid-signature",
		"sign_type": RSA2,
		"app_id":    "APP_ID_REQUIRED",
	}

	ok, err := VerifySign("invalid-public-key", bm)
	if err == nil || ok {
		t.Fatalf("invalid public key accepted, ok=%v err=%v", ok, err)
	}
}

func TestVerifySignWithCertRejectsInvalidCertificate(t *testing.T) {
	bm := gopay.BodyMap{
		"sign":      "invalid-signature",
		"sign_type": RSA2,
		"app_id":    "APP_ID_REQUIRED",
	}

	ok, err := VerifySignWithCert([]byte("invalid-certificate"), bm)
	if err == nil || ok {
		t.Fatalf("invalid certificate accepted, ok=%v err=%v", ok, err)
	}
}

func TestGetCertSNRejectsMissingCertificate(t *testing.T) {
	if _, err := GetCertSN([]byte("invalid-certificate")); err == nil {
		t.Fatal("invalid certificate accepted")
	}
}

func TestGetRootCertSNRejectsMissingCertificate(t *testing.T) {
	if _, err := GetRootCertSN([]byte("invalid-certificate")); err == nil {
		t.Fatal("invalid root certificate accepted")
	}
}
