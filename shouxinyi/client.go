package shouxinyi

import (
	"context"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-pay/gopay/internal/paywire"
	"github.com/go-pay/gopay/shouxinyi/utils"
)

const maxResponseBody = 1 << 20

// HTTPError reports a failed gateway HTTP response without exposing its body.
type HTTPError struct {
	StatusCode int
	RequestID  string
	Code       string
	Message    string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("首信易HTTP错误: status=%d requestId=%s code=%s message=%s", e.StatusCode, e.RequestID, e.Code, e.Message)
}

type Client struct {
	// 基础配置
	MerchantID string //商户号ID
	PartnerID  string //

	// 证书相关
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
	httpClient *http.Client
	baseURL    string
}

// SetHTTPClient configures transport before the client is used.
func (c *Client) SetHTTPClient(client *http.Client) {
	if c != nil && client != nil {
		c.httpClient = shouxinyiHTTPClient(client)
	}
}

// WithHTTPClient returns a client copy with an independent transport policy.
func (c *Client) WithHTTPClient(client *http.Client) (*Client, error) {
	if c == nil || client == nil {
		return nil, errors.New("首信易HTTP客户端配置为空")
	}
	copyClient := *c
	copyClient.httpClient = shouxinyiHTTPClient(client)
	return &copyClient, nil
}

func shouxinyiHTTPClient(input *http.Client) *http.Client {
	var client http.Client
	if input != nil {
		client = *input
	}
	if client.Timeout <= 0 || client.Timeout > 30*time.Second {
		client.Timeout = 30 * time.Second
	}
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

func (c *Client) transport() *http.Client {
	if c.httpClient != nil {
		return c.httpClient
	}
	return shouxinyiHTTPClient(nil)
}

func (c *Client) New(MerchantID, PartnerID string, privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey) {
	c.MerchantID = MerchantID
	c.PartnerID = PartnerID
	c.privateKey = privateKey
	c.publicKey = publicKey
	if c.baseURL == "" {
		c.baseURL = BaseUrl
	}
}

// NewClient is the idiomatic constructor for a configured 首信易 client.
func NewClient(merchantID, partnerID string, privateKey *rsa.PrivateKey, publicKey *rsa.PublicKey, baseURL string) (*Client, error) {
	if !validHeaderIdentity(merchantID, true) || !validHeaderIdentity(partnerID, false) {
		return nil, errors.New("首信易商户号不能为空")
	}
	if privateKey == nil || publicKey == nil {
		return nil, errors.New("首信易RSA密钥不能为空")
	}
	if strings.TrimSpace(baseURL) == "" {
		baseURL = BaseUrl
	}
	if !paywire.BaseURL(baseURL) {
		return nil, errors.New("首信易网关地址无效")
	}
	return &Client{
		MerchantID: merchantID,
		PartnerID:  partnerID,
		privateKey: privateKey,
		publicKey:  publicKey,
		baseURL:    strings.TrimRight(baseURL, "/"),
		httpClient: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
	}, nil
}

// SetBaseURL overrides the provider origin for a controlled test or approved
// environment. Production should keep the official HTTPS origin.
func (c *Client) SetBaseURL(baseURL string) {
	baseURL = strings.TrimSpace(baseURL)
	if c != nil && baseURL != "" && paywire.BaseURL(baseURL) {
		c.baseURL = strings.TrimRight(baseURL, "/")
	}
}

// BaseURL returns the current provider origin.
func (c *Client) BaseURL() string {
	if c == nil || c.baseURL == "" {
		return BaseUrl
	}
	return c.baseURL
}

// GetPrivateKey 获取私钥
func (c *Client) GetPrivateKey() *rsa.PrivateKey {
	return c.privateKey
}

// GetPublicKey 获取公钥
func (c *Client) GetPublicKey() *rsa.PublicKey {
	return c.publicKey
}

func (c *Client) signRequest(req Request) (hmac string, err error) {
	// 序列化请求数据
	orderData, err := json.Marshal(req)
	if err != nil {
		return
	}

	// 排序JSON字段
	sortData, err := utils.GetMapSortJson(string(orderData))
	if err != nil {
		return
	}

	// 生成SHA1哈希
	hm := utils.Sha1(sortData)
	hmac, err = utils.Sign(hm, c.privateKey)
	if err != nil {
		return
	}
	return
}

// 发送HTTP请求
func (c *Client) doProdPost(path string, req Request) (string, error) {
	return c.doProdPostContext(context.Background(), path, req)
}

func (c *Client) doProdPostContext(ctx context.Context, path string, req Request) (string, error) {
	//req := c.Req() // default json //TODO:doProdPost go-pay的方式

	// 序列化请求数据
	orderJson, err := json.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("序列化请求失败: %v", err)
	}

	// 生成AES密钥
	aesKeyValue, err := utils.GenerateRandomString(AesKeyLength)
	if err != nil {
		return "", fmt.Errorf("生成AES密钥失败: %w", err)
	}

	encryptKey, err := utils.PublicEncrypt(aesKeyValue, c.publicKey)
	if err != nil {
		return "", fmt.Errorf("公钥加密失败: %v", err)
	}

	// 使用AES加密请求数据
	aesData, err := utils.AesECBEncrypt(string(orderJson), aesKeyValue)
	if err != nil {
		return "", fmt.Errorf("AES加密失败: %v", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL()+path, strings.NewReader(aesData))
	if err != nil {
		return "", err
	}

	request.Header.Add("Content-Type", ContentType)
	request.Header.Add("encryptKey", encryptKey)
	request.Header.Add("merchantId", c.MerchantID)
	request.Header.Add("requestId", req.ReqID())
	request.Header.Add("partnerId", c.PartnerID)
	resp, err := c.transport().Do(request)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", &HTTPError{StatusCode: resp.StatusCode, RequestID: req.ReqID(), Code: "HTTP_ERROR", Message: "gateway rejected request"}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBody+1))
	if err != nil {
		return "", fmt.Errorf("读取响应失败: %w", err)
	}
	if len(body) > maxResponseBody {
		return "", errors.New("首信易响应超过1MiB限制")
	}
	responseEncryptKey := strings.TrimSpace(resp.Header.Get("encryptKey"))
	if responseEncryptKey == "" {
		return "", errors.New("首信易响应缺少encryptKey")
	}
	aesKey, err := utils.PrivateDecrypt(responseEncryptKey, c.privateKey)
	if err != nil {
		return "", fmt.Errorf("解密响应密钥失败: %w", err)
	}
	var wrapper struct {
		ResponseBack
		Error json.RawMessage `json:"error"`
		Code  string          `json:"code"`
	}
	if err := paywire.DecodeObject(body, maxResponseBody, &wrapper); err != nil {
		return "", fmt.Errorf("解析响应封装失败: %w", err)
	}
	if wrapper.Code != "" || (len(wrapper.Error) != 0 && string(wrapper.Error) != "null" && string(wrapper.Error) != `""`) {
		return "", errors.New("首信易响应封装报告错误")
	}
	if wrapper.Data == "" {
		return "", errors.New("首信易响应缺少data")
	}
	ret, err := decryptResponseData(wrapper.Data, aesKey)
	if err != nil {
		return "", fmt.Errorf("解密响应数据失败: %w", err)
	}
	return ret, nil
}

func decryptResponseData(data, key string) (plain string, err error) {
	ciphertext, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(ciphertext) == 0 || len(ciphertext)%16 != 0 {
		return "", errors.New("响应AES密文无效")
	}
	defer func() {
		if recover() != nil {
			plain, err = "", errors.New("响应AES填充无效")
		}
	}()
	return utils.AesECBDecrypt(data, key)
}

func (c *Client) verifyResponse(response, rhmac string) error {
	if rhmac == "" {
		return nil // 无签名时跳过验证
	}

	// 删除响应中的hmac字段
	sortDelData, err := utils.GetDelJson(response, "hmac")
	if err != nil {
		return fmt.Errorf("删除hmac字段失败: %v", err)
	}

	signHm := utils.Sha1(sortDelData)
	if err := utils.VerifySign(signHm, c.publicKey, rhmac); err != nil {
		return fmt.Errorf("签名验证失败: %v", err)
	}

	return nil
}

// 通用响应处理函数
func (c *Client) processResponse(responseData string, resPtr Response) error {
	// 解析响应
	if err := paywire.Object([]byte(responseData), maxResponseBody); err != nil {
		return fmt.Errorf("解析响应失败: %w", err)
	}
	if err := json.Unmarshal([]byte(responseData), resPtr); err != nil {
		return fmt.Errorf("解析响应失败: %v", err)
	}

	if err := c.verifyResponse(responseData, resPtr.GetHmac()); err != nil {
		return fmt.Errorf("验证响应签名失败: %v", err)
	}

	return nil
}

// 通用请求处理函数
func (c *Client) ExecuteRequest(apiPath string, req Request, resPtr Response) error {
	return c.ExecuteRequestContext(context.Background(), apiPath, req, resPtr)
}

// ExecuteRequestContext sends a signed request and verifies the signed response.
func (c *Client) ExecuteRequestContext(ctx context.Context, apiPath string, req Request, resPtr Response) error {
	if c == nil || c.privateKey == nil || c.publicKey == nil || !validHeaderIdentity(c.MerchantID, true) || !validHeaderIdentity(c.PartnerID, false) {
		return errors.New("首信易客户端或密钥未配置")
	}
	if ctx == nil || isNilValue(req) || isNilValue(resPtr) {
		return errors.New("首信易请求参数为空")
	}
	if !paywire.Path(apiPath) {
		return errors.New("首信易请求路径无效")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// 生成签名
	hmac, err := c.signRequest(req)
	if err != nil {
		return fmt.Errorf("签名失败: %v", err)
	}

	// 设置签名
	req.SetHmac(hmac)

	// 发送请求
	responseData, err := c.doProdPostContext(ctx, apiPath, req)
	if err != nil {
		return err
	}

	// 处理响应
	if err := c.processResponse(responseData, resPtr); err != nil {
		return err
	}
	if strings.TrimSpace(resPtr.GetHmac()) == "" {
		if err := businessResponseError(responseData, c.MerchantID, c.PartnerID, req.ReqID()); err != nil {
			return err
		}
		return errors.New("首信易成功响应缺少签名")
	}
	if err := bindResponseIdentity(responseData, c.MerchantID, c.PartnerID, req.ReqID()); err != nil {
		return err
	}
	// 官方异常协议的 ERROR 可以无 hmac；先保留业务错误，不把它误报成成功响应缺签。
	// processResponse 已验证所有非空签名，因此带有无效签名的 ERROR 也不能通过。
	if err := businessResponseError(responseData, c.MerchantID, c.PartnerID, req.ReqID()); err != nil {
		return err
	}
	return nil
}

func isNilValue(value any) bool {
	if value == nil {
		return true
	}
	switch v := reflect.ValueOf(value); v.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return v.IsNil()
	default:
		return false
	}
}

func bindResponseIdentity(raw, merchantID, partnerID, requestID string) error {
	var response struct {
		MerchantID string `json:"merchantId"`
		PartnerID  string `json:"partnerId"`
		RequestID  string `json:"requestId"`
		Status     string `json:"status"`
	}
	if err := paywire.DecodeObject([]byte(raw), maxResponseBody, &response); err != nil {
		return fmt.Errorf("首信易响应身份解析失败: %w", err)
	}
	if response.MerchantID != merchantID || response.PartnerID != "" && response.PartnerID != partnerID {
		return errors.New("首信易响应商户身份不一致")
	}
	if response.RequestID != "" && response.RequestID != requestID {
		return errors.New("首信易响应订单号不一致")
	}
	if response.Status != TransferStatusError && response.RequestID == "" {
		return errors.New("首信易成功响应缺少requestId")
	}
	return nil
}

func validHeaderIdentity(value string, required bool) bool {
	if !utf8.ValidString(value) || value != strings.TrimSpace(value) || strings.ContainsAny(value, "\x00\r\n") || len(value) > 128 {
		return false
	}
	return required && value != "" || !required
}
