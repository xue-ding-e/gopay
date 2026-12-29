package huifu

import (
	"testing"

	"github.com/go-pay/gopay"
)

func TestQuickbuckleValidators(t *testing.T) {
	onekey := OnekeyCardbindRequest{
		ReqSeqId: "REQ-ONEKEY", ReqDate: "20261229", HuifuId: "SHOP", OutCustId: "USER",
		BankId: "102", CardName: "测试用户", CertId: "110101199001010000", CertType: "01", CardMp: "13800000000", DcType: "D",
		AsyncReturnUrl: "https://merchant.invalid/bind",
	}
	withhold := WithholdApplyRequest{
		ReqSeqId: "REQ-WITHHOLD", ReqDate: "20261229", HuifuId: "SHOP", ReturnUrl: "https://merchant.invalid/return",
		OutCustId: "USER", OrderId: "ORDER", OrderDate: "20261229", CardId: "6222000000000000", CardName: "测试用户",
		CertType: "01", CertId: "110101199001010000", CardMp: "13800000000", CertValidityType: "1", CertBeginDate: "20200101", DcType: "D",
	}
	page := WithholdPageGetRequest{ReqSeqId: "REQ-PAGE", ReqDate: "20261229", HuifuId: "SHOP", OrderId: "ORDER", OrderDate: "20261229"}
	query := WithholdQueryRequest{ReqSeqId: "REQ-QUERY", ReqDate: "20261229", HuifuId: "SHOP", OutCustId: "USER", OrderId: "ORDER", OrderDate: "20261229"}
	cardInfo := BindCardinfoQueryRequest{ReqSeqId: "REQ-INFO", ReqDate: "20261229", HuifuId: "SHOP", ProductId: "PRODUCT", CardName: "测试用户", CertType: "01", CertNo: "110101199001010000", CardMobile: "13800000000", NotifyUrl: "https://merchant.invalid/card"}
	bank := BankQueryRequest{ReqSeqId: "REQ-BANK", ReqDate: "20261229", HuifuId: "SHOP", BizType: "QUICK_PAY", DcType: "D"}
	unbind := QuickbuckleUnbindRequest{ReqSeqId: "REQ-UNBIND", ReqDate: "20261229", HuifuId: "SHOP", OutCustId: "USER", TokenNo: "TOKEN"}
	userQuery := QuickbuckleQueryRequest{ReqSeqId: "REQ-USER", ReqDate: "20261229", HuifuId: "SHOP", OutCustId: "USER"}
	apply := QuickbuckleApplyRequest{ReqSeqId: "REQ-APPLY", ReqDate: "20261229", HuifuId: "SHOP", OutCustId: "USER", CardNo: "6222000000000000", CardName: "测试用户", CertNo: "110101199001010000", CertValidityType: "1", CertBeginDate: "20200101", MobileNo: "13800000000"}
	confirm := QuickbuckleConfirmRequest{ReqSeqId: "REQ-CONFIRM", ReqDate: "20261229", HuifuId: "SHOP", OrgReqSeqId: "REQ-APPLY", OrgReqDate: "20261229", VerifyCode: "123456"}

	checks := []struct {
		name string
		ok   func() error
		bad  func()
	}{
		{"one-key card binding", func() error { return ValidateOnekeyCardbindRequest(onekey) }, func() { onekey.CardMp = "" }},
		{"withhold binding", func() error { return ValidateWithholdApplyRequest(withhold) }, func() { withhold.OrderDate = "20260230" }},
		{"withhold page", func() error { return ValidateWithholdPageGetRequest(page) }, func() { page.OrderId = "" }},
		{"withhold query", func() error { return ValidateWithholdQueryRequest(query) }, func() { query.OutCustId = "" }},
		{"card information query", func() error { return ValidateBindCardinfoQueryRequest(cardInfo) }, func() { cardInfo.NotifyUrl = "http://merchant.invalid/card" }},
		{"bank query", func() error { return ValidateBankQueryRequest(bank) }, func() { bank.DcType = "" }},
		{"unbind", func() error { return ValidateQuickbuckleUnbindRequest(unbind) }, func() { unbind.TokenNo = "" }},
		{"binding query", func() error { return ValidateQuickbuckleQueryRequest(userQuery) }, func() { userQuery.OutCustId = "" }},
		{"v3 binding application", func() error { return ValidateQuickbuckleApplyRequest(apply) }, func() { apply.MobileNo = "" }},
		{"v3 binding confirmation", func() error { return ValidateQuickbuckleConfirmRequest(confirm) }, func() { confirm.OrgReqDate = "" }},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			if err := tc.ok(); err != nil {
				t.Fatalf("valid request rejected: %v", err)
			}
			tc.bad()
			if err := tc.ok(); err == nil {
				t.Fatal("invalid request accepted")
			}
		})
	}
}

func TestValidateQuickbuckleRequestUsesFixedRoutes(t *testing.T) {
	base := func() gopay.BodyMap {
		return gopay.BodyMap{"huifu_id": "SHOP", "req_date": "20261229", "req_seq_id": "REQ"}
	}
	requests := map[string]gopay.BodyMap{
		OnekeyCardbindPath:     base().Set("out_cust_id", "USER").Set("bank_id", "102").Set("card_name", "NAME").Set("cert_id", "CERT").Set("cert_type", "01").Set("card_mp", "13800000000").Set("dc_type", "D"),
		WithholdApplyPath:      base().Set("return_url", "https://merchant.invalid/return").Set("out_cust_id", "USER").Set("order_id", "ORDER").Set("order_date", "20261229").Set("card_id", "CARD").Set("card_name", "NAME").Set("cert_type", "01").Set("cert_id", "CERT").Set("card_mp", "13800000000").Set("cert_validity_type", "1").Set("cert_begin_date", "20200101").Set("dc_type", "D"),
		WithholdPageGetPath:    base().Set("order_id", "ORDER").Set("order_date", "20261229"),
		WithholdQueryPath:      base().Set("out_cust_id", "USER").Set("order_id", "ORDER").Set("order_date", "20261229"),
		BindCardinfoQueryPath:  base().Set("product_id", "PRODUCT").Set("card_name", "NAME").Set("cert_type", "01").Set("cert_no", "CERT").Set("card_mobile", "13800000000").Set("notify_url", "https://merchant.invalid/card"),
		BankQueryPath:          base().Set("biz_type", "QUICK_PAY").Set("dc_type", "D"),
		QuickbuckleUnbindPath:  base().Set("out_cust_id", "USER").Set("token_no", "TOKEN"),
		QuickbuckleQueryPath:   base().Set("out_cust_id", "USER"),
		QuickbuckleApplyPath:   base().Set("out_cust_id", "USER").Set("card_no", "CARD").Set("card_name", "NAME").Set("cert_no", "CERT").Set("cert_validity_type", "1").Set("cert_begin_date", "20200101").Set("mobile_no", "13800000000"),
		QuickbuckleConfirmPath: base().Set("org_req_seq_id", "REQ-APPLY").Set("org_req_date", "20261229").Set("verify_code", "123456"),
	}
	for path, request := range requests {
		if err := ValidateQuickbuckleRequest(path, request); err != nil {
			t.Errorf("fixed route %q rejected shared request: %v", path, err)
		}
	}
	if err := ValidateQuickbuckleRequest("/v2/unknown", requests[QuickbuckleQueryPath]); err == nil {
		t.Fatal("unknown route accepted")
	}
	request := requests[QuickbuckleQueryPath]
	request["sign"] = "provided-by-user"
	if err := ValidateQuickbuckleRequest(QuickbuckleQueryPath, request); err == nil {
		t.Fatal("envelope field accepted")
	}
}
