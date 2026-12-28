package yeepay

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
)

func TestPayoutBusinessResponseDoesNotAssumePaid(t *testing.T) {
	var pending = json.RawMessage(`{"returnCode":"UA00000","status":"REQUEST_ACCEPT","requestNo":"PAYOUTTEST_1"}`)
	var data, err = parsePayoutResponse(pending, nil)
	if err != nil || string(data) != string(pending) {
		t.Fatalf("accepted result lost: %s %v", data, err)
	}
	var rejected = json.RawMessage(`{"returnCode":"UA30045","returnMsg":"风控拦截","requestNo":"PAYOUTTEST_1"}`)
	data, err = parsePayoutResponse(rejected, nil)
	if err == nil || string(data) != string(rejected) {
		t.Fatalf("provider rejection must retain evidence: %s %v", data, err)
	}
	var transportErr = errors.New("request timed out")
	if _, err := parsePayoutResponse(nil, transportErr); !errors.Is(err, transportErr) {
		t.Fatal("transport failure must remain uncertain")
	}
	if _, err := parsePayoutResponse(json.RawMessage(`{"status":"SUCCESS"}`), nil); err == nil {
		t.Fatal("missing business code must not be accepted")
	}
}

func TestPayoutParamsBindMerchantWithoutMutatingInput(t *testing.T) {
	var input = map[string]string{
		"requestNo": "PAYOUTTEST_1", "orderAmount": "0.01",
		"receiveType": "REAL_TIME", "receiverAccountNo": "FIXTURE_ACCOUNT",
		"receiverAccountName": "测试账号", "bankAccountType": "DEBIT_CARD",
		"receiverBankCode": "ICBC",
	}
	var params, err = buildPayoutParams("merchant", "", input)
	if err != nil || params["merchantNo"] != "merchant" || params["parentMerchantNo"] != "merchant" {
		t.Fatalf("merchant binding failed: %v", err)
	}
	if _, found := input["merchantNo"]; found {
		t.Fatal("input was mutated")
	}
	input["merchantNo"] = "another-merchant"
	if _, err := buildPayoutParams("merchant", "", input); err == nil {
		t.Fatal("request must not override configured merchant")
	}
	delete(input, "merchantNo")
	delete(input, "receiverBankCode")
	if _, err := buildPayoutParams("merchant", "", input); err == nil {
		t.Fatal("missing bank identification must be rejected before dispatch")
	}
}

func TestPayoutNilClient(t *testing.T) {
	var client *Client
	if _, err := client.CreatePayout(nil); err == nil {
		t.Fatal("nil client must fail before I/O")
	}
	if _, err := client.QueryPayout("PAYOUTTEST_1"); err == nil {
		t.Fatal("nil client must fail before I/O")
	}
}

func TestPayoutQueryContextCancellation(t *testing.T) {
	var service offlineService
	c, err := NewClientWithSecurity(Config{AppKey: "a", MerchantNo: "m"}, &service)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.QueryPayoutContext(ctx, "PAYOUTTEST_1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("payout query cancellation lost: %v", err)
	}
}
