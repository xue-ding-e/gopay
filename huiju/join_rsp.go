package huiju

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"
)

type Common struct {
	R0Version string `json:"r0_Version" form:"r0_Version"`
	Hmac      string `json:"hmac" form:"hmac"`
}

func (self *Common) GetHmac() string {
	return self.Hmac
}

type UniPayApiResponse struct {
	R1MerchantNo       string         `json:"r1_MerchantNo" form:"r1_MerchantNo"`
	R2OrderNo          string         `json:"r2_OrderNo" form:"r2_OrderNo"`
	R3Amount           string         `json:"r3_Amount" form:"r3_Amount"`
	R4Cur              string         `json:"r4_Cur" form:"r4_Cur"`
	R5Mp               string         `json:"r5_Mp" form:"r5_Mp"`
	R6FrpCode          string         `json:"r6_FrpCode" form:"r6_FrpCode"`
	R7TrxNo            string         `json:"r7_TrxNo" form:"r7_TrxNo"`
	R8MerchantBankCode string         `json:"r8_MerchantBankCode" form:"r8_MerchantBankCode"`
	R9SubMerchantNo    string         `json:"r9_SubMerchantNo" form:"r9_SubMerchantNo"`
	RaCode             StringOrNumber `json:"ra_Code" form:"ra_Code"`
	RbCodeMsg          string         `json:"rb_CodeMsg" form:"rb_CodeMsg"`
	RcResult           string         `json:"rc_Result" form:"rc_Result"`
	RdPic              string         `json:"rd_Pic" form:"rd_Pic"`
	Hmac               string         `json:"hmac" form:"hmac"`
}

type JoinNotifyRequest struct {
	R1MerchantNo  string `json:"r1_MerchantNo" form:"r1_MerchantNo"`
	R2OrderNo     string `json:"r2_OrderNo" form:"r2_OrderNo"`
	R3Amount      string `json:"r3_Amount" form:"r3_Amount"`
	R4Cur         string `json:"r4_Cur" form:"r4_Cur"`
	R5Mp          string `json:"r5_Mp" form:"r5_Mp"`
	R6Status      string `json:"r6_Status" form:"r6_Status"`
	R7TrxNo       string `json:"r7_TrxNo" form:"r7_TrxNo"`
	R8BankOrderNo string `json:"r8_BankOrderNo" form:"r8_BankOrderNo"`
	R9BankTrxNo   string `json:"r9_BankTrxNo" form:"r9_BankTrxNo"`
	RaPayTime     string `json:"ra_PayTime" form:"ra_PayTime"`
	RbDealTime    string `json:"rb_DealTime" form:"rb_DealTime"`
	RcBankCode    string `json:"rc_BankCode" form:"rc_BankCode"`
	Hmac          string `json:"hmac" form:"hmac"`
}

type RefundResponse struct {
	R1MerchantNo    string      `json:"r1_MerchantNo" form:"r1_MerchantNo"`
	R2OrderNo       string      `json:"r2_OrderNo" form:"r2_OrderNo"`
	R3RefundOrderNo string      `json:"r3_RefundOrderNo" form:"r3_RefundOrderNo"`
	R4RefundAmount  string      `json:"r4_RefundAmount" form:"r4_RefundAmount"`
	RaStatus        string      `json:"ra_Status" form:"ra_Status"`
	RbCode          json.Number `json:"rb_Code" form:"rb_Code"`
	RcCodeMsg       string      `json:"rc_CodeMsg" form:"rc_CodeMsg"`
	Hmac            string      `json:"hmac" form:"hmac"`
}

func (self *RefundResponse) Success() bool {
	return self.RaStatus == "100"
}

type RefundNotifyResponse struct {
	R1MerchantNo         string      `json:"r1_MerchantNo" form:"r1_MerchantNo"`
	R2OrderNo            string      `json:"r2_OrderNo" form:"r2_OrderNo"`
	R3RefundOrderNo      string      `json:"r3_RefundOrderNo" form:"r3_RefundOrderNo"` //商户业务平台生成的退款订单号
	R4RefundAmount       json.Number `json:"r4_RefundAmount" form:"r4_RefundAmount"`
	R5RefundTrxNo        string      `json:"r5_RefundTrxNo" form:"r5_RefundTrxNo"` //汇聚系统生成的系统退款流水号
	R6RefundCompleteTime string      `json:"r6_RefundCompleteTime" form:"r6_RefundCompleteTime"`
	R7RefundWay          string      `json:"r7_RefundWay" form:"r7_RefundWay"`
	R8ReceiveAccountNo   string      `json:"r8_ReceiveAccountNo" form:"r8_ReceiveAccountNo"`
	RaStatus             string      `json:"ra_Status" form:"ra_Status"`
	RbCode               string      `json:"rb_Code" form:"rb_Code"`
	RcCodeMsg            string      `json:"rc_CodeMsg" form:"rc_CodeMsg"`
	RDMarketRefAmount    string      `json:"rd_MarketRefAmount" form:"rd_MarketRefAmount"`
	RefundDiscountAmount string      `json:"rf_RefundDiscountAmount" form:"rf_RefundDiscountAmount"`
	REFundsAccount       string      `json:"re_FundsAccount" form:"re_FundsAccount"`
	Common
}

func (self *RefundNotifyResponse) BuildVerifyString() string {
	var sb bytes.Buffer
	sb.WriteString(self.R0Version)
	sb.WriteString(self.R1MerchantNo)
	sb.WriteString(self.R2OrderNo)
	sb.WriteString(self.R3RefundOrderNo)
	sb.WriteString(self.R4RefundAmount.String())
	sb.WriteString(self.R5RefundTrxNo)
	sb.WriteString(self.R6RefundCompleteTime)
	sb.WriteString(self.R7RefundWay)
	sb.WriteString(self.R8ReceiveAccountNo)
	sb.WriteString(self.RaStatus)
	sb.WriteString(self.RbCode)
	sb.WriteString(self.RcCodeMsg)
	sb.WriteString(self.RDMarketRefAmount)
	sb.WriteString(self.REFundsAccount)
	sb.WriteString(self.RefundDiscountAmount)
	return sb.String()
}

type StringOrNumber string

func (sn *StringOrNumber) UnmarshalJSON(b []byte) error {
	var s string
	if err := json.Unmarshal(b, &s); err == nil {
		*sn = StringOrNumber(s)
		return nil
	}
	var i int64
	if err := json.Unmarshal(b, &i); err == nil {
		*sn = StringOrNumber(strconv.FormatInt(i, 10))
		return nil
	}
	var f float64
	if err := json.Unmarshal(b, &f); err == nil {
		*sn = StringOrNumber(strconv.FormatFloat(f, 'f', -1, 64))
		return nil
	}
	return nil
}

// ====== 新增：payment 顶层响应与结构化 Data ======
// 顶层响应（包含状态与 data 原文）
type PaymentTop struct {
	StatusCode int             `json:"statusCode" form:"statusCode"`
	Message    string          `json:"message" form:"message"`
	Data       json.RawMessage `json:"data" form:"data"`
}

// SinglePay 提交返回
type SinglePayData struct {
	StatusCode      int    `json:"statusCode" form:"statusCode"`
	Message         string `json:"message" form:"message"`
	ErrorCode       string `json:"errorCode,omitempty" form:"errorCode"`
	ErrorDesc       string `json:"errorDesc,omitempty" form:"errorDesc"`
	UserNo          string `json:"userNo" form:"userNo"`
	MerchantOrderNo string `json:"merchantOrderNo" form:"merchantOrderNo"`
	Hmac            string `json:"hmac" form:"hmac"`
}

// SinglePayQuery 查询返回。
// ⚠ status/paidAmount/fee 用 FlexString:汇聚同一字段类型漂移(数字/字符串两种形态都实测存在),
// 裸 string 会在数字形态上 unmarshal 炸——2026-07-11 线上 queryHuiju 实锤
// "cannot unmarshal number into ... paidAmount of type string"(真实响应 paidAmount:590.00 为数字)。
type SinglePayQueryData struct {
	StatusCode           int        `json:"statusCode" form:"statusCode"`
	Message              string     `json:"message" form:"message"`
	Status               FlexString `json:"status,omitempty" form:"status"`
	ErrorCode            string     `json:"errorCode,omitempty" form:"errorCode"`
	ErrorDesc            string     `json:"errorDesc,omitempty" form:"errorDesc"`
	UserNo               string     `json:"userNo" form:"userNo"`
	MerchantOrderNo      string     `json:"merchantOrderNo" form:"merchantOrderNo"`
	PlatformSerialNo     string     `json:"platformSerialNo,omitempty" form:"platformSerialNo"`
	ReceiverAccountNoEnc string     `json:"receiverAccountNoEnc,omitempty" form:"receiverAccountNoEnc"`
	ReceiverNameEnc      string     `json:"receiverNameEnc,omitempty" form:"receiverNameEnc"`
	PaidAmount           FlexString `json:"paidAmount,omitempty" form:"paidAmount"`
	Fee                  FlexString `json:"fee,omitempty" form:"fee"`
	Hmac                 string     `json:"hmac" form:"hmac"`
}

// BatchPay 提交返回
type BatchPayData struct {
	StatusCode         int    `json:"statusCode" form:"statusCode"`
	Message            string `json:"message" form:"message"`
	Status             string `json:"status,omitempty" form:"status"`
	ErrorCode          string `json:"errorCode,omitempty" form:"errorCode"`
	ErrorDesc          string `json:"errorDesc,omitempty" form:"errorDesc"`
	UserNo             string `json:"userNo" form:"userNo"`
	MerchantBatchNo    string `json:"merchantBatchNo" form:"merchantBatchNo"`
	AcceptSuccessCount string `json:"acceptSuccessCount,omitempty" form:"acceptSuccessCount"`
	AcceptFailCount    string `json:"acceptFailCount,omitempty" form:"acceptFailCount"`
	RequestCount       string `json:"requestCount" form:"requestCount"`
	RequestAmount      string `json:"requestAmount" form:"requestAmount"`
	Hmac               string `json:"hmac" form:"hmac"`
}

// BatchPayQuery 批量查询返回
type BatchPayQueryData struct {
	StatusCode      int             `json:"statusCode" form:"statusCode"`
	Message         string          `json:"message" form:"message"`
	Status          string          `json:"status" form:"status"`
	ErrorCode       string          `json:"errorCode,omitempty" form:"errorCode"`
	ErrorDesc       string          `json:"errorDesc,omitempty" form:"errorDesc"`
	UserNo          string          `json:"userNo" form:"userNo"`
	MerchantBatchNo string          `json:"merchantBatchNo" form:"merchantBatchNo"`
	PlatformBatchNo string          `json:"platformBatchNo,omitempty" form:"platformBatchNo"`
	SuccessCount    string          `json:"successCount" form:"successCount"`
	SuccessAmount   string          `json:"successAmount" form:"successAmount"`
	FailCount       string          `json:"failCount" form:"failCount"`
	FailAmount      string          `json:"failAmount" form:"failAmount"`
	ProcessCount    string          `json:"processCount" form:"processCount"`
	ProcessAmount   string          `json:"processAmount" form:"processAmount"`
	RequestCount    string          `json:"requestCount" form:"requestCount"`
	RequestAmount   string          `json:"requestAmount" form:"requestAmount"`
	FeeSum          string          `json:"feeSum,omitempty" form:"feeSum"`
	BatchList       json.RawMessage `json:"batchList,omitempty" form:"batchList"`
	Hmac            string          `json:"hmac" form:"hmac"`
}

// AccountBalance 可取余额
type AccountBalanceData struct {
	StatusCode                int    `json:"statusCode" form:"statusCode"`
	Message                   string `json:"message" form:"message"`
	UserNo                    string `json:"userNo" form:"userNo"`
	UserName                  string `json:"userName,omitempty" form:"userName"`
	Currency                  string `json:"currency" form:"currency"`
	UseAbleSettAmount         string `json:"useAbleSettAmount,omitempty" form:"useAbleSettAmount"`
	AvailableSettAmountFrozen string `json:"availableSettAmountFrozen,omitempty" form:"availableSettAmountFrozen"`
	ErrorCode                 string `json:"errorCode,omitempty" form:"errorCode"`
	ErrorDesc                 string `json:"errorDesc,omitempty" form:"errorDesc"`
	Hmac                      string `json:"hmac" form:"hmac"`
}

// Advance 垫资查询
type AdvanceData struct {
	StatusCode           int    `json:"statusCode" form:"statusCode"`
	Message              string `json:"message" form:"message"`
	UserNo               string `json:"userNo" form:"userNo"`
	UserName             string `json:"userName" form:"userName"`
	Currency             string `json:"currency" form:"currency"`
	UseAbleAdvanceAmount string `json:"useAbleAdvanceAmount,omitempty" form:"useAbleAdvanceAmount"`
	CurrentAdvanceAmount string `json:"currentAdvanceAmount" form:"currentAdvanceAmount"`
	UsedAdvanceAmount    string `json:"usedAdvanceAmount" form:"usedAdvanceAmount"`
	AdvanceFrozenAmount  string `json:"advanceFrozenAmount" form:"advanceFrozenAmount"`
	Hmac                 string `json:"hmac" form:"hmac"`
}

type Notify struct {
	R1MerchantNo     string     `json:"r1_MerchantNo" form:"r1_MerchantNo"`
	R2OrderNo        string     `json:"r2_OrderNo" form:"r2_OrderNo"`
	R3Amount         JSONString `json:"r3_Amount" form:"r3_Amount"`
	R4Cur            string     `json:"r4_Cur" form:"r4_Cur"`
	R5Mp             string     `json:"r5_Mp" form:"r5_Mp"`
	R6_Status        JSONString `json:"r6_Status" form:"r6_Status"`
	R7TrxNo          string     `json:"r7_TrxNo" form:"r7_TrxNo"`
	R8BankOrderNo    string     `json:"r8_BankOrderNo" form:"r8_BankOrderNo"`
	R9BankTrxNo      string     `json:"r9_BankTrxNo" form:"r9_BankTrxNo"`
	RaPayTime        string     `json:"ra_PayTime" form:"ra_PayTime"`
	RbDealTime       string     `json:"rb_DealTime" form:"rb_DealTime"`
	RcBankCode       string     `json:"rc_BankCode" form:"rc_BankCode"`
	RdOpenId         string     `json:"rd_OpenId" form:"rd_OpenId"`
	ReDiscountAmount string     `json:"re_DiscountAmount" form:"re_DiscountAmount"`
	RhCardType       string     `json:"rh_cardType" form:"rh_cardType"`
	RjFee            string     `json:"rj_Fee" form:"rj_Fee"`
	RkFrpCode        string     `json:"rk_FrpCode" form:"rk_FrpCode"`
	RlContractId     string     `json:"rl_ContractId" form:"rl_ContractId"`
	RmSpecialInfo    string     `json:"rm_SpecialInfo" form:"rm_SpecialInfo"`
	RoSettleAmount   string     `json:"ro_SettleAmount" form:"ro_SettleAmount"`
	Common
}

// UpstreamTradeNo 返回银行/钱包返回的交易流水，不使用支付平台生成的 r8_BankOrderNo。
func (self *Notify) UpstreamTradeNo() string {
	if self == nil {
		return ""
	}
	return strings.TrimSpace(self.R9BankTrxNo)
}

func (self *Notify) BuildVerifyString() string {
	var sb bytes.Buffer
	sb.WriteString(self.R0Version)
	sb.WriteString(self.R1MerchantNo)
	sb.WriteString(self.R2OrderNo)
	sb.WriteString(string(self.R3Amount))
	sb.WriteString(self.R4Cur)
	sb.WriteString(self.R5Mp)
	sb.WriteString(string(self.R6_Status))
	sb.WriteString(self.R7TrxNo)
	sb.WriteString(self.R8BankOrderNo)
	sb.WriteString(self.R9BankTrxNo)
	sb.WriteString(self.RaPayTime)
	sb.WriteString(self.RbDealTime)
	sb.WriteString(self.RcBankCode)
	sb.WriteString(self.RdOpenId)
	sb.WriteString(self.ReDiscountAmount)
	sb.WriteString(self.RhCardType)
	sb.WriteString(self.RjFee)
	sb.WriteString(self.RkFrpCode)
	sb.WriteString(self.RlContractId)
	sb.WriteString(self.RmSpecialInfo)
	sb.WriteString(self.RoSettleAmount)
	return sb.String()
}

type O代付Notify struct {
	Status            JSONString `json:"status" form:"status"`
	ErrorCode         string     `json:"errorCode" form:"errorCode"`
	ErrorCodeDesc     string     `json:"errorCodeDesc" form:"errorCodeDesc"`
	UserNo            string     `json:"userNo" form:"userNo"`
	TradeMerchantNo   string     `json:"tradeMerchantNo" form:"tradeMerchantNo"`
	MerchantOrderNo   string     `json:"merchantOrderNo" form:"merchantOrderNo"`
	PlatformSerialNo  string     `json:"platformSerialNo" form:"platformSerialNo"`
	ReceiverAccountNo string     `json:"receiverAccountNoEnc" form:"receiverAccountNoEnc"`
	ReceiverName      string     `json:"receiverNameEnc" form:"receiverNameEnc"`
	PaidAmount        JSONString `json:"paidAmount" form:"paidAmount"`
	Fee               JSONString `json:"fee" form:"fee"`
	Common
}

func (self *O代付Notify) BuildVerifyString() string {
	var sb bytes.Buffer
	sb.WriteString(string(self.Status))
	sb.WriteString(self.ErrorCode)
	sb.WriteString(self.ErrorCodeDesc)
	sb.WriteString(self.UserNo)
	sb.WriteString(self.TradeMerchantNo)
	sb.WriteString(self.MerchantOrderNo)
	sb.WriteString(self.PlatformSerialNo)
	sb.WriteString(self.ReceiverAccountNo)
	sb.WriteString(self.ReceiverName)
	sb.WriteString(string(self.PaidAmount))
	sb.WriteString(string(self.Fee))
	return sb.String()
}

type JSONString string

func (s *JSONString) UnmarshalJSON(b []byte) error {
	bb := bytes.TrimSpace(b)
	if bytes.Equal(bb, []byte("null")) {
		*s = ""
		return nil
	}
	if len(bb) >= 2 && bb[0] == '"' && bb[len(bb)-1] == '"' {
		var str string
		if err := json.Unmarshal(bb, &str); err != nil {
			return err
		}
		*s = JSONString(str)
		return nil
	}
	*s = JSONString(bb)
	return nil
}
