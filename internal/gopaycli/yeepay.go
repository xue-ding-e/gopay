package gopaycli

import (
	"context"
	"encoding/json"
	"net/http"
	"os"

	"github.com/go-pay/gopay/yeepay"
)

func yeepayCommands() []command {
	const auth = "merchant-no parent-merchant-no app-key" + keyFlags
	const payout = auth + " request-no amount"
	return []command{
		{"yeepay payout-validate", validate, "离线校验企业付款", "merchant-no parent-merchant-no request-no amount request-file", prepareYeePay},
		{"yeepay payout-submit", submit, "发起一笔企业付款", payout + " request-file", prepareYeePay},
		{"yeepay payout-query", query, "按原请求号与付款金额查询，保留冲退状态", payout + " transaction", prepareYeePay},
	}
}

func prepareYeePay(c *call) error {
	a := c.args
	c.host = "openapi.yeepay.com"
	c.merchant = a["merchant-no"]
	if !validID(c.merchant, 32) || a["parent-merchant-no"] != "" && !validID(a["parent-merchant-no"], 32) {
		return invalid("invalid merchant or parent merchant")
	}
	c.Amount, c.Unit = a["amount"], "yuan"
	if !validYuan(c.Amount) {
		return invalid("amount must be positive yuan with two decimal places")
	}
	if a["transaction"] != "" && !validID(a["transaction"], 64) {
		return invalid("invalid transaction")
	}
	if c.kind != validate {
		if a["app-key"] == "" {
			a["app-key"] = os.Getenv("GOPAY_YEEPAY_APP_KEY")
		}
		if a["app-key"] != "" && !validID(a["app-key"], 128) {
			return invalid("invalid YOP app key")
		}
	}
	c.scope, c.Reference = "payout", a["request-no"]
	if !validID(c.Reference, 32) {
		return invalid("invalid --request-no")
	}
	var params map[string]string
	var err error
	switch c.name {
	case "yeepay payout-submit", "yeepay payout-validate":
		params, err = c.textFields("receiveType receiverAccountNo receiverAccountName bankAccountType receiverBankCode branchBankCode feeChargeSide comments terminalType notifyUrl remark receiptComments")
		if err != nil {
			return err
		}
		params["requestNo"], params["orderAmount"] = c.Reference, c.Amount
		if err = yeepay.ValidatePayoutParams(c.merchant, a["parent-merchant-no"], params); err != nil {
			return err
		}
		c.Product = params["receiveType"]
	}
	c.execute = func(ctx context.Context, h *http.Client) (evidence, error) {
		priv, pub, err := c.keys("YEEPAY")
		if err != nil {
			return evidence{}, err
		}
		client, err := yeepay.NewClient(a["app-key"], c.merchant, a["parent-merchant-no"], priv, pub, "")
		if err != nil {
			return evidence{}, err
		}
		client.SetHttpClient(h)
		switch c.name {
		case "yeepay payout-submit":
			raw, err := client.CreatePayoutContext(ctx, params)
			if err != nil {
				return evidence{}, err
			}
			var v yeepay.PayoutResult
			if json.Unmarshal(raw, &v) != nil || v.IsReversed {
				return evidence{}, yeepay.ErrIdentity
			}
			return yeeReceipt(v.ReturnCode, v.Status, v.OrderNo), nil
		case "yeepay payout-query":
			v, err := client.QueryPayoutDetail(ctx, c.Reference, c.Amount)
			if err != nil {
				return evidence{}, err
			}
			if v.RequestNo != c.Reference || !sameYuan(v.OrderAmount.String(), c.Amount) || !matches(a["transaction"], v.OrderNo) {
				return evidence{}, yeepay.ErrIdentity
			}
			ev := yeeStatus(v.Status, v.OrderNo)
			ev.ReturnCode = v.ReturnCode
			if v.IsReversed {
				ev.IsReversed = true
				ev.Outcome = "reversed"
			}
			return ev, nil
		}
		return evidence{}, yeepay.ErrInput
	}
	return nil
}

func yeeReceipt(code, status, tx string) evidence {
	v := yeeStatus(status, tx)
	v.ReturnCode = code
	if status == "" || v.Outcome == "succeeded" || v.Outcome == "pending" {
		v.Outcome = "accepted"
	}
	return v
}
func yeeStatus(status, tx string) evidence {
	var v = evidence{Status: status, Transaction: tx}
	switch status {
	case "SUCCESS":
		v.Outcome = "succeeded"
	case "FAIL", "FAILED", "TIME_OUT":
		v.Outcome = "failed"
	case "CANCELED", "CANCEL", "CLOSE":
		v.Outcome = "cancelled"
	case "PROCESSING", "REQUEST_ACCEPT", "REQUEST_RECEIVE", "REMITING":
		v.Outcome = "pending"
	}
	return v
}
