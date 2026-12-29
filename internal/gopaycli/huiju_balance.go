package gopaycli

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-pay/gopay/huiju"
)

// 余额输出只含所查账户的金额，不输出户名、签名或平台描述。
type balanceEvidence struct {
	Currency  string `json:"currency"`
	Available string `json:"availableAmount"`
	Frozen    string `json:"frozenAmount"`
	Current   string `json:"currentAmount,omitempty"`
	Used      string `json:"usedAmount,omitempty"`
}

func prepareHuijuBalance(c *call) error {
	a := c.args
	c.host, c.merchant = "www.joinpay.com", a["merchant-no"]
	if !validID(c.merchant, 15) || a["sign-type"] != "" && a["sign-type"] != "MD5" {
		return invalid("expected a JoinPay merchant and the MD5 profile")
	}
	switch c.name {
	case "huiju account-balance-query":
		c.Product = "settlement"
	case "huiju advance-balance-query":
		c.Product = "advance"
	default:
		return invalid("unsupported JoinPay balance query")
	}
	c.execute = func(ctx context.Context, h *http.Client) (evidence, error) {
		key, err := readKey(a["api-key-file"], "GOPAY_HUIJU_API_KEY")
		if err != nil {
			return evidence{}, err
		}
		client, err := huiju.NewClient(c.merchant, key, true)
		if err != nil {
			return evidence{}, err
		}
		client.SetHTTPClient(h)
		balance := &balanceEvidence{Currency: "CNY"}
		var code int
		if c.Product == "settlement" {
			v, err := client.QueryAccountBalance(ctx)
			if err != nil {
				return evidence{}, err
			}
			code = v.StatusCode
			balance.Available, balance.Frozen = v.UseAbleSettAmount, v.AvailableSettAmountFrozen
		} else {
			v, err := client.QueryAdvanceBalance(ctx)
			if err != nil {
				return evidence{}, err
			}
			code = v.StatusCode
			balance.Available, balance.Frozen = v.UseAbleAdvanceAmount, v.AdvanceFrozenAmount
			balance.Current, balance.Used = v.CurrentAdvanceAmount, v.UsedAdvanceAmount
		}
		return evidence{Outcome: "observed", ReturnCode: strconv.Itoa(code), Balance: balance}, nil
	}
	return nil
}
