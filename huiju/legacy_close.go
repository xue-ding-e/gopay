package huiju

import (
	"context"
	"net/url"
	"strings"
	"unicode"

	"github.com/xue-ding-e/gopay/internal/paywire"
)

// LegacyCloseError contains only short numeric codes from an already
// authenticated and merchant-bound close response. The provider message and
// raw response are deliberately excluded from the error.
type LegacyCloseError struct {
	Status string
	Code   string
}

func (e *LegacyCloseError) Error() string { return "joinpay: legacy close not confirmed" }

// RequiresQuery is true for every legacy close error. The V1.2 close response
// cannot establish the original order's final state, including code 10083003.
func (*LegacyCloseError) RequiresQuery() bool { return true }

func legacyCloseCode(value string) string {
	if aggregateResponseCode.MatchString(value) {
		return value
	}
	return ""
}

// ValidateLegacyClose 按旧关单 V1.2 附表核验原交易产品。
// 不将新版本的 APP3 和 H5_PLUS 替换为其他渠道码。
func ValidateLegacyClose(order, product, trx string) error {
	if !aggregateOrder.MatchString(order) || len(trx) > 50 || strings.TrimSpace(trx) != trx || strings.IndexFunc(trx, unicode.IsControl) >= 0 {
		return ErrInput
	}
	switch product {
	case "WEIXIN_NATIVE", "WEIXIN_CARD", "WEIXIN_APP", "WEIXIN_APP2", "WEIXIN_H5", "WEIXIN_GZH", "WEIXIN_XCX",
		"ALIPAY_NATIVE", "ALIPAY_CARD", "ALIPAY_APP", "ALIPAY_H5", "ALIPAY_FWC", "ALIPAY_SYT":
		return nil
	}
	return ErrInput
}

// LegacyClose 仅用于旧 /trade/closeOrder.action。应答没有原订单号，须另查原单确认终态。
func (c *JoinClient) LegacyClose(ctx context.Context, order, product, trx string) (OrderQueryEvidence, error) {
	if ctx == nil || c == nil || c.aggregate == nil || c.MerchantNo == "" || len(c.MerchantNo) > 15 {
		return nil, ErrInput
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := ValidateLegacyClose(order, product, trx); err != nil {
		return nil, err
	}
	if !c.isProd && c.BaseURL == "" || c.BaseURL != "" && !paywire.BaseURL(c.BaseURL) {
		return nil, paywire.ErrEndpoint
	}
	form := url.Values{"p1_MerchantNo": {c.MerchantNo}, "p2_OrderNo": {order}, "p3_FrpCode": {product}}
	if trx != "" {
		form.Set("p4_TrxNo", trx)
	}
	r, err := c.verifiedAggregatePost(ctx, c.url(wx_base_url+"trade/closeOrder.action"), "legacyClose", form,
		[]string{"p1_MerchantNo", "p2_OrderNo", "p3_FrpCode", "p4_TrxNo"},
		[]string{"r1_MerchantNo", "ra_Status", "rb_Code", "rc_CodeMsg"})
	if err != nil {
		return nil, err
	}
	if r["ra_Status"] != "100" || r["rb_Code"] != "100" {
		return nil, &LegacyCloseError{
			Status: legacyCloseCode(r["ra_Status"]),
			Code:   legacyCloseCode(r["rb_Code"]),
		}
	}
	return r, nil
}
