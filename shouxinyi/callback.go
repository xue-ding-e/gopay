package shouxinyi

import (
	"encoding/json"

	"github.com/go-pay/gopay/internal/paywire"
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
	if json.Unmarshal(plain, &callback) != nil {
		return nil, paywire.ErrMessage
	}
	if callback.MerchantId != c.MerchantID || callback.PartnerId != "" && callback.PartnerId != c.PartnerID || !validRequestID(callback.RequestId) ||
		!validFen(callback.OrderAmount) || callback.OrderCurrency != "CNY" || !paymentStatus(callback.Status, false) || callback.Status == "SUCCESS" && !validText(callback.SerialNumber, 128, true) {
		return nil, ErrIdentity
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
	if json.Unmarshal(plain, &notify) != nil {
		return nil, paywire.ErrMessage
	}
	if notify.MerchantId != c.MerchantID || notify.PartnerId != "" && notify.PartnerId != c.PartnerID || !validRequestID(notify.RequestId) ||
		!validTransferResult(notify.Status, notify.Amount, notify.Currency, notify.SerialNumber, false) {
		return nil, ErrIdentity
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
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || (fields["orderAmount"] != nil) == (fields["amount"] != nil) {
		return nil, ErrIdentity
	}
	return raw, nil
}
