package shouxinyi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/go-pay/gopay/internal/paywire"
	"github.com/go-pay/gopay/shouxinyi/utils"
)

// CallbackEnvelope is the encrypted callback outer body.
type CallbackEnvelope struct {
	Data string `json:"data"`
}

// VerifyCallback decrypts and verifies a payment callback envelope, then binds
// the signed payload to this client merchant. encryptKey is the HTTP header
// value supplied by 首信易.
func (c *Client) VerifyCallback(body []byte, encryptKey string) (*CallbackData, error) {
	plain, err := c.decryptAndVerifyCallback(body, encryptKey)
	if err != nil {
		return nil, err
	}
	var callback CallbackData
	if err := json.Unmarshal(plain, &callback); err != nil {
		return nil, fmt.Errorf("首信易支付回调解析失败: %w", err)
	}
	if strings.TrimSpace(callback.MerchantId) == "" || callback.MerchantId != c.MerchantID {
		return nil, errors.New("首信易支付回调商户身份不匹配")
	}
	return &callback, nil
}

// VerifyTransferCallback decrypts and verifies a single-transfer terminal
// callback. It keeps transfer notifications separate from payment callbacks.
func (c *Client) VerifyTransferCallback(body []byte, encryptKey string) (*TransferNotify, error) {
	plain, err := c.decryptAndVerifyCallback(body, encryptKey)
	if err != nil {
		return nil, err
	}
	var notify TransferNotify
	if err := json.Unmarshal(plain, &notify); err != nil {
		return nil, fmt.Errorf("首信易代付回调解析失败: %w", err)
	}
	if strings.TrimSpace(notify.MerchantId) == "" || notify.MerchantId != c.MerchantID {
		return nil, errors.New("首信易代付回调商户身份不匹配")
	}
	if strings.TrimSpace(notify.RequestId) == "" {
		return nil, errors.New("首信易代付回调缺少requestId")
	}
	return &notify, nil
}

func (c *Client) decryptAndVerifyCallback(body []byte, encryptKey string) ([]byte, error) {
	if c == nil || c.privateKey == nil || c.publicKey == nil {
		return nil, errors.New("首信易客户端或密钥未配置")
	}
	if strings.TrimSpace(encryptKey) == "" {
		return nil, errors.New("首信易回调缺少encryptKey")
	}
	var envelope CallbackEnvelope
	if err := paywire.DecodeObject(body, maxResponseBody, &envelope); err != nil {
		return nil, fmt.Errorf("首信易回调外层JSON解析失败: %w", err)
	}
	if envelope.Data == "" {
		return nil, errors.New("首信易回调缺少data")
	}
	aesKey, err := utils.PrivateDecrypt(encryptKey, c.privateKey)
	if err != nil {
		return nil, fmt.Errorf("首信易回调AES密钥解密失败: %w", err)
	}
	plain, err := utils.AesECBDecrypt(envelope.Data, aesKey)
	if err != nil {
		return nil, fmt.Errorf("首信易回调数据解密失败: %w", err)
	}
	var fields map[string]json.RawMessage
	if err := paywire.DecodeObject([]byte(plain), maxResponseBody, &fields); err != nil {
		return nil, fmt.Errorf("首信易回调明文JSON解析失败: %w", err)
	}
	var sign string
	if err := json.Unmarshal(fields["hmac"], &sign); err != nil || strings.TrimSpace(sign) == "" {
		return nil, errors.New("首信易回调缺少hmac")
	}
	sorted, err := utils.GetDelJson(plain, "hmac")
	if err != nil {
		return nil, fmt.Errorf("首信易回调签名原文构造失败: %w", err)
	}
	if err := utils.VerifySign(utils.Sha1(sorted), c.publicKey, sign); err != nil {
		return nil, errors.New("首信易回调签名验证失败")
	}
	return []byte(plain), nil
}
