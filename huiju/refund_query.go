package huiju

import (
	"encoding/json"
	"fmt"
)

// 退款查询(新接口)：POST trade.joinpay.com/tradeRt/queryRefund，返回 JSON。
// 与旧 QueryRefund(www.joinpay.com/trade/queryRefund.action) 区分；新接口 ra_Status 语义明确、字段更全。
// 用途：退款回调丢失时的对账兜底——第三方已退成功但本地回调没到，主动查实再补收尾。
const joinURL_QueryRefundV2 = "https://trade.joinpay.com/tradeRt/queryRefund"

// ra_Status 退款状态
const (
	RefundQueryStatusSuccess    = "100" // 成功
	RefundQueryStatusFailed     = "101" // 失败
	RefundQueryStatusProcessing = "102" // 处理中
)

// RefundQueryResponse 退款查询应答(新接口 JSON)
type RefundQueryResponse struct {
	R0Version            string `json:"r0_Version"`
	R1MerchantNo         string `json:"r1_MerchantNo"`
	R2RefundOrderNo      string `json:"r2_RefundOrderNo"`
	R3RefundAmount       string `json:"r3_RefundAmount"`       // 退款金额(元)
	R4RefundTrxNo        string `json:"r4_RefundTrxNo"`        // 退款流水号
	R5RefundCompleteTime string `json:"r5_RefundCompleteTime"` // 退款完成时间
	R9ReceiveAccountNo   string `json:"r9_ReceiveAccountNo"`   // 退款入账账户
	RaStatus             string `json:"ra_Status"`             // 100成功/101失败/102处理中
	RbCode               string `json:"rb_Code"`               // 响应码
	RcCodeMsg            string `json:"rc_CodeMsg"`            // 响应码描述
	Hmac                 string `json:"hmac"`
}

// IsSuccess 退款是否已成功到账
func (r *RefundQueryResponse) IsSuccess() bool {
	return r != nil && r.RaStatus == RefundQueryStatusSuccess
}

// QueryRefundStatus 按退款订单号(p2_RefundOrderNo，即发起退款时的 RefundOrderNo=售后单号)查询第三方退款真实状态。
// 签名：除 hmac 外按 key 字母序拼值 + apiKey，MD5 大写(与支付/退款同 SortJoinSignParams，已实测)。
func (this *joinClient) QueryRefundStatus(refundOrderNo string) (*RefundQueryResponse, error) {
	body := make(BodyMap)
	body.Set("p0_Version", "2.3")
	body.Set("p1_MerchantNo", this.MerchantNo)
	body.Set("p2_RefundOrderNo", refundOrderNo)
	body.Set("hmac", md5Upper(SortJoinSignParams(this.ApiKey, body)))

	respBytes, err := this.postForm(joinURL_QueryRefundV2, body)
	if err != nil {
		return nil, fmt.Errorf("汇聚退款查询请求失败: %w", err)
	}
	resp := new(RefundQueryResponse)
	if err := json.Unmarshal(respBytes, resp); err != nil {
		return nil, fmt.Errorf("汇聚退款查询响应解析失败: %w", err)
	}
	return resp, nil
}
