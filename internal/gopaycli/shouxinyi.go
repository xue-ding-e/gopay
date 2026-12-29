package gopaycli

import (
	"context"
	"net/http"

	"github.com/go-pay/gopay/internal/paywire"
	"github.com/go-pay/gopay/shouxinyi"
)

func shouxinyiCommands() []command {
	const auth = "merchant-id partner-id request-id amount-fen" + keyFlags
	return []command{
		{"shouxinyi transfer-submit", submit, "单笔代付，金额为整数分", auth + " request-file notify-url", prepareShouxinyi},
		{"shouxinyi transfer-query", query, "按原请求号和金额核对单笔代付", auth + " transaction", prepareShouxinyi},
		{"shouxinyi transfer-notify", verify, "解密并核对单笔代付通知", auth + " transaction request-file encrypt-key-file", prepareShouxinyi},
		{"shouxinyi payment-notify", verify, "解密并核对统一收单通知", auth + " transaction request-file encrypt-key-file", prepareShouxinyi},
	}
}

func prepareShouxinyi(c *call) error {
	a := c.args
	c.host = "apis.5upay.com"
	c.scope, c.merchant, c.Reference, c.Amount, c.Unit = "transfer", a["merchant-id"], a["request-id"], a["amount-fen"], "fen"
	if !validID(c.merchant, 9) || a["partner-id"] != "" && !validID(a["partner-id"], 9) || !validID(c.Reference, 50) {
		return invalid("invalid merchant, partner or request ID")
	}
	if !fenPattern.MatchString(c.Amount) {
		return invalid("use --amount-fen with a positive integer in fen")
	}
	if v := a["transaction"]; v != "" && !validID(v, 128) {
		return invalid("invalid transaction")
	}
	var req shouxinyi.TransferOrder
	if c.kind == submit {
		fields, err := c.textFields("name bankCardNum bankName branchBankName remark")
		if err != nil {
			return err
		}
		req = shouxinyi.TransferOrder{RequestId: c.Reference, Amount: c.Amount, Currency: "CNY", NotifyUrl: a["notify-url"], Remark: fields["remark"], Payee: shouxinyi.TransferPayee{Name: fields["name"], BankCardNum: fields["bankCardNum"], BankName: fields["bankName"], BranchBankName: fields["branchBankName"]}}
		if err := shouxinyi.ValidateTransfer(req); err != nil {
			return err
		}
	}
	if c.kind == verify && len(c.body) == 0 {
		return invalid("provide the original callback via --request-file")
	}
	c.execute = func(ctx context.Context, h *http.Client) (evidence, error) {
		private, public, err := c.keys("SHOUXINYI")
		if err != nil {
			return evidence{}, err
		}
		priv, err := paywire.RSAPrivateKey([]byte(private))
		if err != nil {
			return evidence{}, err
		}
		pub, err := paywire.RSAPublicKey([]byte(public))
		if err != nil {
			return evidence{}, err
		}
		client, err := shouxinyi.NewClient(c.merchant, a["partner-id"], priv, pub, "")
		if err != nil {
			return evidence{}, err
		}
		client.SetHTTPClient(h)
		var ev evidence
		switch c.name {
		case "shouxinyi transfer-submit":
			v, err := client.SingleTransferContext(ctx, &req)
			if err != nil {
				return ev, err
			}
			ev.Status, ev.ReturnCode = v.Status, v.Code
		case "shouxinyi transfer-query":
			v, err := client.QueryTransferDetail(ctx, c.Reference, c.Amount)
			if err != nil {
				return ev, err
			}
			ev.Status, ev.ReturnCode, ev.Transaction = v.Status, v.Code, v.SerialNumber
		case "shouxinyi transfer-notify", "shouxinyi payment-notify":
			key, err := readKey(a["encrypt-key-file"], "GOPAY_SHOUXINYI_ENCRYPT_KEY")
			if err != nil {
				return ev, err
			}
			if c.name == "shouxinyi transfer-notify" {
				v, err := client.VerifyTransferCallback(c.body, key)
				if err != nil || v.RequestId != c.Reference || v.Amount != c.Amount {
					return ev, shouxinyi.ErrIdentity
				}
				ev.Status, ev.Transaction = v.Status, v.SerialNumber
			} else {
				v, err := client.VerifyCallback(c.body, key)
				if err != nil || v.RequestId != c.Reference || v.OrderAmount != c.Amount {
					return ev, shouxinyi.ErrIdentity
				}
				ev.Status, ev.Transaction = v.Status, v.SerialNumber
			}
		}
		if !matches(a["transaction"], ev.Transaction) {
			return evidence{}, shouxinyi.ErrIdentity
		}
		switch ev.Status {
		case "SUCCESS":
			if c.kind == submit {
				ev.Outcome = "accepted"
			} else {
				ev.Outcome = "succeeded"
			}
		case "CANCEL":
			ev.Outcome = "cancelled"
		case "FAILED":
			ev.Outcome = "failed"
		case "INIT", "REMITING":
			ev.Outcome = "pending"
		}
		return ev, nil
	}
	return nil
}
