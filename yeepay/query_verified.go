package yeepay

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/yop-platform/yop-go-sdk/yop/auth"
	"github.com/yop-platform/yop-go-sdk/yop/client"
	yopConst "github.com/yop-platform/yop-go-sdk/yop/constants"
)

// QueryOrderVerified requires the order-query response signature, without changing any SDK globals.
// The general SDK accepts an absent X-Yop-Sign; financial query evidence must not use that bypass.
func (c *Client) QueryOrderVerified(orderID string) (json.RawMessage, error) {
	return c.QueryOrderVerifiedContext(context.Background(), orderID)
}

// QueryOrderVerifiedContext requires a signed order-query response and caller cancellation.
func (c *Client) QueryOrderVerifiedContext(ctx context.Context, orderID string) (json.RawMessage, error) {
	return c.queryOrderVerifiedWithClientContext(ctx, c.yopClient(), orderID)
}

func (c *Client) queryOrderVerifiedWithClient(yopClient *client.YopClient, orderID string) (json.RawMessage, error) {
	return c.queryOrderVerifiedWithClientContext(context.Background(), yopClient, orderID)
}

func (c *Client) queryOrderVerifiedWithClientContext(ctx context.Context, yopClient *client.YopClient, orderID string) (json.RawMessage, error) {
	if ctx == nil {
		return nil, errors.New("易宝查单context为空")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c == nil || strings.TrimSpace(c.MerchantNo) == "" || strings.TrimSpace(orderID) == "" {
		return nil, errors.New("易宝验签查单缺少商户或原订单号")
	}
	return c.queryVerified(ctx, yopClient, "/rest/v1.0/trade/order/query", "orderId", orderID)
}

// QueryPayoutVerifiedContext requires a signed response for automatic settlement of an existing transfer.
func (c *Client) QueryPayoutVerifiedContext(ctx context.Context, requestNo string) (json.RawMessage, error) {
	return c.queryPayoutVerifiedWithClientContext(ctx, c.yopClient(), requestNo)
}

func (c *Client) queryPayoutVerifiedWithClientContext(ctx context.Context, yopClient *client.YopClient, requestNo string) (json.RawMessage, error) {
	requestNo = strings.TrimSpace(requestNo)
	if ctx == nil || c == nil || c.MerchantNo == "" || requestNo == "" || len(requestNo) > 32 {
		return nil, errors.New("易宝代付查单缺少商户或原请求号")
	}
	return c.queryVerified(ctx, yopClient, accountPayoutQueryPath, "requestNo", requestNo)
}

func (c *Client) queryVerified(ctx context.Context, yopClient *client.YopClient, path, key, value string) (json.RawMessage, error) {
	req := c.buildRequest(yopConst.GET_HTTP_METHOD, path)
	req.AddParam("merchantNo", c.MerchantNo)
	req.AddParam(key, value)
	scopedClient, err := cloneYopClient(ctx, yopClient)
	if err != nil {
		return nil, err
	}
	raw, err := scopedClient.Request(req)
	if err != nil {
		return nil, err
	}
	if raw == nil || raw.Metadata == nil || strings.TrimSpace(raw.Metadata.YopSign) == "" {
		return nil, errors.New("易宝查单响应缺少平台签名")
	}
	var verifier auth.RsaSigner
	if !verifier.VerifyResponse(string(raw.Content), raw.Metadata.YopSign, req.PlatformPubKey) {
		return nil, errors.New("易宝查单响应平台签名无效")
	}
	return parseResult(raw)
}
