package yeepay

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/internal/paywire"
)

const NotifySuccess = "SUCCESS"

var positiveYuan = regexp.MustCompile(`^[0-9]{1,16}(\.[0-9]{1,2})?$`)

func validAmount(v string) bool { return positiveYuan.MatchString(v) && strings.Trim(v, "0.") != "" }

// PaymentNotification keeps the buyer payment, order amount and actual
// settlement inputs separate. The wallet transaction is channelTrxId.
type PaymentNotification struct {
	MerchantNo, ParentMerchantNo, OrderID, UniqueOrderNo, Status    string
	Channel, PayWay, ChannelTrxID, BankOrderID, PaySuccessDate      string
	OrderAmount, PayAmount, RealPayAmount                           json.Number
	MerchantFee, CustomerFee, ChannelPromotionInfo, YPPromotionInfo json.RawMessage
}

type RefundNotification struct {
	MerchantNo, ParentMerchantNo, OrderID, UniqueOrderNo, RefundRequestID, UniqueRefundNo, Status string
	RefundAmount                                                                                  json.Number
}

func (c *Client) DecryptNotify(envelope string) ([]byte, error) {
	return c.open(context.Background(), envelope)
}

func (c *Client) open(ctx context.Context, envelope string) ([]byte, error) {
	if ctx == nil || c == nil || c.security == nil {
		return nil, ErrConfig
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(envelope) > paywire.Limit {
		return nil, paywire.ErrTooLarge
	}
	raw, err := c.security.OpenNotification(ctx, envelope)
	if err != nil {
		return nil, securityError(ctx, gopay.VerifySignatureErr)
	}
	var id resultFields
	if paywire.DecodeObject(raw, paywire.Limit, &id) != nil {
		return nil, paywire.ErrMessage
	}
	if id.MerchantNo == "" || id.MerchantNo != c.MerchantNo || id.ParentMerchantNo != "" && id.ParentMerchantNo != c.ParentMerchantNo {
		return nil, ErrIdentity
	}
	return raw, nil
}

func (c *Client) notification(ctx context.Context, form []byte, dst any) error {
	if c == nil {
		return ErrConfig
	}
	v, err := paywire.Form(form)
	if err != nil {
		return err
	}
	if v.Get("customerIdentification") != c.AppKey || v.Get("response") == "" {
		return ErrIdentity
	}
	raw, err := c.open(ctx, v.Get("response"))
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(raw, dst) != nil {
		return paywire.ErrMessage
	}
	if _, payout := dst.(*PayoutResult); payout {
		if fields["orderId"] != nil || fields["refundRequestId"] != nil || fields["requestNo"] == nil {
			return ErrIdentity
		}
	} else {
		_, refund := dst.(*RefundNotification)
		if fields["orderId"] == nil || fields["requestNo"] != nil || (fields["refundRequestId"] != nil) != refund {
			return ErrIdentity
		}
	}
	return nil
}

// VerifyPaymentNotify consumes the original application/x-www-form-urlencoded body.
func (c *Client) VerifyPaymentNotify(ctx context.Context, form []byte) (*PaymentNotification, error) {
	var p PaymentNotification
	if err := c.notification(ctx, form, &p); err != nil {
		return nil, err
	}
	if p.ParentMerchantNo != c.ParentMerchantNo || !tokenID.MatchString(p.OrderID) || p.Status == "" || !validAmount(p.OrderAmount.String()) {
		return nil, ErrIdentity
	}
	if p.Status == "SUCCESS" && (p.UniqueOrderNo == "" || !validAmount(p.PayAmount.String())) {
		return nil, paywire.ErrMessage
	}
	return &p, nil
}

func (c *Client) VerifyRefundNotify(ctx context.Context, form []byte) (*RefundNotification, error) {
	var p RefundNotification
	if err := c.notification(ctx, form, &p); err != nil {
		return nil, err
	}
	if p.ParentMerchantNo != c.ParentMerchantNo || !tokenID.MatchString(p.OrderID) || !tokenID.MatchString(p.RefundRequestID) || p.Status == "" || p.UniqueOrderNo == "" || p.UniqueRefundNo == "" || !validAmount(p.RefundAmount.String()) {
		return nil, ErrIdentity
	}
	return &p, nil
}

func (c *Client) VerifyPayoutNotify(ctx context.Context, form []byte) (*PayoutResult, error) {
	var p PayoutResult
	if err := c.notification(ctx, form, &p); err != nil {
		return nil, err
	}
	if !validPayoutID(p.RequestNo) || !p.validStatus(true) || !validAmount(p.OrderAmount.String()) || !validOptionalAmounts(p.Fee, p.ReceiveAmount, p.DebitAmount) {
		return nil, errors.New("yeepay: incomplete payout notification")
	}
	return &p, nil
}
