package gopaycli

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
)

func TestYeePayGateway(t *testing.T) {
	_, platform := gatewayKeys(t, "YEEPAY")
	t.Setenv("GOPAY_YEEPAY_APP_KEY", "app")
	for _, tc := range []struct {
		cmd, path, data, outcome string
		exit                     int
	}{
		{"payout-submit", "account/pay/order", `{"returnCode":"UA00000","requestNo":"R","orderNo":"Y","status":"REQUEST_ACCEPT"}`, "accepted", 0},
		{"payout-query --request-no R", "account/pay/system/query", `{"returnCode":"UA00000","requestNo":"R","orderNo":"Y","merchantNo":"M","status":"SUCCESS","isReversed":true,"orderAmount":"1.00"}`, "reversed", 3},
	} {
		t.Run(tc.cmd, func(t *testing.T) {
			args := strings.Fields("yeepay " + tc.cmd + " --merchant-no M --amount 1.00")
			var input string
			switch args[1] {
			case "payout-submit":
				args = payoutArgs()
				input = payoutBody
			}
			res := online(t, args, input, func(req *http.Request) *http.Response {
				if req.URL.Host != "openapi.yeepay.com" || req.URL.Path != "/yop-center/rest/v1.0/"+tc.path || req.Header.Get("Authorization") == "" || req.ParseForm() != nil || req.Form.Get("merchantNo") != "M" {
					t.Fatal("YOP request mismatch")
				}
				if args[1] == "payout-submit" && req.Form.Get("receiverAccountNo") != "private-account" {
					t.Error("recipient lost")
				}
				body := `{"state":"SUCCESS","result":` + tc.data + `}`
				r := reply(req, body)
				r.Header.Set("X-Yop-Sign", sign256(t, platform, body, base64.RawURLEncoding))
				return r
			}, tc.exit)
			if res.Outcome != tc.outcome || res.IsReversed != (tc.outcome == "reversed") {
				t.Error("wrong outcome", res.Outcome)
			}
		})
	}
}
