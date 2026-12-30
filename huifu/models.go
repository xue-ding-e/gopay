package huifu

import (
	"encoding/json"

	"github.com/huifurepo/bspay-go-sdk/BsPaySdk"
)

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
type WithholdPayRequest = BsPaySdk.V2TradeOnlinepaymentWithholdpayRequest
type OnekeyCardbindRequest = BsPaySdk.V2QuickbuckleOnekeyCardbindRequest
type WithholdApplyRequest = BsPaySdk.V2QuickbuckleWithholdApplyRequest
type WithholdPageGetRequest = BsPaySdk.V2QuickbuckleWithholdPageGetRequest
type WithholdQueryRequest = BsPaySdk.V2QuickbuckleWithholdQueryRequest
type BindCardinfoQueryRequest = BsPaySdk.V2QuickbuckleBindCardinfoQueryRequest
type BankQueryRequest = BsPaySdk.V2QuickbuckleBankQueryRequest
type QuickbuckleUnbindRequest = BsPaySdk.V2QuickbuckleUnbindRequest
type QuickbuckleQueryRequest = BsPaySdk.V2QuickbuckleQueryRequest
type QuickbuckleApplyRequest = BsPaySdk.V3QuickbuckleApplyRequest
type QuickbuckleConfirmRequest = BsPaySdk.V3QuickbuckleConfirmRequest
type IndividualBasicDataRequest = BsPaySdk.V2UserBasicdataIndvRequest
type BusiOpenRequest = BsPaySdk.V2UserBusiOpenRequest
type AccountBalanceQueryRequest = BsPaySdk.V2TradeAcctpaymentBalanceQueryRequest

// Compatibility type names for the business migration from bspay-go-sdk.
type V2TradePaymentJspayRequest = JSPayRequest
type V3TradePaymentScanpayQueryRequest = ScanpayQueryRequest
type V3TradePaymentScanpayRefundRequest = ScanpayRefundRequest
type V3TradePaymentScanpayRefundqueryRequest = ScanpayRefundQueryRequest
type V2TradePaymentScanpayCloseRequest = ScanpayCloseRequest
type V2TradeOnlinepaymentQueryRequest = OnlinePaymentQueryRequest
type V2TradeOnlinepaymentQuickpayFrontpayRequest = QuickpayFrontpayRequest
type V2QuickbuckleOnekeyCardbindRequest = OnekeyCardbindRequest
type V2QuickbuckleUnbindRequest = QuickbuckleUnbindRequest
type V2QuickbuckleQueryRequest = QuickbuckleQueryRequest
type V2QuickbuckleWithholdApplyRequest = WithholdApplyRequest
type V3TradeOnlinepaymentQuickpaySmssendRequest = QuickpaySmsSendRequest
type V3TradeOnlinepaymentQuickpayPayRequest = QuickpayPayRequest
type V2UserBasicdataIndvRequest = IndividualBasicDataRequest
type V2UserBusiOpenRequest = BusiOpenRequest
type V2TradeAcctpaymentBalanceQueryRequest = AccountBalanceQueryRequest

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
	WithholdPayPath         = BsPaySdk.V2_TRADE_ONLINEPAYMENT_WITHHOLDPAY
	OnekeyCardbindPath      = BsPaySdk.V2_QUICKBUCKLE_ONEKEY_CARDBIND
	WithholdApplyPath       = BsPaySdk.V2_QUICKBUCKLE_WITHHOLD_APPLY
	WithholdPageGetPath     = BsPaySdk.V2_QUICKBUCKLE_WITHHOLD_PAGE_GET
	WithholdQueryPath       = BsPaySdk.V2_QUICKBUCKLE_WITHHOLD_QUERY
	BindCardinfoQueryPath   = BsPaySdk.V2_QUICKBUCKLE_BIND_CARDINFO_QUERY
	BankQueryPath           = BsPaySdk.V2_QUICKBUCKLE_BANK_QUERY
	QuickbuckleUnbindPath   = BsPaySdk.V2_QUICKBUCKLE_UNBIND
	QuickbuckleQueryPath    = BsPaySdk.V2_QUICKBUCKLE_QUERY
	QuickbuckleApplyPath    = BsPaySdk.V3_QUICKBUCKLE_APPLY
	QuickbuckleConfirmPath  = BsPaySdk.V3_QUICKBUCKLE_CONFIRM
	IndividualBasicDataPath = BsPaySdk.V2_USER_BASICDATA_INDV
	BusiOpenPath            = BsPaySdk.V2_USER_BUSI_OPEN
	AccountBalanceQueryPath = BsPaySdk.V2_TRADE_ACCTPAYMENT_BALANCE_QUERY

	// Compatibility names for business facades migrating from bspay-go-sdk.
	V2_TRADE_PAYMENT_JSPAY                   = JSPayPath
	V3_TRADE_PAYMENT_SCANPAY_QUERY           = ScanpayQueryPath
	V3_TRADE_PAYMENT_SCANPAY_REFUND          = ScanpayRefundPath
	V3_TRADE_PAYMENT_SCANPAY_REFUNDQUERY     = ScanpayRefundQueryPath
	V2_TRADE_PAYMENT_SCANPAY_CLOSE           = ScanpayClosePath
	V2_TRADE_ONLINEPAYMENT_QUERY             = OnlinePaymentQueryPath
	V2_TRADE_ONLINEPAYMENT_QUICKPAY_FRONTPAY = QuickpayFrontpayPath
)

// IsAccepted reports Huifu's normal successful response code in the decoded
// data segment. The older and newer products use two documented success codes.
func (r *Response) IsAccepted() bool {
	if r == nil {
		return false
	}
	return successCode(r.Data["resp_code"])
}

func successCode(code any) bool {
	return code == "00000000" || code == "00000"
}

// DataString returns a string field without converting numeric JSON through
// float64, preserving amount lexical forms where the provider returned them as
// JSON numbers.
func (r *Response) DataString(key string) string {
	if r == nil {
		return ""
	}
	return fieldText(r.Data[key])
}

func fieldText(v any) string {
	switch value := v.(type) {
	case string:
		return value
	case json.Number:
		return value.String()
	default:
		return ""
	}
}
