package yeepay

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestQueryCardBINUsesOnlySignedReadEndpoint(t *testing.T) {
	const cardNo = "0000000000000000"
	var method, path, gotCard string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		if err := r.ParseForm(); err != nil {
			t.Error(err)
		}
		gotCard = r.Form.Get("bankCardNo")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"result":{"code":"NOP00000","bankCode":"ICBC","bankName":"中国工商银行","bankCardType":"DEBIT","cardOrg":"UPOP","bankCardNo":"0000000000000000"}}`))
	}))
	defer server.Close()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	privateKey, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	client, err := NewClient("app_test", "merchant", "merchant", base64.StdEncoding.EncodeToString(privateKey), "", server.URL)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.QueryCardBIN(context.Background(), cardNo)
	if err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPost || path != cardBINPath || gotCard != cardNo || result.BankCode != "ICBC" || result.BankCardType != "DEBIT" {
		t.Fatalf("unexpected BIN query method=%s path=%s matched=%t result=%+v", method, path, gotCard == cardNo, result)
	}
	serialized, err := json.Marshal(result)
	if err != nil || strings.Contains(string(serialized), cardNo) {
		t.Fatalf("BIN result leaked card: %v", err)
	}
}

func TestParseCardBINResultRejectsFailureAndInvalidCardType(t *testing.T) {
	for _, raw := range []string{
		`{"code":"NOP00001","bankCode":"ICBC","bankName":"中国工商银行","bankCardType":"DEBIT"}`,
		`{"code":"NOP00000","bankCode":"ICBC","bankName":"中国工商银行","bankCardType":"UNKNOWN"}`,
		`{"code":"NOP00000","bankCode":"","bankName":"中国工商银行","bankCardType":"DEBIT"}`,
	} {
		if _, err := ParseCardBINResult(json.RawMessage(raw)); err == nil {
			t.Fatal("accepted invalid BIN result")
		}
	}
}

func TestQueryCardBINHonorsCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := (&Client{}).QueryCardBIN(ctx, "0000000000000000"); err != context.Canceled {
		t.Fatalf("canceled BIN lookup continued: %v", err)
	}
}
