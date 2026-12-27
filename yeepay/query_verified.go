package yeepay

import (
	"context"
	"encoding/json"
)

const (
	orderQueryPath     = "/rest/v1.0/trade/order/query"
	refundQueryPath    = "/rest/v1.0/trade/refund/query"
	refundPath         = "/rest/v1.0/trade/refund"
	cashierPath        = "/rest/v1.0/cashier/unified/order"
	aggregateClosePath = "/rest/v1.0/aggpay/close-order"
	tradeClosePath     = "/rest/v1.0/trade/order/close"
	supplierPayoutPath = "/rest/v1.0/account/supplier/pay/order"
)

func (c *Client) QueryOrderVerified(id string) (json.RawMessage, error) {
	return c.QueryOrderVerifiedContext(context.Background(), id)
}

func (c *Client) QueryOrderVerifiedContext(ctx context.Context, id string) (json.RawMessage, error) {
	if c == nil || !tokenID.MatchString(id) {
		return nil, ErrIdentity
	}
	return c.GetQueryContext(ctx, orderQueryPath, map[string]string{"merchantNo": c.MerchantNo, "orderId": id})
}

func (c *Client) QueryPayoutVerifiedContext(ctx context.Context, id string) (json.RawMessage, error) {
	if c == nil || !tokenID.MatchString(id) || len(id) > 32 {
		return nil, ErrIdentity
	}
	return c.GetQueryContext(ctx, accountPayoutQueryPath, map[string]string{"merchantNo": c.MerchantNo, "requestNo": id})
}
