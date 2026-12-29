package gopaycli

import (
	"context"
	"net/http"

	"github.com/go-pay/gopay/huiju"
)

func huijuCommands() []command {
	const auth = "merchant-no api-key-file sign-type" + keyFlags
	const order = auth + " order-no amount"
	const remit = "merchant-no order-no amount request-file sign-type" + keyFlags
	return []command{
		{"huiju aggregate-prepay", submit, "聚合预支付，按产品保存调起参数", order + " product product-name product-desc trade-merchant-no notify-url request-file launch-file", prepareAggregate},
		{"huiju aggregate-query", query, "查原支付订单并核对金额及可选产品", order + " product transaction", prepareAggregate},
		{"huiju remit-submit", submit, "单笔委托付款，固定要求商户复核", remit, prepareRemit},
		{"huiju remit-query", query, "按原代付单及冻结的收款资料查证", remit + " transaction", prepareRemit},
	}
}

func prepareAggregate(c *call) error {
	a := c.args
	c.merchant = a["merchant-no"]
	c.host = "trade.joinpay.com"
	if !validID(c.merchant, 15) {
		return invalid("invalid --merchant-no")
	}
	alg := a["sign-type"]
	if alg == "" {
		alg = "MD5"
	}
	if alg != "MD5" && alg != "RSA" || alg == "RSA" && a["api-key-file"] != "" || alg == "MD5" && (a["merchant-private-key-file"] != "" || a["platform-public-key-file"] != "") {
		return invalid("choose one JoinPay signing profile: MD5 or RSA")
	}
	c.scope, c.Reference, c.Product = "payment", a["order-no"], a["product"]
	c.Amount, c.Unit = a["amount"], "yuan"
	if !validYuan(c.Amount) {
		return invalid("amount must be positive yuan with two decimal places")
	}
	if !validOrder(c.Reference, 50) {
		return invalid("invalid --order-no")
	}
	if c.Product != "" && !validOrder(c.Product, 50) || a["transaction"] != "" && !validID(a["transaction"], 64) {
		return invalid("invalid product or transaction")
	}
	var order huiju.BodyMap
	switch c.name {
	case "huiju aggregate-prepay":
		if c.Product == "" {
			c.Product = huiju.TradeType_Wx_Native
		}
		if !validID(a["trade-merchant-no"], 50) {
			return invalid("missing or invalid --trade-merchant-no")
		}
		order = huiju.BodyMap{
			"p2_OrderNo": c.Reference, "p3_Amount": c.Amount, "p4_Cur": "1", "p5_ProductName": a["product-name"],
			"p6_ProductDesc": a["product-desc"], "p9_NotifyUrl": a["notify-url"], "q1_FrpCode": c.Product, "qa_TradeMerchantNo": a["trade-merchant-no"],
		}
		if len(c.body) > 0 {
			extra, err := c.textFields("p7_Mp p8_ReturnUrl q2_MerchantBankCode q4_IsShowPic q5_OpenId q6_AuthCode q7_AppId q8_TerminalNo q9_TransactionModel qb_buyerId qh_HbFqNum qi_FqSellerPercen qj_DJPlan qk_DisablePayModel ql_TerminalIp qm_ContractId qn_SpecialInfo")
			if err != nil {
				return err
			}
			if v := extra["p8_ReturnUrl"]; v != "" && !httpsURL(v) {
				return invalid("invalid return URL")
			}
			for key, v := range extra {
				order[key] = v
			}
		}
		if err := huiju.ValidateAggregatePrepay(c.merchant, order); err != nil {
			return err
		}
	}
	c.execute = func(ctx context.Context, h *http.Client) (evidence, error) {
		client, err := c.aggregateClient(alg, h)
		if err != nil {
			return evidence{}, err
		}
		switch c.name {
		case "huiju aggregate-prepay":
			v, err := client.AggregatePrepay(ctx, order)
			if err != nil {
				return evidence{}, err
			}
			ev := evidence{Outcome: "accepted", ReturnCode: v["ra_Code"], Transaction: v["r7_TrxNo"]}
			if v["rc_Result"] != "" || v["rd_Pic"] != "" {
				ev.launch = map[string]string{"rc_Result": v["rc_Result"], "rd_Pic": v["rd_Pic"]}
			}
			return ev, nil
		case "huiju aggregate-query":
			var v huiju.OrderQueryEvidence
			var status, tx, product string
			v, err = client.AggregateQuery(ctx, c.Reference)
			status, tx, product = v["ra_Status"], v["r5_TrxNo"], v["r8_FrpCode"]
			if err == nil && v["rb_Code"] != "100" {
				return evidence{}, huiju.ErrIdentity
			}
			if err != nil {
				return evidence{}, err
			}
			if v["r2_OrderNo"] != c.Reference || !sameYuan(v["r3_Amount"], c.Amount) || !matches(c.Product, product) || !matches(a["transaction"], tx) {
				return evidence{}, huiju.ErrIdentity
			}
			return aggregateStatus(status, tx, v["rb_Code"]), nil
		}
		return evidence{}, huiju.ErrInput
	}
	return nil
}

func (c *call) aggregateClient(algorithm string, h *http.Client) (*huiju.JoinClient, error) {
	var security huiju.AggregateSecurity
	var err error
	if algorithm == "MD5" {
		key, e := readKey(c.args["api-key-file"], "GOPAY_HUIJU_API_KEY")
		if e != nil {
			return nil, e
		}
		security, err = huiju.NewAggregateMD5(key)
	} else {
		private, public, e := c.keys("HUIJU")
		if e != nil {
			return nil, e
		}
		security, err = huiju.NewAggregateRSA(private, public)
	}
	if err != nil {
		return nil, err
	}
	return huiju.NewAggregateClient(c.merchant, security, h)
}

func aggregateStatus(status, tx, code string) evidence {
	var ev = evidence{Status: status, Transaction: tx, ReturnCode: code}
	switch status {
	case "100":
		ev.Outcome = "succeeded"
	case "101":
		ev.Outcome = "failed"
	case "102":
		ev.Outcome = "pending"
	case "105":
		ev.Outcome = "closed"
	}
	return ev
}

func (c *call) fastpayClient(h *http.Client) (*huiju.FastpayClient, error) {
	priv, pub, err := c.keys("HUIJU")
	if err != nil {
		return nil, err
	}
	alg := c.args["sign-type"]
	if alg == "" {
		alg = "2"
	}
	security, err := huiju.NewFastpayRSA(c.merchant, priv, pub, alg)
	if err != nil {
		return nil, err
	}
	return huiju.NewFastpayWithSecurity(c.merchant, alg, "", security, h)
}

func prepareRemit(c *call) error {
	a := c.args
	c.host = "api.joinpay.com"
	c.merchant, c.scope, c.Reference, c.Amount, c.Unit = a["merchant-no"], "remit", a["order-no"], a["amount"], "yuan"
	if !validID(c.merchant, 15) || !validOrder(c.Reference, 30) || !validYuan(c.Amount) || !validFastpaySign(a["sign-type"]) {
		return invalid("invalid merchant, order, amount or sign-type")
	}
	fields, err := c.textFields("receiver_account_no receiver_name receiver_account_type receiver_bank_channel_no trade_merchant_no paid_desc paid_use callback_url")
	if err != nil {
		return err
	}
	var req = huiju.RemitRequest{OrderNo: c.Reference, Amount: c.Amount, AccountNo: fields["receiver_account_no"], Name: fields["receiver_name"], AccountType: fields["receiver_account_type"], Branch: fields["receiver_bank_channel_no"], TradeMerchant: fields["trade_merchant_no"], Description: fields["paid_desc"], Use: fields["paid_use"], CallbackURL: fields["callback_url"]}
	if err := huiju.ValidateRemit(req); err != nil {
		return err
	}
	c.Product = huiju.ProductCodeDailyOrder
	c.execute = func(ctx context.Context, h *http.Client) (evidence, error) {
		client, err := c.fastpayClient(h)
		if err != nil {
			return evidence{}, err
		}
		var v *huiju.RemitResult
		switch c.kind {
		case submit:
			v, err = client.SubmitRemit(ctx, req)
		case query:
			v, err = client.QueryRemit(ctx, req)
		}
		if err != nil {
			return evidence{}, err
		}
		if !matches(a["transaction"], v.PlatformNo) {
			return evidence{}, huiju.ErrIdentity
		}
		ev := evidence{Status: v.Status.String(), ReturnCode: v.ErrorCode, Transaction: v.PlatformNo}
		if c.kind == submit {
			ev.Outcome = "accepted"
			return ev, nil
		}
		switch ev.Status {
		case "205":
			ev.Outcome = "succeeded"
		case "204":
			ev.Outcome = "failed"
		case "208":
			ev.Outcome = "cancelled"
		case "201", "202", "203", "210", "211", "212", "213":
			ev.Outcome = "pending"
		}
		return ev, nil
	}
	return nil
}

func validFastpaySign(alg string) bool { return alg == "" || alg == "2" || alg == "3" }
