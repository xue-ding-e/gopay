package shouxinyi

import "strings"

type ResponseObject struct {
	Hmac     string `json:"hmac"`     //参数签名
	Status   string `json:"status"`   //请求状态
	Code     string `json:"code"`     //错误编码
	Cause    string `json:"cause"`    //错误内容
	Error    string `json:"error"`    //异常信息
	ErrorMsg string `json:"errorMsg"` //错误信息
}

func (p *ResponseObject) GetHmac() string {
	return p.Hmac
}

// 支付订单响应
type PayOrderBacks struct {
	MerchantId            string `json:"merchantId"`
	RequestId             string `json:"requestId"`
	PartnerId             string `json:"partnerId"`
	RedirectUrl           string `json:"redirectUrl"`
	ScanCode              string `json:"scanCode"`
	ScanCodeURL           string `json:"scanCodeUrl"`
	AppParams             string `json:"appParams"`
	JsString              string `json:"jsString"`
	PaymentOrderId        string `json:"paymentOrderId"`
	RealBankRequestNumber string `json:"realBankRequestNumber"` // 上游银行订单号
	RealBankSerialNumber  string `json:"realBankSerialNumber"`  // 银行流水号
	ResponseObject
}

// 订单响应内容
type OrderResponse struct {
	MerchantId            string `json:"merchantId"`
	RequestId             string `json:"requestId"`
	PartnerId             string `json:"partnerId"`
	SerialNumber          string `json:"serialNumber"`          // 首信易支付流水号
	RealBankRequestNumber string `json:"realBankRequestNumber"` // 上游银行订单号
	RealBankSerialNumber  string `json:"realBankSerialNumber"`  // 银行流水号
	ResponseObject
}

// CallbackData 为支付终态通知，OrderAmount 和 TotalRefundAmount 的单位为分。
type CallbackData struct {
	PartnerId             string `json:"partnerId"`
	ClearingOrg           string `json:"clearingOrg"`           // 清算机构
	CompleteDateTime      string `json:"completeDateTime"`      // 完成时间
	DeliveryStatus        string `json:"deliveryStatus"`        // 交付状态
	FeeBear               string `json:"feeBear"`               // 费用承担方
	MerchantId            string `json:"merchantId"`            // 商户ID
	OrderAmount           string `json:"orderAmount"`           // 订单金额
	OrderCurrency         string `json:"orderCurrency"`         // 订单币种
	PaymentModeAlias      string `json:"paymentModeAlias"`      // 支付方式别名
	RealBankRequestNumber string `json:"realBankRequestNumber"` // 银行请求号
	RealBankSerialNumber  string `json:"realBankSerialNumber"`  // 银行流水号
	Remark                string `json:"remark"`                // 备注
	RequestId             string `json:"requestId"`             // 请求ID
	SerialNumber          string `json:"serialNumber"`          // 流水号
	Status                string `json:"status"`                // 状态
	TotalRefundAmount     string `json:"totalRefundAmount"`     // 总退款金额
	TotalRefundCount      string `json:"totalRefundCount"`      // 总退款次数
}

// UpstreamTradeNo 返回首信易回传的上游订单号；realBankSerialNumber 单独保留。
func (c *CallbackData) UpstreamTradeNo() string {
	if c == nil {
		return ""
	}
	return strings.TrimSpace(c.RealBankRequestNumber)
}
