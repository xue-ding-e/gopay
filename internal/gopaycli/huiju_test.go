package gopaycli

import (
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/go-pay/gopay/huiju"
)

func joinReply(t *testing.T, raw, canonical string) string {
	t.Helper()
	sum := md5.Sum([]byte(canonical + "fixture-secret"))
	return strings.TrimSuffix(raw, "}") + `,"hmac":"` + hex.EncodeToString(sum[:]) + `"}`
}

func TestAggregateGateway(t *testing.T) {
	t.Setenv("GOPAY_HUIJU_API_KEY", "fixture-secret")
	for _, tc := range []struct {
		args, path, body, canonical, outcome string
		code                                 int
	}{
		{"aggregate-prepay --order-no O --amount 1.00 --product-name demo --trade-merchant-no T", "uniPay", `{"r0_Version":"2.6","r1_MerchantNo":"M","r2_OrderNo":"O","r3_Amount":1.00,"r4_Cur":"1","r6_FrpCode":"WEIXIN_NATIVE","r7_TrxNo":"X","ra_Code":"100","rc_Result":"private-token"}`, "2.6MO1.001WEIXIN_NATIVEX100private-token", "accepted", 0},
		{"aggregate-query --order-no O --amount 1.00 --transaction X --product WEIXIN_NATIVE", "queryOrder", `{"r0_Version":"2.6","r1_MerchantNo":"M","r2_OrderNo":"O","r3_Amount":1.00,"r5_TrxNo":"X","r8_FrpCode":"WEIXIN_NATIVE","ra_Status":100,"rb_Code":"100"}`, "2.6MO1.00XWEIXIN_NATIVE100100", "succeeded", 0},
		{"aggregate-query --order-no O --amount 1.00", "queryOrder", `{"r0_Version":"2.6","r1_MerchantNo":"M","r2_OrderNo":"O","r3_Amount":2.00,"r5_TrxNo":"X","ra_Status":100,"rb_Code":"100"}`, "2.6MO2.00X100100", "unknown", 4},
	} {
		t.Run(tc.args, func(t *testing.T) {
			args := strings.Fields("huiju " + tc.args + " --merchant-no M")
			path := filepath.Join(privateDir(t), "qr.json")
			if tc.path == "uniPay" {
				args = append(args, "--launch-file", path)
			}
			res := online(t, args, "", func(r *http.Request) *http.Response {
				if r.URL.String() != "https://trade.joinpay.com/tradeRt/"+tc.path || r.ParseForm() != nil || r.PostForm.Get("p1_MerchantNo") != "M" || r.PostForm.Get("hmac") == "" {
					t.Fatal("invalid aggregate call")
				}
				return reply(r, joinReply(t, tc.body, tc.canonical))
			}, tc.code)
			if res.Outcome != tc.outcome {
				t.Fatal(res.Outcome)
			}
			if tc.path == "uniPay" {
				b, err := os.ReadFile(path)
				if err != nil || !res.LaunchSaved || !strings.Contains(string(b), "private-token") {
					t.Fatal("missing QR code")
				}
			}
		})
	}
}

func joinEnvelope(t *testing.T, key *rsa.PrivateKey, data string, sync bool, sec string) string {
	t.Helper()
	var m = map[string]string{"mch_no": "M", "sign_type": "2", "biz_code": "JS000000", "biz_msg": "ok", "rand_str": strings.Repeat("r", 32), "data": data}
	if sync {
		m["resp_code"] = "SUCCESS"
	}
	var pairs []string
	for k, v := range m {
		pairs = append(pairs, k+"="+v)
	}
	slices.Sort(pairs)
	digest := md5.Sum([]byte(strings.Join(pairs, "&")))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.MD5, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	m["sign"] = base64.StdEncoding.EncodeToString(sig)
	if sec != "" {
		m["sec_key"] = sec
	}
	return asJSON(t, m)
}

func TestRemitCommands(t *testing.T) {
	merchant, platform := gatewayKeys(t, "HUIJU")
	session := rand.Text()[:16]
	enc, err := huiju.RsaEncryptPKCS1(session, &merchant.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	account, err := huiju.AesECBEncrypt("private-account", session)
	if err != nil {
		t.Fatal(err)
	}
	name, err := huiju.AesECBEncrypt("private-name", session)
	if err != nil {
		t.Fatal(err)
	}
	data := asJSON(t, map[string]string{"merchant_order_no": "O", "platform_serial_no": "T", "status": "205", "paid_amount": "1.00", "receiver_account_no": account, "receiver_name": name})
	for _, cmd := range []string{"remit-submit", "remit-query"} {
		args := remitArgs()
		args[1] = cmd
		res := online(t, args, remitBody, func(r *http.Request) *http.Response {
			var env map[string]string
			if r.URL.Path != "/remit" || json.NewDecoder(r.Body).Decode(&env) != nil || strings.Contains(env["data"], "private-") {
				t.Fatal("plaintext remit or wrong gateway")
			}
			if cmd == "remit-submit" {
				if env["method"] != "pay.singlePay" || env["sec_key"] == "" {
					t.Fatal("invalid submit")
				}
				return reply(r, joinEnvelope(t, platform, `{"merchant_order_no":"O","status":"201"}`, true, ""))
			}
			if env["method"] != "pay.singlePayQuery" || env["data"] != `{"merchant_order_no":"O"}` {
				t.Fatal("query sent receiver")
			}
			return reply(r, joinEnvelope(t, platform, data, true, enc))
		}, 0)
		if res.Accepted != (cmd == "remit-submit") || res.Amount != "1.00" {
			t.Fatal("wrong remit outcome")
		}
	}
}
