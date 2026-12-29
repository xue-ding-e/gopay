package huiju

// ============================================================================
// 汇聚「快捷直接支付」(api.joinpay.com/fastpay,App 内收卡 + 短信两步)。
// 对照官方 PDF 快捷直接支付_API_V1.2 §4。
//   ① DirectPaySms(短信接口 fastPay.direct.paySms):上送银行卡敏感信息(姓名/证件/卡号/手机号,AES 加密),银行发短信。
//   ② DirectSmsPay(短信支付 fastPay.direct.smsPay):上送短信验证码确认扣款,异步通知到 callback_url。
//   ③ Query(订单查询 fastPay.query) / ④ Refund(退款 fastPay.refund)。
// 敏感字段一律明文传入,内部用 16 位 AES 密钥加密,该密钥经平台公钥加密进 sec_key(见 fastpay_client/crypto)。
// ============================================================================

const (
	fastpayPathFastpay = "/fastpay"
	fastpayPathQuery   = "/query"
	fastpayPathRefund  = "/refund"

	MethodDirectPaySms       = "fastPay.direct.paySms" // 快捷直接-短信接口
	MethodDirectSmsPay       = "fastPay.direct.smsPay" // 快捷直接-短信支付接口
	MethodFastpayQuery       = "fastPay.query"         // 快捷支付订单查询(直接/协议共用)
	MethodFastpayRefundQuery = "refund.query"
	MethodFastpayRefund      = "fastPay.refund" // 快捷支付退款(直接/协议共用)
)

// putIf 仅在 v 非空时写入 map(可选字段空值不参与请求/签名,对齐官方"空值不参与签名")。
func putIf(m map[string]interface{}, k, v string) {
	if v != "" {
		m[k] = v
	}
}

// DirectPaySmsReq 快捷直接-短信接口请求。银行卡敏感字段【明文】传入,方法内部 AES 加密。
// json tag = 前端/API 入参契约(SDK 方法用 map 构造请求、不 Marshal 本结构,tag 仅供 API ShouldBindJSON 绑定)。
// ⚠ callback_url 由后端从配置注入(client.NotifyURL 兜底),前端不传也不应传(json:"-")。
type DirectPaySmsReq struct {
	MchNoTrade    string `json:"mchNoTrade"`    // 报备商户号(可空)
	OrderNo       string `json:"orderNo"`       // mch_order_no 商户订单号(=充值单号 rechargeNo)
	Amount        string `json:"amount"`        // order_amount 元,两位小数(如 0.10)
	ReqTime       string `json:"reqTime"`       // mch_req_time 下单时间 yyyy-MM-dd HH:mm:ss(须与短信支付一致)
	OrderDesc     string `json:"orderDesc"`     // order_desc 订单描述 ≤60
	CallbackURL   string `json:"-"`             // callback_url 后端注入,不接受前端传值
	CallbackParam string `json:"callbackParam"` // 透传(可空)
	FaceTrxNo     string `json:"-"`             // 服务端核实的本次交易核身流水。
	PayerName     string `json:"cardName"`      // 持卡人姓名(明文)
	IDType        string `json:"idType"`        // 证件类型(见附录,通常 1=身份证)
	IDNo          string `json:"certId"`        // 证件号(明文)
	BankCardNo    string `json:"cardNo"`        // 银行卡号(明文)
	MobileNo      string `json:"phone"`         // 银行预留手机号(明文)
	ExpireDate    string `json:"expireDate"`    // 信用卡有效期 YY/MM(明文,信用卡必填)
	CVV           string `json:"cvv"`           // 信用卡 CVV(明文,信用卡必填)
	IPNum         string `json:"ipNum"`         // 分期数(可空:3/6/9/12/18/24/36)
	IPMode        string `json:"ipMode"`        // 分期贴息 0/1/2(上送分期数时必传)
}

// DirectPaySms 快捷直接-短信接口:上送卡信息,银行向预留手机号发短信验证码。
func (c *FastpayClient) DirectPaySms(req DirectPaySmsReq) (*FastpayResp, error) {
	if c == nil {
		return nil, ErrInput
	}
	callbackURL := req.CallbackURL
	if callbackURL == "" {
		callbackURL = c.NotifyURL
	}
	biz := map[string]interface{}{
		"mch_order_no": req.OrderNo,
		"order_amount": req.Amount,
		"mch_req_time": req.ReqTime,
		"order_desc":   req.OrderDesc,
		"callback_url": callbackURL,
		"id_type":      req.IDType,
	}
	putIf(biz, "mch_no_trade", req.MchNoTrade)
	putIf(biz, "callback_param", req.CallbackParam)
	putIf(biz, "face_trx_no", req.FaceTrxNo)
	putIf(biz, "ip_num", req.IPNum)
	putIf(biz, "ip_mode", req.IPMode)
	return c.protected(c.context(), fastpayPathFastpay, MethodDirectPaySms, "1.0", biz, map[string]string{"payer_name": req.PayerName, "id_no": req.IDNo, "bank_card_no": req.BankCardNo, "mobile_no": req.MobileNo, "expire_date": req.ExpireDate, "cvv": req.CVV})
}

// DirectSmsPayReq 快捷直接-短信支付确认请求(无敏感字段,无需 sec_key)。
// ⚠️ 订单号/下单时间/报备商户号须与 DirectPaySms 完全一致。
type DirectSmsPayReq struct {
	MchNoTrade string `json:"mchNoTrade"` // 报备商户号(与短信接口一致,可空)
	OrderNo    string `json:"orderNo"`    // mch_order_no(与短信接口一致)
	ReqTime    string `json:"reqTime"`    // mch_req_time(与短信接口一致)
	SmsCode    string `json:"smsCode"`    // 短信验证码
}

// DirectSmsPay 快捷直接-短信支付:上送短信验证码确认扣款。
func (c *FastpayClient) DirectSmsPay(req DirectSmsPayReq) (*FastpayResp, error) {
	biz := map[string]interface{}{
		"mch_order_no": req.OrderNo,
		"mch_req_time": req.ReqTime,
		"sms_code":     req.SmsCode,
	}
	putIf(biz, "mch_no_trade", req.MchNoTrade)
	return c.DoRequest(fastpayPathFastpay, MethodDirectSmsPay, "1.0", biz, "")
}

// FastpayQueryReq 快捷支付订单查询(fastPay.query v1.1)。mch_order_no 与 jp_order_no 二选一(后者优先)。
type FastpayQueryReq struct {
	OrderNo    string // mch_order_no 商户原交易订单号
	OrgReqTime string // org_mch_req_time 原交易下单时间
	JpOrderNo  string // jp_order_no 汇聚平台流水号(可空)
}

// Query 快捷支付订单查询(直接/协议共用)。
func (c *FastpayClient) Query(req FastpayQueryReq) (*FastpayResp, error) {
	if ValidateFastpayQuery(req) != nil {
		return nil, ErrInput
	}
	biz := map[string]interface{}{
		"org_mch_req_time": req.OrgReqTime,
	}
	putIf(biz, "mch_order_no", req.OrderNo)
	putIf(biz, "jp_order_no", req.JpOrderNo)
	return c.DoRequest(fastpayPathQuery, MethodFastpayQuery, "1.1", biz, "")
}

// FastpayRefundReq 快捷支付退款(fastPay.refund)。
type FastpayRefundReq struct {
	RefundOrderNo string // refund_order_no 商户退款订单号(全平台唯一,≤30)
	RefundAmount  string // refund_amount 元,两位小数,≤原订单金额
	RefundReason  string // refund_reason(可空 ≤60)
	OrgOrderNo    string // org_mch_order_no 原支付订单号
	OrgReqTime    string // org_mch_req_time 原支付下单时间
	CallbackURL   string // callback_url 退款异步通知
	FundsAccount  string // funds_account 退款资金账户 SETTLED/ADVANCE(可空)
}

// Refund 快捷支付退款(直接/协议共用)。
func (c *FastpayClient) Refund(req FastpayRefundReq) (*FastpayResp, error) {
	return c.refund(MethodFastpayRefund, req)
}

func (c *FastpayClient) refund(method string, req FastpayRefundReq) (*FastpayResp, error) {
	biz := map[string]interface{}{
		"refund_order_no":  req.RefundOrderNo,
		"refund_amount":    req.RefundAmount,
		"org_mch_order_no": req.OrgOrderNo,
		"org_mch_req_time": req.OrgReqTime,
		"callback_url":     req.CallbackURL,
	}
	putIf(biz, "refund_reason", req.RefundReason)
	putIf(biz, "funds_account", req.FundsAccount)
	return c.DoRequest(fastpayPathRefund, method, "1.0", biz, "")
}

// QueryFastpayRefund queries the original merchant refund request (§4.12, V1.6).
func (c *FastpayClient) QueryFastpayRefund(refundOrderNo string) (*FastpayResp, error) {
	return c.DoRequest(fastpayPathRefund, MethodFastpayRefundQuery, "1.0", map[string]any{"refund_order_no": refundOrderNo}, "")
}
