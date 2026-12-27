package yeepay

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/yop-platform/yop-go-sdk/yop/auth"
	"github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
)

func TestSDKSigningHookRedactsOnlyKnownMessages(t *testing.T) {
	var output bytes.Buffer
	logger := logrus.New()
	logger.SetOutput(&output)
	logger.SetFormatter(&logrus.TextFormatter{DisableTimestamp: true})
	logger.AddHook(sdkSigningLogHook{})
	for _, prefix := range []string{
		"authString:", "contentHash:", "canonicalRequest:",
		"signature:", "Authorization:", "encodedParameters:",
	} {
		logger.Info(prefix + "SECRET_PAYMENT_DATA")
	}
	logger.WithField("operation", "query").Info("ordinary application message")
	logger.Info("requestId:test-request")
	logger.Info("statusCode:200")
	if strings.Contains(output.String(), "SECRET_PAYMENT_DATA") {
		t.Fatal("SDK signing material reached the log sink")
	}
	for _, expected := range []string{"ordinary application message", "operation=query", "requestId:test-request", "statusCode:200"} {
		if !strings.Contains(output.String(), expected) {
			t.Fatalf("unrelated logging was lost: %s", expected)
		}
	}
}

func TestRealSDKSigningDoesNotLogCredentialsOrParameters(t *testing.T) {
	// Test-only capture; production never changes logger output per request.
	logger := logrus.StandardLogger()
	previousOutput := logger.Out
	var output bytes.Buffer
	logger.SetOutput(&output)
	t.Cleanup(func() { logger.SetOutput(previousOutput) })
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}
	r := request.BuildYopRequest()
	r.HttpMethod, r.ApiUri = "POST", "/rest/v1.0/cashier/unified/order"
	r.AppId = "app_SECRET_APP_ID"
	r.IsvPriKey = request.IsvPriKey{CertType: request.RSA2048, Value: base64.StdEncoding.EncodeToString(der)}
	r.Headers[constants.YOP_APPKEY_HEADER_KEY] = r.AppId
	r.AddParam("receiverAccountNo", "SECRET_BANK_ACCOUNT")
	r.AddParam("payerInfo", "SECRET_PAYER_INFO")
	var signer auth.RsaSigner
	if err := signer.SignRequest(*r); err != nil {
		t.Fatal(err)
	}
	if r.Headers[constants.AUTHORIZATION] == "" {
		t.Fatal("offline test did not perform actual SDK signing")
	}
	for _, secret := range []string{
		r.AppId, "SECRET_BANK_ACCOUNT", "SECRET_PAYER_INFO",
		r.IsvPriKey.Value, r.Headers[constants.AUTHORIZATION],
	} {
		if strings.Contains(output.String(), secret) {
			t.Fatal("real SDK signing leaked sensitive data")
		}
	}
	if !strings.Contains(output.String(), "YeePay SDK signing detail redacted") {
		t.Fatal("expected SDK signing messages were not exercised")
	}
}
