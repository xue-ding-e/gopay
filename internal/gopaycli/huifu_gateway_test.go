package gopaycli

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/go-pay/gopay/huifu"
)

func TestHuifuSignedGateway(t *testing.T) {
	m, p := gatewayKeys(t, "HUIFU")
	for _, tc := range []struct {
		args                    []string
		input, path, raw, state string
		exit                    int
	}{
		{hfArgs(), hfPayBody, huifu.JSPayPath, `{"req_seq_id":"REQ","huifu_id":"M","trans_stat":"P","trans_amt":"1.00","pay_info":"private-token","hf_seq_id":"H","resp_code":"00000100"}`, "accepted", 0},
		{strings.Fields("huifu scanpay-query --sys-id M --product-id PROD --request-no REQ --request-date 20261011 --amount 1.00"), "", huifu.ScanpayQueryPath, `{"org_req_seq_id":"REQ","huifu_id":"M","trans_amt":1.00,"org_hf_seq_id":"H","trans_stat":"S","resp_code":"00000000"}`, "succeeded", 0},
		{strings.Fields("huifu scanpay-refund-query --sys-id M --product-id PROD --request-no REQ --request-date 20261011 --amount 1.00"), "", huifu.ScanpayRefundQueryPath, `{"org_req_seq_id":"REQ","huifu_id":"M","ord_amt":"1.00","org_hf_seq_id":"HF","trans_stat":"F","resp_code":"00000000"}`, "failed", 3},
		{strings.Fields("huifu scanpay-query --sys-id M --product-id PROD --request-no REQ --request-date 20261011 --amount 1.00"), "", huifu.ScanpayQueryPath, `{"org_req_seq_id":"WRONG","huifu_id":"M","trans_amt":1.00,"org_hf_seq_id":"H","trans_stat":"S","resp_code":"00000000"}`, "unknown", 4},
	} {
		t.Run(tc.state, func(t *testing.T) {
			res := online(t, tc.args, tc.input, func(r *http.Request) *http.Response {
				var sent struct {
					Sign  string
					Data  json.RawMessage
					SysID string `json:"sys_id"`
				}
				if r.URL.String() != huifu.TestBaseURL+tc.path || json.NewDecoder(r.Body).Decode(&sent) != nil || sent.SysID != "M" {
					t.Fatal("Huifu gateway HTTP mismatch")
				}
				digest := sha256.Sum256(sent.Data)
				sig, err := base64.StdEncoding.DecodeString(sent.Sign)
				if err != nil || rsa.VerifyPKCS1v15(&m.PublicKey, crypto.SHA256, digest[:], sig) != nil {
					t.Fatal("unsigned request")
				}
				if tc.path == huifu.ScanpayQueryPath && !strings.Contains(string(sent.Data), `"org_req_date":"20261011"`) {
					t.Fatal("original date missing")
				}
				return reply(r, `{"sys_id":"M","product_id":"PROD","sign":"`+sign256(t, p, tc.raw, base64.StdEncoding)+`","data":`+tc.raw+`}`)
			}, tc.exit)
			if res.Outcome != tc.state || res.Environment != "test" {
				t.Error("unexpected evidence", res.Outcome)
			}
		})
	}
}

func TestHuifuPaymentCallback(t *testing.T) {
	_, p := gatewayKeys(t, "HUIFU")
	args := strings.Fields("huifu payment-notify --sys-id M --product-id PROD --request-no R --amount 1.00 --request-file -")
	const data = `{"huifu_id":"M","req_seq_id":"R","trans_amt":"1.00","trans_stat":"S","hf_seq_id":"H","resp_code":"00000000"}`
	wire := asJSON(t, map[string]string{"resp_code": "00000000", "resp_data": data, "sign": sign256(t, p, data, base64.StdEncoding)})
	if res := invoke(t, runner{}, args, wire, 0); res.Sent || res.Outcome != "succeeded" {
		t.Error("unverified callback")
	}
	invoke(t, runner{}, args, strings.Replace(wire, "1.00", "2.00", 1), 4)
}
