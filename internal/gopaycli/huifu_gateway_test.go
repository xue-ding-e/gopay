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
