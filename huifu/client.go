// Package huifu 封装汇付天下 BSPay 协议。
package huifu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/go-pay/gopay/internal/paywire"
	"github.com/huifurepo/bspay-go-sdk/BsPaySdk"
)

const (
	SignTypeRSA = BsPaySdk.SIGN_TYPE_RSA
	SignTypeSM2 = BsPaySdk.SIGN_TYPE_SM2

	// ProductionBaseURL is Huifu's production API host.
	ProductionBaseURL = BsPaySdk.BASE_API_URL_V2
	// TestBaseURL is Huifu's integration environment host.
	TestBaseURL = BsPaySdk.BASE_API_TEST_URL_V2
	// MaxResponseBody limits a single Huifu response before JSON parsing.
	MaxResponseBody = 4 << 20
	requestTimeout  = time.Minute
)

// Config contains merchant identity, signing keys, and transport policy.
// RSA is the default signing mode. Set SignType to SignTypeSM2 and
// provide the SM2 fields when the merchant contract explicitly requires SM2.
type Config struct {
	IsProd  bool
	BaseURL string

	ProductID string
	SysID     string

	RsaMerchantPrivateKey string
	RsaHuifuPublicKey     string
	Sm2MerchantPrivateKey string
	Sm2HuifuPublicKey     string
	SignType              string

	HTTPClient *http.Client
}

// Client is a Huifu protocol client. Configure it before concurrent use.
type Client struct {
	ProductID string
	SysID     string
	baseURL   string

	keys       *signKeys
	httpClient *http.Client
}

// HTTPError identifies a non-successful gateway response without copying the
// response body into an error string.
type HTTPError struct {
	StatusCode int
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("汇付HTTP错误: status=%d", e.StatusCode)
}

// SignatureError reports missing or invalid provider signatures.
type SignatureError struct {
	Message string
}

func (e *SignatureError) Error() string { return "汇付签名错误: " + e.Message }

// Response contains the exact signed data and its decoded view. DataRaw is the
// exact JSON value received in the outer response's data field. Callers that
// need financial evidence should retain it with Raw and avoid re-marshalling
// Data before audit or verification.
type Response struct {
	HTTPStatus int
	Raw        json.RawMessage
	DataRaw    json.RawMessage
	Data       map[string]any
	Sign       string
	SysID      string
	ProductID  string
}

// NewClient validates the minimum merchant configuration and creates a client
// with redirects disabled by default.
func NewClient(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.ProductID) == "" {
		return nil, errors.New("汇付 ProductID 不能为空")
	}
	if strings.TrimSpace(cfg.SysID) == "" {
		return nil, errors.New("汇付 SysID 不能为空")
	}
	if cfg.SignType != "" && cfg.SignType != SignTypeRSA && cfg.SignType != SignTypeSM2 {
		return nil, errors.New("汇付签名类型无效")
	}
	keys, err := newSignKeys(cfg)
	if err != nil {
		return nil, err
	}

	baseURL := strings.TrimRight(strings.TrimSpace(cfg.BaseURL), "/")
	if baseURL == "" {
		if cfg.IsProd {
			baseURL = ProductionBaseURL
		} else {
			baseURL = TestBaseURL
		}
	}
	if !paywire.BaseURL(baseURL) {
		return nil, errors.New("汇付网关地址无效")
	}
	httpClient := huifuHTTPClient(cfg.HTTPClient)

	return &Client{
		ProductID:  strings.TrimSpace(cfg.ProductID),
		SysID:      strings.TrimSpace(cfg.SysID),
		baseURL:    baseURL,
		keys:       keys,
		httpClient: httpClient,
	}, nil
}

// SetHttpClient configures the transport for subsequent calls.
func (c *Client) SetHttpClient(httpClient *http.Client) *Client {
	if c != nil && httpClient != nil {
		c.httpClient = huifuHTTPClient(httpClient)
	}
	return c
}

// WithHttpClient returns a shallow client copy using another HTTP policy.
func (c *Client) WithHttpClient(httpClient *http.Client) (*Client, error) {
	if c == nil || httpClient == nil {
		return nil, errors.New("汇付HTTP客户端配置为空")
	}
	copyClient := *c
	copyClient.httpClient = huifuHTTPClient(httpClient)
	return &copyClient, nil
}

func huifuHTTPClient(input *http.Client) *http.Client {
	return paywire.ClientWithTimeout(input, requestTimeout)
}

// BaseURL returns the configured gateway origin.
func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

// Execute 签名、发送并校验一次同步响应。
func (c *Client) Execute(ctx context.Context, path string, request any) (*Response, error) {
	req, _, err := c.buildRequest(ctx, path, request)
	if err != nil {
		return nil, err
	}
	status, _, raw, err := paywire.DoWithTimeout(c.httpClient, req, MaxResponseBody, requestTimeout)
	if err != nil {
		return nil, err
	}
	if status != http.StatusOK {
		return nil, &HTTPError{StatusCode: status}
	}
	return c.decodeResponse(status, raw)
}

// VerifyResponse 验证 HTTP 200 的原始 JSON 应答。独立发送时应先检查 HTTP 状态码。
func (c *Client) VerifyResponse(raw []byte) (*Response, error) {
	return c.decodeResponse(http.StatusOK, raw)
}

func (c *Client) decodeResponse(status int, raw []byte) (*Response, error) {
	if c == nil || c.keys == nil {
		return nil, errors.New("汇付客户端未初始化")
	}
	var outer map[string]json.RawMessage
	if err := paywire.DecodeObject(raw, MaxResponseBody, &outer); err != nil {
		return nil, fmt.Errorf("汇付响应JSON解析失败: %w", err)
	}
	var sign string
	if err := json.Unmarshal(outer["sign"], &sign); err != nil || strings.TrimSpace(sign) == "" {
		return nil, &SignatureError{Message: "响应缺少sign"}
	}
	dataRaw, ok := outer["data"]
	if !ok || len(dataRaw) == 0 || bytes.Equal(bytes.TrimSpace(dataRaw), []byte("null")) {
		return nil, &SignatureError{Message: "响应缺少data"}
	}
	if err := c.VerifyDataSignature(dataRaw, sign); err != nil {
		return nil, err
	}
	var data map[string]any
	decoder := json.NewDecoder(bytes.NewReader(dataRaw))
	decoder.UseNumber()
	if err := decoder.Decode(&data); err != nil {
		return nil, fmt.Errorf("汇付响应data解析失败: %w", err)
	}
	sysID, sysPresent, err := optionalStringField(outer, "sys_id")
	if err != nil {
		return nil, &SignatureError{Message: "响应sys_id类型无效"}
	}
	productID, productPresent, err := optionalStringField(outer, "product_id")
	if err != nil {
		return nil, &SignatureError{Message: "响应product_id类型无效"}
	}
	if !sysPresent {
		sysID = ""
	}
	if !productPresent {
		productID = ""
	}
	if sysPresent && sysID != c.SysID {
		return nil, &SignatureError{Message: "响应商户身份不匹配"}
	}
	if productPresent && productID != c.ProductID {
		return nil, &SignatureError{Message: "响应产品身份不匹配"}
	}
	return &Response{
		HTTPStatus: status,
		Raw:        append(json.RawMessage(nil), raw...),
		DataRaw:    append(json.RawMessage(nil), dataRaw...),
		Data:       data,
		Sign:       sign,
		SysID:      sysID,
		ProductID:  productID,
	}, nil
}

func optionalStringField(fields map[string]json.RawMessage, name string) (string, bool, error) {
	raw, ok := fields[name]
	if !ok || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return "", false, nil
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", true, err
	}
	return value, true, nil
}

// VerifyDataSignature 对原始 data 或 resp_data 做验签和 JSON 结构检查。
// 此方法不核对交易身份，订单请使用 VerifyResponse 或 VerifyCallback。
func (c *Client) VerifyDataSignature(data []byte, sign string) error {
	if c == nil || c.keys == nil {
		return errors.New("汇付客户端未初始化")
	}
	if strings.TrimSpace(sign) == "" {
		return &SignatureError{Message: "缺少sign"}
	}
	if err := paywire.Object(data, MaxResponseBody); err != nil {
		return &SignatureError{Message: "data JSON不合法"}
	}
	if c.verifyContent(sign, string(data)) {
		return nil
	}
	// BSPay 老版本使用去除 HTML 转义的数据签名。只还原真正的 JSON
	// 转义，不改动双反斜杠表示的字面量、字段顺序、空格或金额尾零。
	if text := unescapeHTML(data); !bytes.Equal(text, data) && c.verifyContent(sign, string(text)) {
		return nil
	}
	return &SignatureError{Message: "data验签失败"}
}
func unescapeHTML(raw []byte) []byte {
	if !bytes.Contains(raw, []byte("\\u00")) {
		return raw
	}
	out := make([]byte, 0, len(raw))
	for len(raw) > 0 {
		if raw[0] == '\\' && len(raw) >= 2 {
			if len(raw) >= 6 {
				switch string(raw[:6]) {
				case "\\u003c":
					out = append(out, '<')
					raw = raw[6:]
					continue
				case "\\u003e":
					out = append(out, '>')
					raw = raw[6:]
					continue
				case "\\u0026":
					out = append(out, '&')
					raw = raw[6:]
					continue
				}
			}
			out = append(out, raw[:2]...)
			raw = raw[2:]
			continue
		}
		out = append(out, raw[0])
		raw = raw[1:]
	}
	return out
}
