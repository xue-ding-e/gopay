package huiju

import (
	"context"
	"errors"
	"net/url"
	"strings"
)

// AggregatePrepay submits a current tradeRt/uniPay aggregation order and
// returns only response fields authenticated with the response HMAC.
//
// The legacy UniPayApi method remains available for existing merchants whose
// account still uses www.joinpay.com/trade/uniPayApi.action. New integrations
// should prefer this method because it follows the current V2.6 tradeRt
// contract documented by JoinPay.
func (c *JoinClient) AggregatePrepay(ctx context.Context, body BodyMap) (OrderQueryEvidence, error) {
	if ctx == nil || c == nil || strings.TrimSpace(c.MerchantNo) == "" || c.ApiKey == "" {
		return nil, errors.New("汇聚聚合下单商户未配置")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if body == nil {
		return nil, errors.New("汇聚聚合下单参数为空")
	}
	order := strings.TrimSpace(body.Get("p2_OrderNo"))
	product := strings.TrimSpace(body.Get("q1_FrpCode"))
	if order == "" || len(order) > 50 || strings.TrimSpace(body.Get("p2_OrderNo")) != order {
		return nil, errors.New("汇聚聚合下单订单号无效")
	}
	if product == "" || len(product) > 50 || strings.TrimSpace(body.Get("q1_FrpCode")) != product {
		return nil, errors.New("汇聚聚合下单交易类型无效")
	}
	if body.Get("p4_Cur") != "1" || aggregateCents(body.Get("p3_Amount")) == "" {
		return nil, errors.New("汇聚聚合下单币种或金额无效")
	}

	body.Set("p0_Version", "2.6")
	body.Set("p1_MerchantNo", c.MerchantNo)
	form := url.Values{}
	for key := range body {
		form.Set(key, body.Get(key))
	}
	form.Set("hmac", buildUniPayReqSign(body, c.ApiKey))
	result, err := c.verifiedTradeRt(ctx, "uniPay", form, unionPrepayFields)
	if err != nil {
		return nil, err
	}
	if result["r0_Version"] != "2.6" || result["r1_MerchantNo"] != c.MerchantNo ||
		result["r2_OrderNo"] != order || result["r4_Cur"] != "1" ||
		aggregateCents(result["r3_Amount"]) != aggregateCents(body.Get("p3_Amount")) ||
		(result["r6_FrpCode"] != "" && result["r6_FrpCode"] != product) {
		return nil, errors.New("汇聚聚合下单响应与原请求不一致")
	}
	if result["ra_Code"] != "100" {
		return nil, errors.New("汇聚聚合下单未成功受理")
	}
	return result, nil
}

// AggregateQuery queries a current tradeRt aggregation order and verifies the
// response HMAC before returning any financial evidence.
func (c *JoinClient) AggregateQuery(ctx context.Context, order string) (OrderQueryEvidence, error) {
	if c == nil || strings.TrimSpace(order) == "" || strings.TrimSpace(order) != order || len(order) > 50 {
		return nil, errors.New("汇聚聚合查单订单号无效")
	}
	if c.MerchantNo == "" || c.ApiKey == "" {
		return nil, errors.New("汇聚聚合查单商户未配置")
	}
	form := url.Values{"p0_Version": {"2.6"}, "p1_MerchantNo": {c.MerchantNo}, "p2_OrderNo": {order}}
	form.Set("hmac", orderQueryDigest("2.6"+c.MerchantNo+order+c.ApiKey))
	result, err := c.verifiedTradeRt(ctx, "queryOrder", form, orderQuerySignFields)
	if err != nil {
		return nil, err
	}
	if result["r0_Version"] != "2.6" || result["r1_MerchantNo"] != c.MerchantNo || result["r2_OrderNo"] != order {
		return nil, errors.New("汇聚聚合查单返回的版本、商户或订单身份不一致")
	}
	return result, nil
}
