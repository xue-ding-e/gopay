package gopaycli

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-pay/gopay/huifu"
)

const huifuFlags = "sys-id product-id merchant-no environment" + keyFlags

func huifuCommands() []command {
	return []command{
		{"huifu request", routed, "按 SDK 固定路径调用汇付接口，写操作按路径识别并单独确认", huifuFlags + " operation path request-file amount confirm launch-file", prepareHuifu},
		{"huifu scanpay-query", query, "按原支付日期和流水号查询扫码订单", huifuFlags + " request-date request-no amount transaction", prepareHuifu},
		{"huifu scanpay-refund-query", query, "按退款请求日期和流水号查询退款", huifuFlags + " request-date request-no amount transaction", prepareHuifu},
		{"huifu payment-notify", verify, "验证汇付支付通知的原始 resp_data", huifuFlags + " request-no amount transaction request-file", prepareHuifu},
	}
}

// Classify by the actual SDK route. An operator-supplied label never turns a
// payment, refund or close into a read-only query.
func huifuOperation(path string) string {
	switch path {
	case huifu.ScanpayQueryPath, huifu.ScanpayRefundQueryPath, huifu.OnlinePaymentQueryPath, huifu.QuickbuckleQueryPath:
		return "query"
	case huifu.JSPayPath, huifu.QuickpayFrontpayPath, huifu.QuickpayPayPath:
		return "submit"
	case huifu.ScanpayRefundPath:
		return "refund"
	case huifu.ScanpayClosePath:
		return "close"
	default:
		return ""
	}
}

func prepareHuifu(c *call) error {
	a := c.args
	path, operation := a["path"], a["operation"]
	if c.name == "huifu request" {
		if operation == "" {
			operation = "query"
		}
		if op := huifuOperation(path); op == "" || op != operation {
			return invalid("unsupported Huifu operation or path mismatch")
		}
		c.kind = query
		if operation != "query" {
			c.kind = submit
		}
		if a["launch-file"] != "" && path != huifu.JSPayPath && path != huifu.QuickpayFrontpayPath {
			return invalid("requested operation has no launch data")
		}
	} else {
		switch c.name {
		case "huifu scanpay-query":
			path = huifu.ScanpayQueryPath
		case "huifu scanpay-refund-query":
			path = huifu.ScanpayRefundQueryPath
		}
	}
	c.Environment = a["environment"]
	if c.Environment == "" {
		c.Environment = "test"
	}
	target := huifu.TestBaseURL
	switch c.Environment {
	case "test":
	case "production":
		target = huifu.ProductionBaseURL
	default:
		return invalid("Huifu environment must be test or production")
	}
	u, err := url.Parse(target)
	if err != nil {
		return err
	}
	c.host = u.Host
	c.merchant = a["merchant-no"]
	if c.merchant == "" {
		c.merchant = a["sys-id"]
	}
	if !validID(c.merchant, 32) || !validID(a["sys-id"], 32) || !validID(a["product-id"], 32) {
		return invalid("invalid Huifu merchant, system or product")
	}
	c.Product = a["product-id"]
	var fields map[string]string
	if c.kind == verify {
		if c.merchant != a["sys-id"] {
			return invalid("provide a merchant-bound callback configuration")
		}
		if !validID(a["request-no"], 128) || len(c.body) == 0 || !validYuan(a["amount"]) {
			return invalid("provide the original reference, amount and callback")
		}
		c.Reference, c.Amount, c.Unit = a["request-no"], a["amount"], "yuan"
	} else if c.name == "huifu request" {
		fields, err = c.textFields(huifuRequestFields(path))
		if err != nil {
			return err
		}
	} else {
		fields = map[string]string{"huifu_id": c.merchant, "org_req_seq_id": a["request-no"], "org_req_date": a["request-date"]}
	}
	if c.kind != verify {
		if err = c.prepareHuifuFields(path, fields); err != nil {
			return err
		}
	}
	if v := a["transaction"]; v != "" && !validID(v, 128) {
		return invalid("invalid transaction")
	}
	c.execute = func(ctx context.Context, h *http.Client) (evidence, error) {
		private, public, err := c.keys("HUIFU")
		if err != nil {
			return evidence{}, err
		}
		client, err := huifu.NewClient(huifu.Config{ProductID: c.Product, SysID: a["sys-id"], IsProd: c.Environment == "production", RsaMerchantPrivateKey: private, RsaHuifuPublicKey: public, HTTPClient: h})
		if err != nil {
			return evidence{}, err
		}
		if c.kind == verify {
			n, err := client.VerifyCallback(c.body)
			if err != nil {
				return evidence{}, err
			}
			return c.huifuEvidence(path, n.DataString)
		}
		v, err := client.Execute(ctx, path, fields)
		if err != nil {
			return evidence{}, err
		}
		return c.huifuEvidence(path, v.DataString)
	}
	return nil
}

func huifuRequestFields(path string) string {
	const ids = "huifu_id req_seq_id req_date"
	const original = "org_req_date org_req_seq_id org_hf_seq_id"
	switch path {
	case huifu.ScanpayQueryPath, huifu.ScanpayRefundQueryPath:
		return "huifu_id " + original
	case huifu.OnlinePaymentQueryPath:
		return "huifu_id pay_type " + original
	case huifu.QuickbuckleQueryPath:
		return ids + " out_cust_id"
	case huifu.JSPayPath:
		return ids + " goods_desc trade_type trans_amt notify_url wx_data alipay_data terminal_device_data risk_check_data expire_time"
	case huifu.ScanpayRefundPath:
		return ids + " " + original + " ord_amt notify_url remark terminal_device_data"
	case huifu.ScanpayClosePath:
		return ids + " " + original
	case huifu.QuickpayFrontpayPath:
		return ids + " trans_amt extend_pay_data terminal_device_data risk_check_data notify_url order_type request_type"
	case huifu.QuickpayPayPath:
		return ids + " sms_code"
	}
	return ""
}

func (c *call) prepareHuifuFields(path string, b map[string]string) error {
	if b["huifu_id"] != c.merchant {
		return invalid("Huifu merchant mismatch")
	}
	if b["notify_url"] != "" && !httpsURL(b["notify_url"]) {
		return invalid("invalid notify_url")
	}
	c.scope = "payment"
	switch huifuOperation(path) {
	case "refund":
		c.scope = "refund"
	case "close":
		c.scope = "close"
	case "submit":
		if path == huifu.QuickpayPayPath {
			c.scope = "quickpay-confirm"
		}
	}
	if c.kind == submit || path == huifu.QuickbuckleQueryPath {
		c.Reference = b["req_seq_id"]
		if !date(b["req_date"]) || !validID(c.Reference, 128) {
			return invalid("invalid req_date or req_seq_id")
		}
	} else {
		c.Reference = b["org_req_seq_id"]
		if !validID(c.Reference, 128) || !date(b["org_req_date"]) {
			return invalid("original date and request ID required")
		}
	}
	if c.scope == "refund" || c.scope == "close" {
		if !date(b["org_req_date"]) || !validID(b["org_req_seq_id"], 128) && !validID(b["org_hf_seq_id"], 128) {
			return invalid("original date and reference required")
		}
	}
	for _, k := range []string{"org_req_seq_id", "org_hf_seq_id"} {
		if b[k] != "" && !validID(b[k], 128) {
			return invalid("invalid original reference")
		}
	}
	switch path {
	case huifu.JSPayPath:
		if b["goods_desc"] == "" || b["trade_type"] == "" {
			return invalid("missing goods_desc or trade_type")
		}
	case huifu.QuickpayFrontpayPath:
		if b["notify_url"] == "" || b["extend_pay_data"] == "" || b["terminal_device_data"] == "" || b["risk_check_data"] == "" {
			return invalid("missing quickpay data")
		}
	case huifu.QuickpayPayPath:
		if b["sms_code"] == "" {
			return invalid("missing SMS code")
		}
	case huifu.QuickbuckleQueryPath:
		if b["out_cust_id"] == "" {
			return invalid("missing out_cust_id")
		}
	case huifu.OnlinePaymentQueryPath:
		if b["pay_type"] == "" {
			return invalid("missing pay_type")
		}
	}
	c.Amount = c.args["amount"]
	if c.kind == submit {
		amount := b["trans_amt"]
		if c.scope == "refund" {
			amount = b["ord_amt"]
		}
		if c.Amount != "" && c.Amount != amount {
			return invalid("Huifu amount mismatch")
		}
		c.Amount = amount
	}
	if path != huifu.ScanpayClosePath && path != huifu.QuickbuckleQueryPath && path != huifu.QuickpayPayPath {
		if !validYuan(c.Amount) || len(c.Amount) > 14 {
			return invalid("expected amount in yuan required")
		}
		c.Unit = "yuan"
	} else if c.Amount != "" {
		return invalid("amount not supported for this operation")
	}
	return nil
}

func (c *call) huifuEvidence(path string, field func(string) string) (evidence, error) {
	code := field("resp_code")
	if code != "00000000" && code != "00000" && code != "00000100" || field("huifu_id") != c.merchant {
		return evidence{}, invalid("unconfirmed response")
	}
	seq, tx, amount := field("req_seq_id"), field("hf_seq_id"), field("trans_amt")
	if c.kind == query && path != huifu.QuickbuckleQueryPath {
		seq, tx = field("org_req_seq_id"), field("org_hf_seq_id")
		if seq == "" {
			seq = field("req_seq_id")
		}
		if tx == "" {
			tx = field("hf_seq_id")
		}
	}
	if path == huifu.ScanpayRefundQueryPath || path == huifu.ScanpayRefundPath {
		amount = field("ord_amt")
	}
	if seq != c.Reference || !matches(c.args["transaction"], tx) || c.Amount != "" && (amount != "" || c.kind != submit) && !sameYuan(amount, c.Amount) {
		return evidence{}, invalid("mismatched transaction")
	}
	var ev = evidence{Transaction: tx, Status: field("trans_stat"), ReturnCode: code}
	if c.kind == submit {
		switch ev.Status {
		case "F":
			ev.Outcome = "failed"
		case "", "S", "P", "I":
			ev.Outcome = "accepted"
		}
		for _, name := range strings.Fields("pay_info qr_code qr_code_url cashier_url redirect_url") {
			if value := field(name); value != "" {
				if ev.launch == nil {
					ev.launch = make(map[string]string)
				}
				ev.launch[name] = value
			}
		}
		return ev, nil
	}
	if path == huifu.QuickbuckleQueryPath {
		ev.Outcome = "observed"
		return ev, nil
	}
	switch ev.Status {
	case "S":
		if code != "00000100" && tx != "" {
			ev.Outcome = "succeeded"
		}
	case "F":
		ev.Outcome = "failed"
	case "I", "P":
		ev.Outcome = "pending"
	}
	return ev, nil
}
