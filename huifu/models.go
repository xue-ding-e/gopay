package huifu

import "github.com/huifurepo/bspay-go-sdk/BsPaySdk"

// Request aliases keep the generated Huifu field contracts available under
// GoPay while the transport and verification implementation stays in this
// package. They can be replaced with GoPay-owned structs in a later major API.
type JSPayRequest = BsPaySdk.V2TradePaymentJspayRequest
type ScanpayQueryRequest = BsPaySdk.V3TradePaymentScanpayQueryRequest
type ScanpayRefundRequest = BsPaySdk.V3TradePaymentScanpayRefundRequest
type ScanpayRefundQueryRequest = BsPaySdk.V3TradePaymentScanpayRefundqueryRequest
type ScanpayCloseRequest = BsPaySdk.V2TradePaymentScanpayCloseRequest
type OnlinePaymentQueryRequest = BsPaySdk.V2TradeOnlinepaymentQueryRequest
type QuickpayFrontpayRequest = BsPaySdk.V2TradeOnlinepaymentQuickpayFrontpayRequest
type QuickpaySmsSendRequest = BsPaySdk.V3TradeOnlinepaymentQuickpaySmssendRequest
type QuickpayPayRequest = BsPaySdk.V3TradeOnlinepaymentQuickpayPayRequest
type OnekeyCardbindRequest = BsPaySdk.V2QuickbuckleOnekeyCardbindRequest
type WithholdApplyRequest = BsPaySdk.V2QuickbuckleWithholdApplyRequest
type QuickbuckleUnbindRequest = BsPaySdk.V2QuickbuckleUnbindRequest
type QuickbuckleQueryRequest = BsPaySdk.V2QuickbuckleQueryRequest
type IndividualBasicDataRequest = BsPaySdk.V2UserBasicdataIndvRequest

const (
	JSPayPath               = BsPaySdk.V2_TRADE_PAYMENT_JSPAY
	ScanpayQueryPath        = BsPaySdk.V3_TRADE_PAYMENT_SCANPAY_QUERY
	ScanpayRefundPath       = BsPaySdk.V3_TRADE_PAYMENT_SCANPAY_REFUND
	ScanpayRefundQueryPath  = BsPaySdk.V3_TRADE_PAYMENT_SCANPAY_REFUNDQUERY
	ScanpayClosePath        = BsPaySdk.V2_TRADE_PAYMENT_SCANPAY_CLOSE
	OnlinePaymentQueryPath  = BsPaySdk.V2_TRADE_ONLINEPAYMENT_QUERY
	QuickpayFrontpayPath    = BsPaySdk.V2_TRADE_ONLINEPAYMENT_QUICKPAY_FRONTPAY
	QuickpaySmsSendPath     = BsPaySdk.V3_TRADE_ONLINEPAYMENT_QUICKPAY_SMSSEND
	QuickpayPayPath         = BsPaySdk.V3_TRADE_ONLINEPAYMENT_QUICKPAY_PAY
	OnekeyCardbindPath      = BsPaySdk.V2_QUICKBUCKLE_ONEKEY_CARDBIND
	WithholdApplyPath       = BsPaySdk.V2_QUICKBUCKLE_WITHHOLD_APPLY
	QuickbuckleUnbindPath   = BsPaySdk.V2_QUICKBUCKLE_UNBIND
	QuickbuckleQueryPath    = BsPaySdk.V2_QUICKBUCKLE_QUERY
	IndividualBasicDataPath = BsPaySdk.V2_USER_BASICDATA_INDV
)

// IsAccepted reports Huifu's normal successful response code in the decoded
// data segment. The older and newer products use two documented success codes.
func (r *Response) IsAccepted() bool {
	if r == nil {
		return false
	}
	code, _ := r.Data["resp_code"].(string)
	return code == "00000000" || code == "00000"
}

// DataString returns a string field without converting numeric JSON through
// float64, preserving amount lexical forms where the provider returned them as
// JSON numbers.
func (r *Response) DataString(key string) string {
	if r == nil {
		return ""
	}
	switch value := r.Data[key].(type) {
	case string:
		return value
	case interface{ String() string }:
		return value.String()
	default:
		return ""
	}
}
