package huifu

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestInjectedHTTPClientDisablesRedirects(t *testing.T) {
	_, _, merchantPriv, _, _, platformPub := huifuFixtureKeys(t)
	client, err := NewClient(Config{
		ProductID: "PRODUCT", SysID: "MERCHANT", RsaMerchantPrivateKey: merchantPriv,
		RsaHuifuPublicKey: platformPub, BaseURL: "https://fixture.invalid",
		HTTPClient: &http.Client{Timeout: 90 * time.Second},
	})
	if err != nil {
		t.Fatal(err)
	}
	if client.httpClient.CheckRedirect(nil, nil) != http.ErrUseLastResponse || client.httpClient.Timeout != 60*time.Second {
		t.Fatal("injected HTTP policy was not restricted")
	}
	copyClient, err := client.WithHttpClient(&http.Client{Timeout: time.Second})
	if err != nil || copyClient.httpClient.CheckRedirect(nil, nil) != http.ErrUseLastResponse {
		t.Fatal("copied HTTP policy was not restricted")
	}
}

func TestExecuteDoesNotExposeHTTPBody(t *testing.T) {
	_, _, merchantPriv, _, _, platformPub := huifuFixtureKeys(t)
	client, err := NewClient(Config{
		ProductID: "PRODUCT", SysID: "MERCHANT", RsaMerchantPrivateKey: merchantPriv,
		RsaHuifuPublicKey: platformPub, BaseURL: "https://fixture.invalid",
		HTTPClient: &http.Client{Transport: huifuRoundTripFunc(func(req *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusBadGateway, Body: io.NopCloser(strings.NewReader("private-provider-body")), Request: req}, nil
		})},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.Execute(t.Context(), JSPayPath, JSPayRequest{ReqSeqId: "REQ-1"}); err == nil || strings.Contains(err.Error(), "private-provider-body") {
		t.Fatal("HTTP error exposed provider body")
	} else {
		var httpErr *HTTPError
		if !errors.As(err, &httpErr) || httpErr.StatusCode != http.StatusBadGateway {
			t.Fatalf("wrong HTTP error: %v", err)
		}
	}
}

func TestHuifuRejectsDuplicateEnvelopeFields(t *testing.T) {
	_, _, merchantPriv, _, _, platformPub := huifuFixtureKeys(t)
	client, err := NewClient(Config{ProductID: "PRODUCT", SysID: "MERCHANT", RsaMerchantPrivateKey: merchantPriv, RsaHuifuPublicKey: platformPub})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.decodeResponse(http.StatusOK, []byte(`{"sign":"a","sign":"b","data":{"resp_code":"00000000"}}`)); err == nil {
		t.Fatal("duplicate response field accepted")
	}
	if _, err := client.VerifyCallback([]byte(`{"sign":"a","sign":"b","resp_data":"{}"}`)); err == nil {
		t.Fatal("duplicate callback field accepted")
	}
}
