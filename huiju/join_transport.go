package huiju

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/go-pay/gopay/internal/paywire"
)

func (c *JoinClient) send(reqURL, contentType string, body []byte) ([]byte, error) {
	if c == nil {
		return nil, ErrInput
	}
	ctx := c.context()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", contentType)
	if c == nil || c.apiKey == "" || c.MerchantNo == "" || !c.isProd && c.BaseURL == "" {
		return nil, ErrInput
	}
	if c.BaseURL != "" && !paywire.BaseURL(c.BaseURL) {
		return nil, paywire.ErrEndpoint
	}
	status, _, raw, err := paywire.Do(c.httpClient, request, maxGatewayBody)
	if err != nil {
		return nil, err
	}
	if status != 200 {
		return nil, &GatewayHTTPError{StatusCode: status}
	}
	return raw, nil
}

// LegacyClose submits the V1.2 .action protocol. The signed response echoes
// the merchant only, so callers must query the original order separately.
func (c *JoinClient) LegacyClose(ctx context.Context, order, product, trx string) (OrderQueryEvidence, error) {
	if ctx == nil || c == nil || c.apiKey == "" || !aggregateOrder.MatchString(order) || !aggregateOrder.MatchString(product) || len(trx) > 50 || !(strings.HasPrefix(product, "WEIXIN_") || strings.HasPrefix(product, "ALIPAY_")) {
		return nil, ErrInput
	}
	v := url.Values{"p1_MerchantNo": {c.MerchantNo}, "p2_OrderNo": {order}, "p3_FrpCode": {product}}
	if trx != "" {
		v.Set("p4_TrxNo", trx)
	}
	v.Set("hmac", md5Upper(c.MerchantNo+order+product+trx+c.apiKey))
	raw, err := c.WithContext(ctx).send(c.url(wx_base_url+"trade/closeOrder.action"), "application/x-www-form-urlencoded", []byte(v.Encode()))
	if err != nil {
		return nil, err
	}
	r, err := c.verifyAggregate(ctx, "legacyClose", raw, []string{"r1_MerchantNo", "ra_Status", "rb_Code", "rc_CodeMsg"})
	if err != nil {
		return nil, err
	}
	if r["rb_Code"] == "" || r["ra_Status"] != "100" {
		return nil, errors.New("joinpay: legacy close not confirmed")
	}
	return r, nil
}
