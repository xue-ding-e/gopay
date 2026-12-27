package huiju

import (
	"crypto"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func batchRemitClient(t *testing.T) (*httptest.Server, *FastpayClient) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatal(err)
		}
		var envelope map[string]string
		if err := json.Unmarshal(body, &envelope); err != nil {
			t.Fatal(err)
		}
		if envelope["mch_no"] != "SYNTHETIC_MERCHANT" || envelope["sign_type"] != "2" || envelope["sign"] == "" || envelope["method"] == MethodBatchRemit && envelope["sec_key"] == "" {
			keys := make([]string, 0, len(envelope))
			for key := range envelope {
				keys = append(keys, key)
			}
			t.Fatalf("batch envelope lost merchant or encryption fields keys=%v mch=%t type=%t sec=%d sign=%d", keys, envelope["mch_no"] != "", envelope["sign_type"] != "", len(envelope["sec_key"]), len(envelope["sign"]))
		}
		var data map[string]any
		if err := json.Unmarshal([]byte(envelope["data"]), &data); err != nil {
			t.Fatal(err)
		}
		method := envelope["method"]
		batchNo, _ := data["merchant_batch_no"].(string)
		if batchNo != "BATCH_1" || method != MethodBatchRemit && method != MethodBatchRemitQuery {
			t.Fatal("batch identity or method mismatch")
		}
		if method == MethodBatchRemit {
			rows, ok := data["details"].([]any)
			if !ok || len(rows) != 2 {
				t.Fatal("detail count mismatch")
			}
			row := rows[0].(map[string]any)
			if row["receiver_account_no"] == "123456" || row["receiver_name"] == "Alice" {
				t.Fatal("sensitive detail was not encrypted")
			}
		}
		result := `{"merchant_batch_no":"BATCH_1","request_count":2,"details":[]}`
		if method == MethodBatchRemit {
			result = `{"merchant_batch_no":"BATCH_1","status":"201","request_count":2,"accept_count":2,"details":[]}`
		} else {
			result = `{"merchant_batch_no":"BATCH_1","batch_status":"203","request_count":2,"details":[]}`
		}
		fields := map[string]string{"resp_code": "SUCCESS", "biz_code": "JS000000", "biz_msg": "ok", "mch_no": "SYNTHETIC_MERCHANT", "sign_type": "2", "data": result, "rand_str": strings.Repeat("r", 32)}
		pairs := FastpaySignString(fields)
		hash := md5.Sum([]byte(pairs))
		sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.MD5, hash[:])
		if err != nil {
			t.Fatal(err)
		}
		fields["sign"] = base64.StdEncoding.EncodeToString(sig)
		_ = json.NewEncoder(w).Encode(fields)
	}))
	client := &FastpayClient{
		MchNo: "SYNTHETIC_MERCHANT", priv: key, platformPub: &key.PublicKey,
		baseURL: server.URL, httpClient: server.Client(),
	}
	return server, client
}

func TestBatchRemitEncryptsDetailsAndChecksBatchIdentity(t *testing.T) {
	server, client := batchRemitClient(t)
	defer server.Close()
	req := BatchRemitRequest{MerchantBatchNo: "BATCH_1", Details: []BatchRemitDetail{
		{MerchantOrderNo: "ORDER_1", ReceiverAccountNo: "123456", ReceiverName: "Alice", ReceiverAccountType: "201", PaidAmount: "1.00", IsChecked: "202", PaidDesc: "desc", PaidUse: "201"},
		{MerchantOrderNo: "ORDER_2", ReceiverAccountNo: "654321", ReceiverName: "Bob", ReceiverAccountType: "201", PaidAmount: "2.00", IsChecked: "202", PaidDesc: "desc", PaidUse: "201"},
	}}
	result, err := client.SubmitBatchRemit(t.Context(), req)
	if err != nil || result == nil || result.Status != "201" || result.MerchantBatchNo != "BATCH_1" {
		t.Fatalf("batch submission failed: %+v %v", result, err)
	}
	query, err := client.QueryBatchRemit(t.Context(), "BATCH_1")
	if err != nil || query == nil || query.Status != "203" {
		t.Fatalf("batch query failed: %+v %v", query, err)
	}
}

func TestBatchRemitRejectsInvalidInputBeforeIO(t *testing.T) {
	client := &FastpayClient{MchNo: "M", baseURL: "https://gateway.invalid"}
	for _, req := range []BatchRemitRequest{
		{}, {MerchantBatchNo: "B", Details: []BatchRemitDetail{{MerchantOrderNo: "R", ReceiverAccountNo: "A", ReceiverName: "N", ReceiverAccountType: "201", PaidAmount: "0.00", IsChecked: "202", PaidUse: "201"}}},
		{MerchantBatchNo: "B", Details: []BatchRemitDetail{{MerchantOrderNo: "R", ReceiverAccountNo: "A", ReceiverName: "N", ReceiverAccountType: "204", PaidAmount: "1.00", IsChecked: "202", PaidUse: "201"}}},
	} {
		if result, err := client.SubmitBatchRemit(t.Context(), req); result != nil || !errors.Is(err, ErrInput) {
			t.Fatal("invalid batch was accepted")
		}
	}
}

func TestVerifyBatchRemitNotifyBindsBatchAndRejectsForeignData(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	client := &FastpayClient{MchNo: "SYNTHETIC_MERCHANT", priv: key, platformPub: &key.PublicKey, baseURL: "https://gateway.invalid"}
	data := `{"merchant_batch_no":"BATCH_1","batch_status":"203","details":[]}`
	fields := map[string]string{"method": MethodBatchRemit, "resp_code": "", "biz_code": "JS000000", "biz_msg": "", "mch_no": "SYNTHETIC_MERCHANT", "sign_type": "2", "data": data, "rand_str": strings.Repeat("r", 32)}
	hash := md5.Sum([]byte(FastpaySignString(fields)))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.MD5, hash[:])
	if err != nil {
		t.Fatal(err)
	}
	fields["sign"] = base64.StdEncoding.EncodeToString(sig)
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	result, err := client.VerifyBatchRemitNotify(t.Context(), raw, "BATCH_1")
	if err != nil || result == nil || result.Status != "203" {
		t.Fatalf("batch callback failed: %+v %v", result, err)
	}
	if result, err := client.VerifyBatchRemitNotify(t.Context(), raw, "OTHER"); result != nil || !errors.Is(err, ErrIdentity) {
		t.Fatal("foreign batch callback accepted")
	}
}
