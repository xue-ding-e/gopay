package huiju

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var (
	kSuccess = []byte("success")
)

type JoinClient struct {
	MerchantNo string
	apiKey     string
	aggregate  AggregateSecurity
	isProd     bool
	BaseURL    string // 可选：覆盖默认基地址，实现环境切换
	logger     Logger
	requestCtx context.Context
	httpClient *http.Client
}

// Logger is configured before concurrent use and receives only safe metadata.
type Logger interface {
	Printf(format string, args ...any)
}

// SetLogger sets an optional logger before the client starts serving requests.
func (c *JoinClient) SetLogger(logger Logger) { c.logger = logger }

// SetHTTPClient configures transport before concurrent use.
func (c *JoinClient) SetHTTPClient(client *http.Client) {
	if c != nil && client != nil {
		c.httpClient = client
	}
}

// WithHTTPClient returns a request-client copy using the supplied HTTP policy.
// The parent client remains unchanged, which is useful when different product
// families use different egress or timeout policies.
func (c *JoinClient) WithHTTPClient(client *http.Client) (*JoinClient, error) {
	if c == nil || client == nil {
		return nil, errors.New("汇聚HTTP客户端配置为空")
	}
	copyClient := *c
	copyClient.httpClient = client
	return &copyClient, nil
}

// WithContext returns a request-scoped copy; it never changes the shared client.
func (c *JoinClient) WithContext(ctx context.Context) *JoinClient {
	if c == nil {
		return nil
	}
	copyClient := *c
	copyClient.requestCtx = ctx
	return &copyClient
}

func (c *JoinClient) context() context.Context {
	if c != nil && c.requestCtx != nil {
		return c.requestCtx
	}
	return context.Background()
}

func (c *JoinClient) logf(format string, args ...any) {
	if c.logger != nil {
		c.logger.Printf(format, args...)
	}
}

// 为了兼容性，保留小写类型
type joinClient = JoinClient

/*
*
初始化汇聚客户端
MerchantNo	汇聚商户编号
*/
func New(MerchantNo string, Apikey string, isProd bool) (client *joinClient) {
	client = new(joinClient)
	client.MerchantNo = MerchantNo
	client.apiKey = Apikey
	client.isProd = isProd
	if Apikey != "" {
		client.aggregate = md5Security{key: Apikey}
	}
	return client
}

// NewClient is the idiomatic constructor. New is kept for compatibility with
// the original private SDK and deliberately retains its no-error signature.
func NewClient(merchantNo, apiKey string, isProd bool) (*JoinClient, error) {
	if strings.TrimSpace(merchantNo) == "" {
		return nil, errors.New("汇聚商户号不能为空")
	}
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("汇聚商户密钥不能为空")
	}
	if strings.TrimSpace(apiKey) != apiKey || strings.TrimSpace(merchantNo) != merchantNo {
		return nil, ErrInput
	}
	return New(merchantNo, apiKey, isProd), nil
}

/*
*
汇聚统一下单
*/
func (this *joinClient) UniPayApi(body BodyMap) (joinRsp *UniPayApiResponse, err error) {
	body.Set("p0_Version", "2.6")
	body.Set("p1_MerchantNo", this.MerchantNo)

	// 去除空格
	for k := range body {
		v := strings.Join(strings.Fields(body.Get(k)), "")
		body.Set(k, v)
	}

	// 按 API 文档固定顺序计算签名（聚合支付签名规则: menuId=56）
	hmacSign := buildUniPayReqSign(body, this.apiKey)
	body.Set("hmac", hmacSign)

	// 不记录签名串、密钥或支付参数。

	tlsConfig := new(tls.Config)

	bytes, err := this.postForm(this.url(joinURL_UniPayApi), body, tlsConfig)
	if err != nil {
		return nil, err
	}

	joinRsp = new(UniPayApiResponse)
	err = json.Unmarshal(bytes, joinRsp)
	if err != nil {
		return nil, err
	}
	return joinRsp, nil
}

/*
*
汇聚退款
*/
func (this *joinClient) Refund(body BodyMap) (joinRsp *RefundResponse, err error) {
	var bytes []byte

	tlsConfig := new(tls.Config)

	bytes, err = this.doJoin(body, this.url(joinURL_Refund), tlsConfig)
	if err != nil {
		return nil, err
	}
	joinRsp = new(RefundResponse)
	err = json.Unmarshal(bytes, joinRsp)
	if err != nil {
		return nil, err
	}
	return joinRsp, nil
}

// 向微信发送请求 ok
func (this *joinClient) doJoin(body BodyMap, reqURL string, tlsConfig ...*tls.Config) (bytes []byte, err error) {
	var sign string
	body.Set("p1_MerchantNo", this.MerchantNo)
	//TODO:去除空格(还有特殊字符串)等问题在上层或其他地方统一处理
	for k := range body {
		v := strings.Join(strings.Fields(body.Get(k)), "")
		body.Set(k, v)
	}
	sign = getLocalSign(this.apiKey, SignType_MD5, body)
	body.Set("hmac", sign)

	// 使用表单方式发送（application/x-www-form-urlencoded）
	values := url.Values{}
	for k := range body {
		values.Set(k, body.Get(k))
	}

	return this.send(reqURL, "application/x-www-form-urlencoded", []byte(values.Encode()))
}

// 支付通知的签名验证和参数签名后的Sign
//
//	apiKey：API秘钥值
//	signType：签名类型 MD5 或 HMAC-SHA256（默认请填写 MD5）
//	notifyRsp：利用 gopay.ParseNotifyResult() 得到的结构体
//	返回参数ok：是否验证通过
//	返回参数sign：根据参数计算的sign值，非微信返回参数中的Sign
func VerifyPayResultSign(apiKey string, signType string, notifyRsp *JoinNotifyRequest) (ok bool, sign string) {

	body := make(BodyMap)
	body.Set("r1_MerchantNo", notifyRsp.R1MerchantNo)
	body.Set("r2_OrderNo", notifyRsp.R2OrderNo)
	body.Set("r3_Amount", notifyRsp.R3Amount)
	body.Set("r4_Cur", notifyRsp.R4Cur)
	body.Set("r5_Mp", notifyRsp.R5Mp)
	body.Set("r6_Status", notifyRsp.R6Status)
	body.Set("r7_TrxNo", notifyRsp.R7TrxNo)
	body.Set("r8_BankOrderNo", notifyRsp.R8BankOrderNo)
	body.Set("r9_BankTrxNo", notifyRsp.R9BankTrxNo)
	body.Set("ra_PayTime", notifyRsp.RaPayTime)
	body.Set("rb_DealTime", notifyRsp.RbDealTime)
	body.Set("rc_BankCode", notifyRsp.RcBankCode)

	//newBody := make(BodyMap)
	//for k, v := range body {
	//	vStr := convert2String(v)
	//	if vStr != "" && vStr != "0" {
	//		newBody.Set(k, v)
	//	}
	//}

	signStr := SortJoinSignParams(apiKey, body)
	var hashSign []byte
	if signType == SignType_MD5 {
		hash := md5.New()
		hash.Write([]byte(signStr))
		hashSign = hash.Sum(nil)
	} else {
		hash := hmac.New(sha256.New, []byte(apiKey))
		hash.Write([]byte(signStr))
		hashSign = hash.Sum(nil)
	}
	sign = strings.ToUpper(hex.EncodeToString(hashSign))
	ok = strings.EqualFold(sign, notifyRsp.Hmac)
	return
}

// 解析微信支付异步通知的参数
//
//	req：*http.Request
//	返回参数notifyReq：Notify请求的参数
//	返回参数err：错误信息
func ParseJoinNotifyResult(req *http.Request) (notifyReq *JoinNotifyRequest, err error) {
	notifyReq = new(JoinNotifyRequest)
	err = req.ParseForm()
	notifyReq.R1MerchantNo = req.Form.Get("r1_MerchantNo")
	notifyReq.R2OrderNo = req.Form.Get("r2_OrderNo")
	notifyReq.R3Amount = req.Form.Get("r3_Amount")
	notifyReq.R4Cur = req.Form.Get("r4_Cur")
	notifyReq.R5Mp = req.Form.Get("r5_Mp")
	notifyReq.R6Status = req.Form.Get("r6_Status")
	notifyReq.R7TrxNo = req.Form.Get("r7_TrxNo")
	notifyReq.R8BankOrderNo = req.Form.Get("r8_BankOrderNo")
	notifyReq.R9BankTrxNo = req.Form.Get("r9_BankTrxNo")
	notifyReq.RaPayTime, _ = url.QueryUnescape(req.Form.Get("ra_PayTime"))
	notifyReq.RbDealTime, _ = url.QueryUnescape(req.Form.Get("rb_DealTime"))
	notifyReq.RcBankCode = req.Form.Get("rc_BankCode")
	notifyReq.Hmac = req.Form.Get("hmac")
	//logging.Info(m.Get("ra_PayTime")+ m.Get("rb_DealTime"))
	if err != nil {
		return nil, err
	}
	return
}

func AckNotification(w http.ResponseWriter) {
	w.WriteHeader(http.StatusOK)
	w.Write(kSuccess)
}

// ===== 新增：通用发送助手 =====
func (this *joinClient) postJSON(reqURL string, body BodyMap, tlsConfig ...*tls.Config) (bytes []byte, err error) {
	bm, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	return this.send(reqURL, "application/json", bm)
}

func jsonEscape(s string) string {
	return strings.ReplaceAll(s, "\"", "\\\"")
}

func buildSinglePayJSONOrdered(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString("{")
	// required
	sb.WriteString("\"userNo\":\"")
	sb.WriteString(jsonEscape(params.Get("userNo")))
	sb.WriteString("\",")
	if v := params.Get("tradeMerchantNo"); v != "" {
		sb.WriteString("\"tradeMerchantNo\":\"")
		sb.WriteString(jsonEscape(v))
		sb.WriteString("\",")
	}
	sb.WriteString("\"productCode\":\"")
	sb.WriteString(jsonEscape(params.Get("productCode")))
	sb.WriteString("\",")
	sb.WriteString("\"requestTime\":\"")
	sb.WriteString(jsonEscape(params.Get("requestTime")))
	sb.WriteString("\",")
	sb.WriteString("\"merchantOrderNo\":\"")
	sb.WriteString(jsonEscape(params.Get("merchantOrderNo")))
	sb.WriteString("\",")
	sb.WriteString("\"receiverAccountNoEnc\":\"")
	sb.WriteString(jsonEscape(params.Get("receiverAccountNoEnc")))
	sb.WriteString("\",")
	sb.WriteString("\"receiverNameEnc\":\"")
	sb.WriteString(jsonEscape(params.Get("receiverNameEnc")))
	sb.WriteString("\",")
	sb.WriteString("\"receiverAccountType\":\"")
	sb.WriteString(jsonEscape(params.Get("receiverAccountType")))
	sb.WriteString("\",")
	if v := params.Get("receiverBankChannelNo"); v != "" {
		sb.WriteString("\"receiverBankChannelNo\":\"")
		sb.WriteString(jsonEscape(v))
		sb.WriteString("\",")
	}
	sb.WriteString("\"paidAmount\":\"")
	sb.WriteString(jsonEscape(params.Get("paidAmount")))
	sb.WriteString("\",")
	sb.WriteString("\"currency\":\"")
	sb.WriteString(jsonEscape(params.Get("currency")))
	sb.WriteString("\",")
	sb.WriteString("\"isChecked\":\"")
	sb.WriteString(jsonEscape(params.Get("isChecked")))
	sb.WriteString("\",")
	sb.WriteString("\"paidDesc\":\"")
	sb.WriteString(jsonEscape(params.Get("paidDesc")))
	sb.WriteString("\",")
	sb.WriteString("\"paidUse\":\"")
	sb.WriteString(jsonEscape(params.Get("paidUse")))
	sb.WriteString("\",")
	if v := params.Get("callbackUrl"); v != "" {
		sb.WriteString("\"callbackUrl\":\"")
		sb.WriteString(jsonEscape(v))
		sb.WriteString("\",")
	}
	if v := params.Get("firstProductCode"); v != "" {
		sb.WriteString("\"firstProductCode\":\"")
		sb.WriteString(jsonEscape(v))
		sb.WriteString("\",")
	}
	sb.WriteString("\"hmac\":\"")
	sb.WriteString(jsonEscape(params.Get("hmac")))
	sb.WriteString("\"")
	sb.WriteString("}")
	return sb.String()
}

func (this *joinClient) postForm(reqURL string, body BodyMap, tlsConfig ...*tls.Config) (bytes []byte, err error) {
	values := url.Values{}
	for k := range body {
		values.Set(k, body.Get(k))
	}
	return this.send(reqURL, "application/x-www-form-urlencoded", []byte(values.Encode()))
}

// ===== 新增：MD5签名辅助（大写） =====
func md5Upper(s string) string {
	sum := md5.Sum([]byte(s))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

// ===== 新代付与查询方法 =====
// 新代付-单笔代付
func (this *joinClient) SinglePay(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("requestTime") == "" {
		body.Set("requestTime", time.Now().Format(TimeLayout))
	}
	body = PruneEmpty(body)
	req := BuildSinglePayReq(body, this.MerchantNo)
	reqSign := req.SignString()
	sendBody := req.ToBodyMap()
	sendBody.Set("hmac", md5Upper(reqSign+this.apiKey))
	// 仅记录关联单号与状态码，不记录签名、密钥、银行卡号或响应原文。
	this.logf("huiju singlepay requestID=%s", body.Get("merchantOrderNo"))
	tlsConfig := new(tls.Config)
	resp, err := this.postJSON(this.url(joinURL_SinglePay), sendBody, tlsConfig)
	if err == nil {
		var parsed struct {
			StatusCode int `json:"statusCode"`
		}
		_ = json.Unmarshal(resp, &parsed)
		this.logf("huiju singlepay requestID=%s statusCode=%d", body.Get("merchantOrderNo"), parsed.StatusCode)
	}
	return resp, err
}

// 新代付-单笔查询
func (this *joinClient) SinglePayQuery(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	body = PruneEmpty(body)
	req := BuildSinglePayQueryReq(body, this.MerchantNo)
	reqSign := req.SignString()
	sendBody := req.ToBodyMap()
	sendBody.Set("hmac", md5Upper(reqSign+this.apiKey))
	tlsConfig := new(tls.Config)
	return this.postJSON(this.url(joinURL_SinglePayQuery), sendBody, tlsConfig)
}

// 新代付-批量代付
func (this *joinClient) BatchPay(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("userNo") == "" {
		body.Set("userNo", this.MerchantNo)
	}
	// 自动生成请求时间
	if body.Get("requestTime") == "" {
		body.Set("requestTime", time.Now().Format(TimeLayout))
	}
	body = PruneEmpty(body)
	reqSign := buildBatchPayReqSign(body)
	body.Set("hmac", md5Upper(reqSign+this.apiKey))
	tlsConfig := new(tls.Config)
	return this.postJSON(this.url(joinURL_BatchPay), body, tlsConfig)
}

// 新代付-批量查询
func (this *joinClient) BatchPayQuery(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("userNo") == "" {
		body.Set("userNo", this.MerchantNo)
	}
	body = PruneEmpty(body)
	reqSign := buildBatchPayQueryReqSign(body)
	body.Set("hmac", md5Upper(reqSign+this.apiKey))
	tlsConfig := new(tls.Config)
	return this.postJSON(this.url(joinURL_BatchPayQuery), body, tlsConfig)
}

// 可取余额查询
func (this *joinClient) AccountBalanceQuery(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("userNo") == "" {
		body.Set("userNo", this.MerchantNo)
	}
	body = PruneEmpty(body)
	reqSign := buildAccountBalanceReqSign(body)
	body.Set("hmac", md5Upper(reqSign+this.apiKey))
	tlsConfig := new(tls.Config)
	return this.postJSON(this.url(joinURL_AccountBalanceQuery), body, tlsConfig)
}

// 可垫资查询
func (this *joinClient) AdvanceQuery(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("userNo") == "" {
		body.Set("userNo", this.MerchantNo)
	}
	body = PruneEmpty(body)
	reqSign := buildAdvanceReqSign(body)
	body.Set("hmac", md5Upper(reqSign+this.apiKey))
	tlsConfig := new(tls.Config)
	return this.postJSON(this.url(joinURL_AdvanceQuery), body, tlsConfig)
}

// 旧接口-网银支付入口
func (this *joinClient) OnlinePay(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("p1_MerchantNo") == "" {
		body.Set("p1_MerchantNo", this.MerchantNo)
	}
	// 使用固定顺序签名串拼接（严格按Java官方模板）
	signStr := buildOnlinePayReqSign(body, this.apiKey)
	body.Set("hmac", md5Upper(signStr))
	tlsConfig := new(tls.Config)
	return this.postForm(this.url(joinURL_OnlinePay), body, tlsConfig)
}

// 旧接口-聚合订单查询
func (this *joinClient) QueryOrder(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("p1_MerchantNo") == "" {
		body.Set("p1_MerchantNo", this.MerchantNo)
	}
	// 使用固定顺序签名串拼接（严格按Java官方模板）
	signStr := buildQueryOrderReqSign(body, this.apiKey)
	body.Set("hmac", md5Upper(signStr))
	tlsConfig := new(tls.Config)
	return this.postForm(this.url(joinURL_QueryOrder), body, tlsConfig)
}

// 旧接口-退款查询
func (this *joinClient) QueryRefund(body BodyMap) (bytes []byte, err error) {
	if body == nil {
		body = make(BodyMap)
	}
	if body.Get("p1_MerchantNo") == "" {
		body.Set("p1_MerchantNo", this.MerchantNo)
	}
	// 使用固定顺序签名串拼接（严格按Java官方模板）
	signStr := buildQueryRefundReqSign(body, this.apiKey)
	body.Set("hmac", md5Upper(signStr))
	tlsConfig := new(tls.Config)
	return this.postForm(this.url(joinURL_QueryRefund), body, tlsConfig)
}

// ===== 各接口请求签名串构造（严格按Java官方模板顺序） =====

// buildUniPayReqSignString 构建 UniPay 请求签名串（不含 apiKey）。
func buildUniPayReqSignString(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("p0_Version"))
	sb.WriteString(params.Get("p1_MerchantNo"))
	sb.WriteString(params.Get("p2_OrderNo"))
	sb.WriteString(params.Get("p3_Amount"))
	sb.WriteString(params.Get("p4_Cur"))
	sb.WriteString(params.Get("p5_ProductName"))
	sb.WriteString(params.Get("p6_ProductDesc"))
	sb.WriteString(params.Get("p7_Mp"))
	sb.WriteString(params.Get("p8_ReturnUrl"))
	sb.WriteString(params.Get("p9_NotifyUrl"))
	sb.WriteString(params.Get("q1_FrpCode"))
	sb.WriteString(params.Get("q2_MerchantBankCode"))
	sb.WriteString(params.Get("q4_IsShowPic"))
	sb.WriteString(params.Get("q5_OpenId"))
	sb.WriteString(params.Get("q6_AuthCode"))
	sb.WriteString(params.Get("q7_AppId"))
	sb.WriteString(params.Get("q8_TerminalNo"))
	sb.WriteString(params.Get("q9_TransactionModel"))
	sb.WriteString(params.Get("qa_TradeMerchantNo"))
	sb.WriteString(params.Get("qb_buyerId"))
	sb.WriteString(params.Get("qh_HbFqNum"))
	sb.WriteString(params.Get("qi_FqSellerPercen"))
	sb.WriteString(params.Get("qj_DJPlan"))
	sb.WriteString(params.Get("qk_DisablePayModel"))
	sb.WriteString(params.Get("ql_TerminalIp"))
	sb.WriteString(params.Get("qm_ContractId"))
	sb.WriteString(params.Get("qn_SpecialInfo"))
	return sb.String()
}

// buildUniPayReqSign 构建 UniPay 请求签名（按聚合支付 API 文档 menuId=62 + menuId=56 签名顺序）
func buildUniPayReqSign(params BodyMap, apiKey string) string {
	signStr := buildUniPayReqSignString(params) + apiKey
	return md5Upper(signStr)
}

// OnlinePay 请求签名串构造（按Java官方模板CreateLinkStringByGet1字典序）
func buildOnlinePayReqSign(params BodyMap, apiKey string) string {
	return SortJoinSignParams(apiKey, params)
}

// QueryOrder 请求签名串构造（按Java官方模板CreateLinkStringByGet1字典序）
func buildQueryOrderReqSign(params BodyMap, apiKey string) string {
	return SortJoinSignParams(apiKey, params)
}

// QueryRefund 请求签名串构造（按Java官方模板CreateLinkStringByGet1字典序）
func buildQueryRefundReqSign(params BodyMap, apiKey string) string {
	return SortJoinSignParams(apiKey, params)
}

func buildSinglePayReqSign(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("userNo"))
	if val := params.Get("tradeMerchantNo"); val != "" {
		sb.WriteString(val)
	}
	sb.WriteString(params.Get("productCode"))
	sb.WriteString(params.Get("requestTime"))
	sb.WriteString(params.Get("merchantOrderNo"))
	sb.WriteString(params.Get("receiverAccountNoEnc"))
	sb.WriteString(params.Get("receiverNameEnc"))
	sb.WriteString(params.Get("receiverAccountType"))
	if val := params.Get("receiverBankChannelNo"); val != "" {
		sb.WriteString(val)
	}
	sb.WriteString(params.Get("paidAmount"))
	sb.WriteString(params.Get("currency"))
	sb.WriteString(params.Get("isChecked"))
	sb.WriteString(params.Get("paidDesc"))
	sb.WriteString(params.Get("paidUse"))
	if val := params.Get("callbackUrl"); val != "" {
		sb.WriteString(val)
	}
	if val := params.Get("firstProductCode"); val != "" {
		sb.WriteString(val)
	}
	return sb.String()
}

func buildSinglePayQueryReqSign(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("userNo"))
	sb.WriteString(params.Get("merchantOrderNo"))
	return sb.String()
}

func buildBatchPayReqSign(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("userNo"))
	//sb.WriteString(params.Get("productCode"))
	sb.WriteString(params.Get("merchantBatchNo"))
	sb.WriteString(params.Get("requestCount"))
	sb.WriteString(params.Get("requestAmount"))
	sb.WriteString(params.Get("requestTime"))
	sb.WriteString(params.Get("callbackUrl"))
	sb.WriteString(params.Get("firstProductCode"))
	sb.WriteString(buildBatchDetailsSign(params))
	return sb.String()
}

func buildBatchDetailsSign(params BodyMap) string {
	detailsRaw, ok := params["details"]
	if !ok || detailsRaw == nil {
		return ""
	}
	var sb strings.Builder
	switch vv := detailsRaw.(type) {
	case []map[string]interface{}:
		for _, m := range vv {
			d := BodyMap(m)
			sb.WriteString(d.Get("userNo"))
			sb.WriteString(d.Get("merchantOrderNo"))
			sb.WriteString(d.Get("receiverAccountNoEnc"))
			sb.WriteString(d.Get("receiverNameEnc"))
			sb.WriteString(d.Get("receiverAccountType"))
			if val := d.Get("receiverBankChannelNo"); val != "" {
				sb.WriteString(val)
			}
			sb.WriteString(d.Get("paidAmount"))
			sb.WriteString(d.Get("currency"))
			sb.WriteString(d.Get("isChecked"))
			sb.WriteString(d.Get("paidDesc"))
			sb.WriteString(d.Get("paidUse"))
		}
	case []interface{}:
		for _, it := range vv {
			m, ok := it.(map[string]interface{})
			if !ok {
				continue
			}
			d := BodyMap(m)
			sb.WriteString(d.Get("userNo"))
			sb.WriteString(d.Get("merchantOrderNo"))
			sb.WriteString(d.Get("receiverAccountNoEnc"))
			sb.WriteString(d.Get("receiverNameEnc"))
			sb.WriteString(d.Get("receiverAccountType"))
			if val := d.Get("receiverBankChannelNo"); val != "" {
				sb.WriteString(val)
			}
			sb.WriteString(d.Get("paidAmount"))
			sb.WriteString(d.Get("currency"))
			sb.WriteString(d.Get("isChecked"))
			sb.WriteString(d.Get("paidDesc"))
			sb.WriteString(d.Get("paidUse"))
		}
	}
	return sb.String()
}

func buildBatchPayQueryReqSign(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("userNo"))
	sb.WriteString(params.Get("merchantBatchNo"))
	return sb.String()
}

func buildAccountBalanceReqSign(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("userNo"))
	return sb.String()
}

func buildAdvanceReqSign(params BodyMap) string {
	var sb strings.Builder
	sb.WriteString(params.Get("userNo"))
	return sb.String()
}

// format 辅助函数：将nil转为空字符串
func format(obj interface{}) string {
	if obj == nil {
		return ""
	}
	return fmt.Sprintf("%v", obj)
}

// Example: verify helpers for payment responses
func (this *joinClient) VerifyPaymentResponse(respBytes []byte, respType string) (bool, string, error) {
	switch respType {
	case "single":
		return VerifySinglePay(respBytes, this.apiKey)
	case "single_query":
		return VerifySinglePayQuery(respBytes, this.apiKey)
	case "batch":
		return VerifyBatchPay(respBytes, this.apiKey)
	case "batch_query":
		return VerifyBatchPayQuery(respBytes, this.apiKey)
	case "account":
		return VerifyAccountBalance(respBytes, this.apiKey)
	case "advance":
		return VerifyAdvance(respBytes, this.apiKey)
	default:
		return false, "", fmt.Errorf("unknown respType: %s", respType)
	}
}

// 设置自定义基地址（例如沙箱/UAT）
func (this *joinClient) SetBaseURL(base string) { this.BaseURL = base }

// 计算最终URL：若设置了 BaseURL，则替换默认前缀
func (this *joinClient) url(u string) string {
	if this.BaseURL != "" {
		return strings.Replace(u, wx_base_url, strings.TrimRight(this.BaseURL, "/")+"/", 1)
	}
	return u
}

// HTTP Handler 封装：通知解析 + 验签 + 业务处理
// 使用示例：
// http.HandleFunc("/joinpay/notify", client.NotifyHandler(SignType_MD5, func(n *JoinNotifyRequest) error { /* 处理业务 */ return nil }))
func (this *joinClient) NotifyHandler(signType string, onOK func(*JoinNotifyRequest) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if this == nil || this.apiKey == "" || onOK == nil {
			http.Error(w, "fail", http.StatusServiceUnavailable)
			return
		}
		notify, err := ParseJoinNotifyResult(r)
		if err != nil {
			http.Error(w, "fail", http.StatusBadRequest)
			return
		}
		ok, _ := VerifyPayResultSign(this.apiKey, signType, notify)
		if !ok || notify.R1MerchantNo != this.MerchantNo || notify.R2OrderNo == "" {
			http.Error(w, "invalid signature", http.StatusBadRequest)
			return
		}
		if onOK != nil {
			if err := onOK(notify); err != nil {
				http.Error(w, "fail", http.StatusInternalServerError)
				return
			}
		}
		AckNotification(w)
	}
}
