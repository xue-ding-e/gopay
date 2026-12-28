// Package huifu provides a transport-safe facade for Huifu's BSPay protocol.
//
// The official Huifu module is used only for the provider's signing algorithms
// and generated request types. HTTP, response-size limits, exact response-data
// verification, and callback handling live in this package so callers do not
// depend on the official SDK's process-wide http.DefaultClient or logger.
package huifu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/go-pay/gopay/internal/paywire"
	"github.com/huifurepo/bspay-go-sdk/BsPaySdk"
)

const (
	// ProductionBaseURL is Huifu's production API host.
	ProductionBaseURL = BsPaySdk.BASE_API_URL_V2
	// TestBaseURL is Huifu's integration environment host.
	TestBaseURL = BsPaySdk.BASE_API_TEST_URL_V2
	// MaxResponseBody limits a single Huifu response before JSON parsing.
	MaxResponseBody = 4 << 20
)

// Config contains merchant identity, signing keys, and transport policy.
// RSA is the default signing mode. Set SignType to BsPaySdk.SIGN_TYPE_SM2 and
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

	merchantConfig *BsPaySdk.MerchSysConfig
	httpClient     *http.Client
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
	if cfg.SignType == "" {
		cfg.SignType = BsPaySdk.SIGN_TYPE_RSA
	}
	if cfg.SignType != BsPaySdk.SIGN_TYPE_RSA && cfg.SignType != BsPaySdk.SIGN_TYPE_SM2 {
		return nil, errors.New("汇付签名类型无效")
	}
	if cfg.SignType == BsPaySdk.SIGN_TYPE_SM2 {
		if strings.TrimSpace(cfg.Sm2MerchantPrivateKey) == "" || strings.TrimSpace(cfg.Sm2HuifuPublicKey) == "" {
			return nil, errors.New("汇付SM2密钥配置不完整")
		}
	} else if strings.TrimSpace(cfg.RsaMerchantPrivateKey) == "" || strings.TrimSpace(cfg.RsaHuifuPublicKey) == "" {
		return nil, errors.New("汇付RSA密钥配置不完整")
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
	httpClient := cfg.HTTPClient
	httpClient = huifuHTTPClient(httpClient)

	return &Client{
		ProductID: strings.TrimSpace(cfg.ProductID),
		SysID:     strings.TrimSpace(cfg.SysID),
		baseURL:   baseURL,
		merchantConfig: &BsPaySdk.MerchSysConfig{
			ProductId:          strings.TrimSpace(cfg.ProductID),
			SysId:              strings.TrimSpace(cfg.SysID),
			RsaMerchPrivateKey: cfg.RsaMerchantPrivateKey,
			RsaHuifuPublicKey:  cfg.RsaHuifuPublicKey,
			Sm2MerchPrivateKey: cfg.Sm2MerchantPrivateKey,
			Sm2HuifuPublicKey:  cfg.Sm2HuifuPublicKey,
			SignType:           cfg.SignType,
		},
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
	var client http.Client
	if input != nil {
		client = *input
	}
	if client.Timeout <= 0 || client.Timeout > 60*time.Second {
		client.Timeout = 60 * time.Second
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

// BaseURL returns the configured gateway origin.
func (c *Client) BaseURL() string {
	if c == nil {
		return ""
	}
	return c.baseURL
}

// Execute signs and sends one provider request. The request may be a generated
// Huifu request struct or a map[string]any. The request's extend_infos map is
// merged into the signed data exactly like the official SDK.
func (c *Client) Execute(ctx context.Context, path string, request any) (*Response, error) {
	if c == nil || c.merchantConfig == nil {
		return nil, errors.New("汇付客户端未初始化")
	}
	if ctx == nil {
		return nil, errors.New("汇付请求context为空")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !paywire.Path(path) {
		return nil, errors.New("汇付请求路径无效")
	}
	payload, err := requestMap(request)
	if err != nil {
		return nil, err
	}
	signMap := cloneMap(payload)
	delete(signMap, "extend_infos")
	if extend, ok := payload["extend_infos"].(map[string]any); ok {
		for key, value := range extend {
			if key != "" && value != nil {
				signMap[key] = value
			}
		}
	}
	signSource, err := BsPaySdk.FormatSignSrcText(signMap)
	if err != nil {
		return nil, fmt.Errorf("汇付请求签名原文构造失败: %w", err)
	}
	sign, err := c.signContent(signSource)
	if err != nil {
		return nil, fmt.Errorf("汇付请求签名失败: %w", err)
	}
	envelope := map[string]any{
		"sign":       sign,
		"sys_id":     c.SysID,
		"product_id": c.ProductID,
		"data":       signMap,
	}
	body, err := BsPaySdk.FormatSignSrcText(envelope)
	if err != nil {
		return nil, fmt.Errorf("汇付请求报文构造失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader([]byte(body)))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.merchantConfig.SignType == BsPaySdk.SIGN_TYPE_SM2 {
		req.Header.Set("signType", BsPaySdk.SIGN_TYPE_SM2)
	}
	client := c.httpClient
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPError{StatusCode: resp.StatusCode}
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, MaxResponseBody+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxResponseBody {
		return nil, errors.New("汇付响应超过4MiB限制")
	}
	return c.decodeResponse(resp.StatusCode, raw)
}

func (c *Client) decodeResponse(status int, raw []byte) (*Response, error) {
	if c == nil || c.merchantConfig == nil {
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
	content := string(dataRaw)
	content = strings.ReplaceAll(content, "\\u003c", "<")
	content = strings.ReplaceAll(content, "\\u003e", ">")
	content = strings.ReplaceAll(content, "\\u0026", "&")
	verified, verifyErr := c.verifyContent(sign, content)
	if verifyErr != nil || !verified {
		return nil, &SignatureError{Message: "响应data验签失败"}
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

// VerifyDataSignature verifies a provider signature over an exact data JSON
// string. Use this for callback resp_data values without re-marshalling them.
func (c *Client) VerifyDataSignature(data []byte, sign string) error {
	if c == nil || c.merchantConfig == nil {
		return errors.New("汇付客户端未初始化")
	}
	if strings.TrimSpace(sign) == "" {
		return &SignatureError{Message: "缺少sign"}
	}
	content := string(data)
	content = strings.ReplaceAll(content, "\\u003c", "<")
	content = strings.ReplaceAll(content, "\\u003e", ">")
	content = strings.ReplaceAll(content, "\\u0026", "&")
	ok, err := c.verifyContent(sign, content)
	if err != nil || !ok {
		return &SignatureError{Message: "data验签失败"}
	}
	if err := paywire.Object(data, MaxResponseBody); err != nil {
		return &SignatureError{Message: "data JSON不合法"}
	}
	return nil
}

func requestMap(request any) (map[string]any, error) {
	if request == nil {
		return nil, errors.New("汇付请求为空")
	}
	if m, ok := request.(map[string]any); ok {
		return cloneMap(m), nil
	}
	b, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("汇付请求序列化失败: %w", err)
	}
	var m map[string]any
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.UseNumber()
	if err := decoder.Decode(&m); err != nil {
		return nil, fmt.Errorf("汇付请求解析失败: %w", err)
	}
	return m, nil
}

func cloneMap(src map[string]any) map[string]any {
	dst := make(map[string]any, len(src))
	for key, value := range src {
		switch nested := value.(type) {
		case map[string]any:
			dst[key] = cloneMap(nested)
		case []any:
			copySlice := make([]any, len(nested))
			copy(copySlice, nested)
			dst[key] = copySlice
		default:
			dst[key] = value
		}
	}
	return dst
}
