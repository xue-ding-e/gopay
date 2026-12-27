// Package yeepay 易宝开放平台(YOP)客户端封装。
//
// 底层用官方 github.com/yop-platform/yop-go-sdk v4(请求签名 yop-auth-v3/响应验签/平台公钥内置)。
// 本包只做三件事:
//  1. 组装 YopRequest(注入 AppKey/商户私钥/可选平台公钥与网关覆盖),收敛 SDK 细节
//  2. 解密异步通知数字信封(SDK DecryptCallback:RSA解AES密钥→AES解明文→平台公钥验签)
//  3. 统一结果解析:YOP 网关层错误(YopServiceError)与各产品的业务 result.code 两层判定
//
// 协议依据:易宝 YOP RSA 签名协议与 RSA 结果通知协议。
package yeepay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/yop-platform/yop-go-sdk/yop/client"
	yopConst "github.com/yop-platform/yop-go-sdk/yop/constants"
	"github.com/yop-platform/yop-go-sdk/yop/request"
	"github.com/yop-platform/yop-go-sdk/yop/response"
	"github.com/yop-platform/yop-go-sdk/yop/utils"
)

// YeepaySuccessCode YOP 业务层成功返回码(收银台统一下单;用于渠道层成功响应的 Code 标注)。
const YeepaySuccessCode = "00000"

// yeepaySuccessCodes 各接口文档化的业务成功码——不同产品线码表不同(原始文档实锤,勿凭感觉写死):
//   - 收银台统一下单:「00000 请求成功」(收银台统一下单.md 业务错误码表首行,5位)
//   - 交易查询/申请退款/查询退款:「OPR00000 成功/受理成功」(各接口文档返回码字段,12位)
//
// 2026-09-06 生产实锤:此前写死"00000000"(8个0),收银台实际返回 code=00000(5个0) message=成功
// 被误判业务失败 → 易宝充值永远发起不了。
var yeepaySuccessCodes = map[string]bool{"00000": true, "OPR00000": true}

// ProductNotOpenedCode 收银台产品未开通，仅表示本次请求的产品不可用。
const ProductNotOpenedCode = "00012"

// BusinessError 保留易宝业务码，供调用方区分产品拒绝与通道故障。
// Error 文案保持原样；经 fmt.Errorf 的 %w 包装后仍可用 errors.As 识别。
type BusinessError struct {
	Code    string
	Message string
}

func (e *BusinessError) Error() string {
	return fmt.Sprintf("易宝业务失败: code=%s message=%s", e.Code, e.Message)
}

// Client 易宝渠道客户端，绑定一个商户身份；由调用方构建与管理。
// 无连接态,全部字段初始化后只读,并发安全。
type Client struct {
	AppKey            string // 应用标识,如 app_FIXTURE_MERCHANT
	MerchantNo        string // 收款商户编号,如 FIXTURE_MERCHANT
	ParentMerchantNo  string // 发起方商编;空则回退 MerchantNo(标准商户两者一致)
	IsvPrivateKey     string // 商户 RSA 私钥 PEM 内容(PKCS#8)
	PlatformPublicKey string // 易宝平台公钥内容;空则用 SDK 内置官方平台公钥
	ServerRoot        string // 网关覆盖(联调沙箱用);空=官方生产网关 https://openapi.yeepay.com/yop-center
	httpClient        *http.Client
}

// NewClient 构建 yeepay 客户端。appKey/merchantNo/私钥为空时返回错误(初始化期已校验,双保险)。
func NewClient(appKey, merchantNo, parentMerchantNo, isvPrivateKey, platformPublicKey, serverRoot string) (*Client, error) {
	if strings.TrimSpace(appKey) == "" {
		return nil, errors.New("易宝 appKey 不能为空")
	}
	if strings.TrimSpace(merchantNo) == "" {
		return nil, errors.New("易宝商户编号不能为空")
	}
	if strings.TrimSpace(isvPrivateKey) == "" {
		return nil, errors.New("易宝商户私钥不能为空")
	}
	if strings.TrimSpace(parentMerchantNo) == "" {
		parentMerchantNo = merchantNo
	}
	return &Client{
		AppKey:            strings.TrimSpace(appKey),
		MerchantNo:        strings.TrimSpace(merchantNo),
		ParentMerchantNo:  strings.TrimSpace(parentMerchantNo),
		IsvPrivateKey:     normalizeIsvPrivateKey(isvPrivateKey),
		PlatformPublicKey: strings.TrimSpace(platformPublicKey),
		ServerRoot:        strings.TrimSpace(serverRoot),
	}, nil
}

// SetHttpClient installs the HTTP policy used by subsequent YOP requests.
// The client is cloned per request before the caller context is attached, so
// this method does not permit a request to mutate a shared transport. Configure
// the client before concurrent use.
func (c *Client) SetHttpClient(httpClient *http.Client) *Client {
	if c != nil && httpClient != nil {
		c.httpClient = httpClient
	}
	return c
}

// WithHttpClient returns a request-client copy using the supplied HTTP policy.
// It is useful when one merchant has separate network paths for different
// products. The parent client is left unchanged.
func (c *Client) WithHttpClient(httpClient *http.Client) (*Client, error) {
	if c == nil || httpClient == nil {
		return nil, errors.New("易宝HTTP客户端配置为空")
	}
	copyClient := *c
	copyClient.httpClient = httpClient
	return &copyClient, nil
}

// normalizeIsvPrivateKey 兼容私钥两种输入形态:完整 PEM(带 BEGIN/END 头)或裸 base64(商户后台
// 复制的原始文本)。统一剥离头尾只留 base64 体——SDK FormatPemKey 会无条件按「裸 base64」重包
// PEM 头(每 64 字符断行),输入带 PEM 头会生成双层头导致 pem.Decode 得 nil,报「私钥信息错误！」
// (2026-09-06 本地 paycheck 实锤:同一线上一把私钥,文件形态带 PEM 头即全量下单失败)。
func normalizeIsvPrivateKey(raw string) string {
	var b strings.Builder
	for _, line := range strings.Split(strings.TrimSpace(raw), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "-----BEGIN") || strings.HasPrefix(t, "-----END") {
			continue
		}
		b.WriteString(t)
	}
	return b.String()
}

// buildRequest 组装 YopRequest(每次请求新建,SDK 无连接态)。
// PlatformPublicKey 留空时 SDK initRequest 自动落内置官方平台公钥(request.YOP_PLATFORM_PUBLIC_KEY)。
func (c *Client) buildRequest(method, apiUri string) *request.YopRequest {
	r := request.NewYopRequest(method, apiUri)
	r.AppId = c.AppKey
	r.IsvPriKey = request.IsvPriKey{CertType: request.RSA2048, Value: c.IsvPrivateKey}
	if c.PlatformPublicKey != "" {
		r.PlatformPubKey = request.PlatformPubKey{CertType: request.RSA2048, Value: c.PlatformPublicKey}
	}
	r.Timeout = 30 * time.Second
	if c.ServerRoot != "" {
		r.ServerRoot = c.ServerRoot
	}
	return r
}

// PostForm POST 表单请求并解析 result 节点。
// 返回 (result 的原始 JSON, nil) ;网关层错误(HTTP 4xx/5xx → YopServiceError)与业务层错误
// (result.code 不在成功码表)统一转 error；业务失败同时保留 result，供调用方核查。
func (c *Client) PostForm(apiUri string, params map[string]string) (json.RawMessage, error) {
	return c.PostFormContext(context.Background(), apiUri, params)
}

// PostFormContext sends a POST with caller cancellation.
func (c *Client) PostFormContext(ctx context.Context, apiUri string, params map[string]string) (json.RawMessage, error) {
	return c.requestContext(ctx, yopConst.POST_HTTP_METHOD, apiUri, params)
}

// GetQuery GET 请求并解析 result 节点(查询类接口)。
func (c *Client) GetQuery(apiUri string, params map[string]string) (json.RawMessage, error) {
	return c.GetQueryContext(context.Background(), apiUri, params)
}

// GetQueryContext sends a GET with caller cancellation.
func (c *Client) GetQueryContext(ctx context.Context, apiUri string, params map[string]string) (json.RawMessage, error) {
	return c.requestContext(ctx, yopConst.GET_HTTP_METHOD, apiUri, params)
}

func (c *Client) request(method, apiUri string, params map[string]string) (json.RawMessage, error) {
	return c.requestContext(context.Background(), method, apiUri, params)
}

func (c *Client) requestContext(ctx context.Context, method, apiUri string, params map[string]string) (json.RawMessage, error) {
	return c.requestWithClientContext(ctx, c.yopClient(), method, apiUri, params, 30*time.Second)
}

func (c *Client) requestWithClient(yopClient *client.YopClient, method, apiUri string, params map[string]string, timeout time.Duration) (json.RawMessage, error) {
	return c.requestWithClientContext(context.Background(), yopClient, method, apiUri, params, timeout)
}

func (c *Client) requestWithClientContext(ctx context.Context, yopClient *client.YopClient, method, apiUri string, params map[string]string, timeout time.Duration) (json.RawMessage, error) {
	if ctx == nil {
		return nil, errors.New("易宝请求context为空")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if c == nil {
		return nil, errors.New("易宝客户端未初始化")
	}
	r := c.buildRequest(method, apiUri)
	r.Timeout = timeout
	for k, v := range params {
		if v == "" {
			continue // YOP 约定:不传空值参数(官方示例 buildBizParams 注释)
		}
		r.AddParam(k, v)
	}
	scopedClient, err := cloneYopClient(ctx, yopClient)
	if err != nil {
		return nil, err
	}
	yopResp, err := scopedClient.Request(r)
	if err != nil {
		// 网关层错误(YopServiceError:code/message/subCode/subMessage)原样透出,调用方按需分类
		return nil, err
	}
	raw, err := parseResult(yopResp)
	// BIN 查询属于独立产品，NOP00000 只在此固定只读接口表示成功。
	if apiUri == cardBINPath {
		var businessErr *BusinessError
		if errors.As(err, &businessErr) && businessErr.Code == "NOP00000" {
			return raw, nil
		}
	}
	return raw, err
}

func (c *Client) yopClient() *client.YopClient {
	httpClient := client.DefaultClient.Client
	if c != nil && c.httpClient != nil {
		httpClient = c.httpClient
	}
	return &client.YopClient{Client: httpClient}
}

// parseResult 从 YopResponse 取 result 节点并做业务码判定。
// 成功码按接口文档码表(yeepaySuccessCodes:收银台 00000 / 查询退款 OPR00000);
// result 缺失或 code 非成功码 → 带 code/message 的错误(与 SDK YopServiceError 文案形态区分开)。
func parseResult(yopResp *response.YopResponse) (json.RawMessage, error) {
	if yopResp == nil || len(yopResp.Content) == 0 {
		return nil, errors.New("易宝响应为空")
	}
	var envelope struct {
		Result json.RawMessage `json:"result"`
	}
	if err := json.Unmarshal(yopResp.Content, &envelope); err != nil {
		return nil, fmt.Errorf("易宝响应解析失败: %w", err)
	}
	if len(envelope.Result) == 0 || string(envelope.Result) == "null" {
		return nil, errors.New("易宝响应缺少 result 节点")
	}
	var result struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(envelope.Result, &result) // result 内结构因接口而异,只抽取公共 code/message
	// code 缺省视为成功(宽容:个别接口 result 可能不带码,带码则以码表为准)。
	if result.Code != "" && !yeepaySuccessCodes[result.Code] {
		return envelope.Result, &BusinessError{Code: result.Code, Message: result.Message}
	}
	return envelope.Result, nil
}

// DecryptNotify 解密异步通知数字信封(response 表单值)。
// SDK DecryptCallback 内含:按 $ 拆 4 段 → 商户私钥 RSA 解 AES 随机密钥 → AES/ECB 解业务报文 →
// 按最后一个 $ 拆「明文$签名」→ 平台公钥 SHA256withRSA 验签。验签失败/解密失败即 error,
// 成功返回通知明文 JSON(支付结果通知/退款结果通知结构由调用方按接口区分解析)。
func (c *Client) DecryptNotify(envelope string) ([]byte, error) {
	if c == nil {
		return nil, errors.New("易宝客户端未初始化")
	}
	platformKey := c.PlatformPublicKey
	if platformKey == "" {
		platformKey = request.YOP_PLATFORM_PUBLIC_KEY // SDK 内置官方平台公钥
	}
	plaintext, err := utils.DecryptCallback(platformKey, c.IsvPrivateKey, envelope)
	if err != nil {
		return nil, fmt.Errorf("易宝通知解密/验签失败: %w", err)
	}
	return []byte(plaintext), nil
}

// truncate 日志摘要截断。
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "...(截断)"
}

func cloneYopClient(ctx context.Context, original *client.YopClient) (*client.YopClient, error) {
	if original == nil || original.Client == nil {
		return nil, errors.New("易宝HTTP客户端为空")
	}
	// Clone HTTP policy per request; never mutate YOP's process-wide DefaultClient.
	httpCopy := *original.Client
	base := httpCopy.Transport
	if base == nil {
		base = http.DefaultTransport
	}
	httpCopy.Transport = yopContextTransport{caller: ctx, base: base}
	return &client.YopClient{Client: &httpCopy}, nil
}

type yopContextTransport struct {
	caller context.Context
	base   http.RoundTripper
}

func (t yopContextTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := t.caller.Err(); err != nil {
		return nil, err
	}
	merged, cancel := context.WithCancel(req.Context())
	stop := context.AfterFunc(t.caller, cancel)
	resp, err := t.base.RoundTrip(req.Clone(merged))
	if err != nil {
		stop()
		cancel()
		if callerErr := t.caller.Err(); callerErr != nil {
			return nil, callerErr
		}
		return nil, err
	}
	resp.Body = &yopContextBody{ReadCloser: resp.Body, stop: stop, cancel: cancel}
	return resp, nil
}

type yopContextBody struct {
	io.ReadCloser
	stop   func() bool
	cancel context.CancelFunc
}

func (body *yopContextBody) Close() error {
	body.stop()
	body.cancel()
	return body.ReadCloser.Close()
}
