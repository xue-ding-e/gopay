package yeepay

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net"
	"net/url"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/go-pay/gopay"
)

const (
	aggregatePath = "/rest/v1.0/aggpay/pre-pay"
	orderPath     = "/rest/v1.0/trade/order"
	yjzfRoot      = "/rest/v1.0/frontcashier/yjzf/"
)

var orderIDPattern = regexp.MustCompile(`^[a-zA-Z0-9_]{1,64}$`)
var ErrInput = errors.New("yeepay: invalid product parameters")

// Order is shared by cashier, aggregate and direct orders. Additional product
// parameters cannot replace identity, callback or original amount.
type Order struct {
	OrderID, Amount, GoodsName, NotifyURL string
	Extra                                 map[string]string
}

func callbackURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == "" && len(raw) <= 256
}

func (c *Client) order(ctx context.Context, path string, r Order) (json.RawMessage, error) {
	if c == nil {
		return nil, ErrConfig
	}
	if !orderIDPattern.MatchString(r.OrderID) || !validAmount(r.Amount) || strings.TrimSpace(r.GoodsName) == "" || utf8.RuneCountInString(r.GoodsName) > 85 || path != orderPath && r.NotifyURL == "" || r.NotifyURL != "" && !callbackURL(r.NotifyURL) {
		return nil, ErrInput
	}
	data := map[string]string{"orderId": r.OrderID, "orderAmount": r.Amount, "goodsName": r.GoodsName, "notifyUrl": r.NotifyURL, "merchantNo": c.MerchantNo, "parentMerchantNo": c.ParentMerchantNo}
	for k, v := range r.Extra {
		switch strings.ToLower(k) {
		case "orderid", "orderamount", "goodsname", "notifyurl", "merchantno", "parentmerchantno":
			return nil, ErrInput
		}
		data[k] = v
	}
	if path == aggregatePath && (data["channel"] == "" || data["payWay"] == "" || data["scene"] == "" || net.ParseIP(data["userIp"]) == nil) {
		return nil, ErrInput
	}
	return c.PostFormContext(ctx, path, data)
}

// CashierOrder creates a hosted payment. A cashier URL alone does not prove payment.
func (c *Client) CashierOrder(ctx context.Context, r Order) (json.RawMessage, error) {
	return c.order(ctx, cashierPath, r)
}

// AggregatePrepay requires the registered channel, payWay, scene and userIp.
func (c *Client) AggregatePrepay(ctx context.Context, r Order) (json.RawMessage, error) {
	return c.order(ctx, aggregatePath, r)
}

// TradeOrder creates a direct order for subsequent YJZF operations.
func (c *Client) TradeOrder(ctx context.Context, r Order) (json.RawMessage, error) {
	return c.order(ctx, orderPath, r)
}

// CloseTrade submits an unpaid trade order close. Use a signed query's
// uniqueOrderNo instead of shortening long merchant IDs.
func (c *Client) CloseTrade(ctx context.Context, orderID, uniqueOrderNo string) (json.RawMessage, error) {
	if c == nil {
		return nil, ErrConfig
	}
	if orderID == "" && uniqueOrderNo == "" || orderID != "" && (!orderIDPattern.MatchString(orderID) || len(orderID) > 32) || uniqueOrderNo != "" && !tokenID.MatchString(uniqueOrderNo) {
		return nil, ErrInput
	}
	return c.PostFormContext(ctx, tradeClosePath, map[string]string{"merchantNo": c.MerchantNo, "orderId": orderID, "uniqueOrderNo": uniqueOrderNo})
}

// CloseAggregate uses only the aggregate endpoint. Query the original order afterwards.
func (c *Client) CloseAggregate(ctx context.Context, orderID string) (json.RawMessage, error) {
	if c == nil {
		return nil, ErrConfig
	}
	if !orderIDPattern.MatchString(orderID) {
		return nil, ErrInput
	}
	return c.PostFormContext(ctx, aggregateClosePath, map[string]string{"merchantNo": c.MerchantNo, "orderId": orderID})
}

type RefundRequest struct {
	OrderID, UniqueOrderNo, RefundRequestID, Amount, Reason, NotifyURL string
}

// Refund sends one request. Never issue a new refund ID on an unknown outcome.
func (c *Client) Refund(ctx context.Context, r RefundRequest) (json.RawMessage, error) {
	if c == nil {
		return nil, ErrConfig
	}
	if r.OrderID == "" && r.UniqueOrderNo == "" || r.OrderID != "" && !orderIDPattern.MatchString(r.OrderID) || r.UniqueOrderNo != "" && !tokenID.MatchString(r.UniqueOrderNo) || !orderIDPattern.MatchString(r.RefundRequestID) || !validAmount(r.Amount) || len(r.Amount) > 12 || r.NotifyURL != "" && !callbackURL(r.NotifyURL) {
		return nil, ErrInput
	}
	return c.PostFormContext(ctx, refundPath, map[string]string{"merchantNo": c.MerchantNo, "orderId": r.OrderID, "uniqueOrderNo": r.UniqueOrderNo, "refundRequestId": r.RefundRequestID, "refundAmount": r.Amount, "description": r.Reason, "notifyUrl": r.NotifyURL})
}

func (c *Client) QueryRefund(ctx context.Context, orderID, refundID string) (json.RawMessage, error) {
	if c == nil {
		return nil, ErrConfig
	}
	if !orderIDPattern.MatchString(orderID) || !orderIDPattern.MatchString(refundID) {
		return nil, ErrInput
	}
	return c.GetQueryContext(ctx, refundQueryPath, map[string]string{"merchantNo": c.MerchantNo, "orderId": orderID, "refundRequestId": refundID})
}

func (c *Client) yjzf(ctx context.Context, action string, p map[string]string, required ...string) (json.RawMessage, error) {
	if p["token"] == "" || p["version"] == "" {
		return nil, gopay.MissParamErr
	}
	for _, name := range required {
		if strings.TrimSpace(p[name]) == "" {
			return nil, gopay.MissParamErr
		}
	}
	if action == "firstpayrequest" || action == "bindpayrequest" {
		if net.ParseIP(p["userIp"]) == nil {
			return nil, ErrInput
		}
	}
	return c.PostFormContext(ctx, yjzfRoot+action, maps.Clone(p))
}

// FirstPay and BindPay are alternative instructions for the same trade token.
func (c *Client) FirstPay(ctx context.Context, p map[string]string) (json.RawMessage, error) {
	return c.yjzf(ctx, "firstpayrequest", p, "cardNo", "owner", "idNo", "phoneNo", "userNo", "userType")
}
func (c *Client) BindPay(ctx context.Context, p map[string]string) (json.RawMessage, error) {
	return c.yjzf(ctx, "bindpayrequest", p, "bindId", "userNo", "userType")
}
func (c *Client) SendSMS(ctx context.Context, p map[string]string) (json.RawMessage, error) {
	return c.yjzf(ctx, "sendsms", p, "recordId")
}
func (c *Client) ConfirmPayment(ctx context.Context, p map[string]string) (json.RawMessage, error) {
	return c.yjzf(ctx, "paymentconfirm", p, "recordId")
}
