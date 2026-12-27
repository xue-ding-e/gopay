package yeepay

import "encoding/json"

// PayoutResult 企业付款下单、查询及验签后通知的数据；金额单位为元。
// UA00000 表示受理或查询成功；SUCCESS 是渠道当次成功，后续 isReversed 银行冲退须优先处理。
type PayoutResult struct {
	RequestNo           string      `json:"requestNo"`
	MerchantNo          string      `json:"merchantNo"`
	OrderNo             string      `json:"orderNo"`
	Status              string      `json:"status"`
	ReturnCode          string      `json:"returnCode"`
	ReturnMsg           string      `json:"returnMsg"`
	FailCode            string      `json:"failCode"`
	FailReason          string      `json:"failReason"`
	OrderAmount         json.Number `json:"orderAmount"`
	Fee                 json.Number `json:"fee"`
	ReceiverAccountNo   string      `json:"receiverAccountNo"`
	ReceiverAccountName string      `json:"receiverAccountName"`
	IsReversed          bool        `json:"isReversed"`
}
