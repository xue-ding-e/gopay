package huiju

import (
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const verifiedOrderQueryURL = "https://trade.joinpay.com/tradeRt/queryOrder"

// OrderQueryEvidence contains only fields authenticated by the query protocol.
// Query and notification signatures have different field orders and cannot be interchanged.
type OrderQueryEvidence map[string]string

// Official query specification: https://b.joinpay.com/apis/public/getOpenApiArticle?menuId=63&isPreview=false
var orderQuerySignFields = []string{
	"r0_Version", "r1_MerchantNo", "r2_OrderNo", "r3_Amount", "r4_ProductName",
	"r5_TrxNo", "r6_BankTrxNo", "r7_Fee", "r8_FrpCode", "ra_Status", "rb_Code",
	"rc_CodeMsg", "rd_OpenId", "re_DiscountAmount", "rf_PayTime", "rh_cardType",
	"rj_BankCode", "rl_ContractId", "rm_SpecialInfo", "ro_SettleAmount",
}

func newOrderQueryHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12}},
		// No redirects: credentials and signed requests are restricted to the fixed query endpoint.
		CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("汇聚查单不允许重定向") },
	}
}

// QueryOrderVerified uses a query-only TLS-verified transport and checks the mandatory response HMAC.
// Existing payment/refund transport and signature behavior are deliberately independent.
func (c *JoinClient) QueryOrderVerified(orderNo string) (OrderQueryEvidence, error) {
	return c.QueryOrderVerifiedContext(c.context(), orderNo)
}

// QueryOrderVerifiedContext queries with caller cancellation and verifies the response HMAC.
func (c *JoinClient) QueryOrderVerifiedContext(ctx context.Context, orderNo string) (OrderQueryEvidence, error) {
	var cli = newOrderQueryHTTPClient()
	defer cli.CloseIdleConnections()
	return c.queryOrderVerifiedWithClientContext(ctx, cli, orderNo)
}

func (c *JoinClient) queryOrderVerifiedWithClient(cli *http.Client, orderNo string) (OrderQueryEvidence, error) {
	return c.queryOrderVerifiedWithClientContext(context.Background(), cli, orderNo)
}

func (c *JoinClient) queryOrderVerifiedWithClientContext(ctx context.Context, cli *http.Client, orderNo string) (OrderQueryEvidence, error) {
	if ctx == nil {
		return nil, errors.New("汇聚查单context为空")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c == nil || strings.TrimSpace(c.MerchantNo) == "" || c.ApiKey == "" || strings.TrimSpace(orderNo) == "" {
		return nil, errors.New("汇聚验签查单缺少商户、密钥或原订单号")
	}
	var form = url.Values{"p0_Version": {"2.6"}, "p1_MerchantNo": {c.MerchantNo}, "p2_OrderNo": {orderNo}}
	form.Set("hmac", orderQueryDigest("2.6"+c.MerchantNo+orderNo+c.ApiKey))
	result, err := c.postSignedAggregate(ctx, cli, verifiedOrderQueryURL, form, orderQuerySignFields)
	if err != nil {
		return nil, err
	}
	if result["r0_Version"] != "2.6" || result["r1_MerchantNo"] != c.MerchantNo || result["r2_OrderNo"] != orderNo {
		return nil, errors.New("汇聚查单返回版本、商户或订单身份不一致")
	}
	return result, nil
}

// postSignedAggregate authenticates exactly the fields and lexical amounts sent by the gateway.
func (c *JoinClient) postSignedAggregate(ctx context.Context, cli *http.Client, endpoint string, form url.Values, fields []string) (OrderQueryEvidence, error) {
	var req, err = http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var resp, requestErr = cli.Do(req)
	if requestErr != nil {
		return nil, requestErr
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("汇聚聚合网关HTTP状态异常: %d", resp.StatusCode)
	}
	const maxQueryBody = 2 << 20
	var body, readErr = io.ReadAll(io.LimitReader(resp.Body, maxQueryBody+1))
	if readErr != nil {
		return nil, readErr
	}
	if len(body) > maxQueryBody {
		return nil, errors.New("汇聚查单响应过大")
	}
	var values map[string]interface{}
	var decoder = json.NewDecoder(strings.NewReader(string(body)))
	decoder.UseNumber() // Preserve 1.00 exactly: signed numeric lexical values must not round-trip through float64.
	if err := decoder.Decode(&values); err != nil {
		return nil, err
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return nil, errors.New("汇聚查单响应含多余数据")
	}
	var result = make(OrderQueryEvidence, len(fields))
	var signed strings.Builder
	for _, field := range fields {
		var value string
		switch raw := values[field].(type) {
		case nil:
		case string:
			value = raw
		case json.Number:
			if field == "rc_Result" {
				return nil, errors.New("汇聚控件流水号必须为字符串")
			}
			value = raw.String()
		default:
			return nil, fmt.Errorf("汇聚查单签名字段类型无效: %s", field)
		}
		result[field] = value
		signed.WriteString(value)
	}
	signed.WriteString(c.ApiKey)
	var signature, ok = values["hmac"].(string)
	if !ok || signature == "" || !strings.EqualFold(signature, orderQueryDigest(signed.String())) {
		return nil, errors.New("汇聚查单平台签名缺失或无效")
	}
	if result["r1_MerchantNo"] == "" || result["r1_MerchantNo"] != c.MerchantNo {
		return nil, errors.New("汇聚聚合网关返回商户不匹配")
	}
	return result, nil
}

func orderQueryDigest(value string) string {
	var sum = md5.Sum([]byte(value)) // Provider-mandated protocol; do not substitute the notification algorithm.
	return hex.EncodeToString(sum[:])
}
