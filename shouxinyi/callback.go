package shouxinyi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	raw, err := c.openEnvelope(body, encryptKey)
	if err != nil {
		return nil, err
	}
	if err = c.authenticate(raw, false); err != nil {
		return nil, err
	}
	return raw, nil
}
