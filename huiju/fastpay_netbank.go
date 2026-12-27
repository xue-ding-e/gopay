package huiju

// ============================================================================
// 汇聚「网银支付」(api.joinpay.com/netpay,跳转网银页,不收卡)。对照官方 PDF 网银支付_API §4。
//   ① NetbankPrePayParams(网银预下单 netPay.prePay):返回【已加签参数 + 网关URL】,由前端【表单提交】到 /netpay,
//      汇聚校验通过后【直接跳转到银行网银页】(成功=重定向、非 JSON),故后端只构造参数、不 server-to-server。
//   ② NetbankQuery(订单查询 netPay.query):server-to-server JSON。
// ============================================================================

const (
	fastpayPathNetpay = "/netpay"

	MethodNetbankPrePay = "netPay.prePay"
	MethodNetbankQuery  = "netPay.query"
)

// NetbankPrePayReq 网银预下单请求(无敏感字段、不收卡)。
type NetbankPrePayReq struct {
	OrderNo       string // mch_order_no 商户订单号
	ReqTime       string // mch_req_time yyyy-MM-dd HH:mm:ss
	Amount        string // order_amount 元,两位小数
	PayWayCode    string // pay_way_code 银行编码(NET_B2C 个人网银 / NET_B2B 企业网银 / 具体银行码见附录7.4)
	CallbackURL   string // callback_url 后台异步通知
	OrderDesc     string // order_desc 商品描述 ≤60
	PageURL       string // page_url 支付完成页面跳转地址
	CallbackParam string // 透传(可空)
}

// NetbankPrePayResult 网银预下单的前端提交物:把 Params 以 POST 表单提交到 GatewayURL,浏览器即跳转银行网银页。
type NetbankPrePayResult struct {
	GatewayURL string            // https://api.joinpay.com/netpay
	Params     map[string]string // method/version/data/rand_str/sign_type/mch_no/sign
}

// NetbankPrePayParams 构造网银预下单的【已加签表单参数】(不发请求)。前端据此自动提交表单 → 跳转银行网银页。
func (c *FastpayClient) NetbankPrePayParams(req NetbankPrePayReq) (*NetbankPrePayResult, error) {
	biz := map[string]interface{}{
		"mch_order_no": req.OrderNo,
		"mch_req_time": req.ReqTime,
		"order_amount": req.Amount,
		"pay_way_code": req.PayWayCode,
		"callback_url": req.CallbackURL,
		"order_desc":   req.OrderDesc,
		"page_url":     req.PageURL,
	}
	putIf(biz, "callback_param", req.CallbackParam)
	if err := c.ready(c.context(), fastpayPathNetpay); err != nil {
		return nil, err
	}
	if err := validateProduct(MethodNetbankPrePay, biz, nil); err != nil {
		return nil, err
	}
	params, err := c.keyService().SealFastpay(c.context(), MethodNetbankPrePay, "1.0", biz, nil)
	if err != nil {
		return nil, err
	}
	return &NetbankPrePayResult{GatewayURL: c.baseURL + fastpayPathNetpay, Params: params}, nil
}

// NetbankQueryReq 网银订单查询。
type NetbankQueryReq struct {
	OrderNo    string // mch_order_no
	OrgReqTime string // org_mch_req_time 原交易下单时间
	JpOrderNo  string // jp_order_no(可空)
}

// NetbankQuery 网银订单查询(server-to-server)。
func (c *FastpayClient) NetbankQuery(req NetbankQueryReq) (*FastpayResp, error) {
	if (req.OrderNo == "" && req.JpOrderNo == "") || req.OrgReqTime == "" {
		return nil, ErrInput
	}
	biz := map[string]interface{}{
		"mch_order_no":     req.OrderNo,
		"org_mch_req_time": req.OrgReqTime,
	}
	putIf(biz, "jp_order_no", req.JpOrderNo)
	return c.DoRequest(fastpayPathQuery, MethodNetbankQuery, "1.0", biz, "")
}
