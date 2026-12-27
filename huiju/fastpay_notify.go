package huiju

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/go-pay/gopay/internal/paywire"
)

type FastpayPayment struct {
	OrderNo       string     `json:"mch_order_no"`
	PlatformNo    string     `json:"jp_order_no"`
	BankNo        string     `json:"bank_trx_no"`
	TradeMerchant string     `json:"mch_no_trade"`
	Status        string     `json:"order_status"`
	Amount        FlexString `json:"order_amount"`
	PaidAt        string     `json:"pay_success_time"`
	ErrorCode     string     `json:"err_code"`
}

type FastpayRefund struct {
	RefundNo     string     `json:"refund_order_no"`
	Serial       string     `json:"refund_trx_no"`
	Amount       FlexString `json:"refund_amount"`
	Status       FlexString `json:"refund_status"`
	CompleteTime string     `json:"refund_complete_time"`
	FundsAccount string     `json:"funds_account"`
}

type FastpayAgreement struct {
	OrderNo    string `json:"mch_order_no"`
	PlatformNo string `json:"jp_order_no"`
	Operation  string `json:"op_type"`
	Status     string `json:"status"`
	SignNo     string `json:"sign_no"`
}

func (c *FastpayClient) verifiedNotice(ctx context.Context, raw []byte, field string, dst any) error {
	r, err := c.verified(ctx, raw)
	if err != nil {
		return err
	}
	if r.RespCode != "" || r.Method != "" || r.BizCode != "JS000000" || r.Data[field] == nil {
		return ErrIdentity
	}
	for _, k := range []string{"order_status", "refund_status", "status"} {
		if k != field && r.Data[k] != nil {
			return ErrIdentity
		}
	}
	if json.Unmarshal([]byte(r.DataRaw), dst) != nil {
		return paywire.ErrMessage
	}
	return nil
}

// VerifyPaymentNotify authenticates a direct or agreement payment notification.
// The reporting merchant must match the original instruction, including blank.
func (c *FastpayClient) VerifyPaymentNotify(ctx context.Context, raw []byte, tradeMerchant string) (*FastpayPayment, error) {
	var p FastpayPayment
	if err := c.verifiedNotice(ctx, raw, "order_status", &p); err != nil {
		return nil, err
	}
	if p.TradeMerchant != tradeMerchant || !aggregateOrder.MatchString(p.OrderNo) || aggregateCents(string(p.Amount)) == "" || p.Status == "" {
		return nil, ErrIdentity
	}
	if p.Status == "P1000" && (p.PlatformNo == "" || p.PaidAt == "" || p.ErrorCode != "" && p.ErrorCode != "0") {
		return nil, errors.New("joinpay: incomplete payment success")
	}
	return &p, nil
}

func (c *FastpayClient) VerifyRefundNotify(ctx context.Context, raw []byte) (*FastpayRefund, error) {
	var r FastpayRefund
	if err := c.verifiedNotice(ctx, raw, "refund_status", &r); err != nil {
		return nil, err
	}
	if !aggregateOrder.MatchString(r.RefundNo) || len(r.RefundNo) > 30 || r.Serial == "" || aggregateCents(string(r.Amount)) == "" || r.Status != "100" && r.Status != "101" {
		return nil, ErrIdentity
	}
	return &r, nil
}

func (c *FastpayClient) VerifyAgreementNotify(ctx context.Context, raw []byte) (*FastpayAgreement, error) {
	var r FastpayAgreement
	if err := c.verifiedNotice(ctx, raw, "status", &r); err != nil {
		return nil, err
	}
	if !aggregateOrder.MatchString(r.OrderNo) || r.PlatformNo == "" || r.Status != "02" && r.Status != "03" || r.Operation != "" && r.Operation != "01" && r.Operation != "02" {
		return nil, ErrIdentity
	}
	return &r, nil
}
