package huifu

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/go-pay/gopay/internal/paywire"
)

// AsyncNotify is the top-level Huifu asynchronous callback envelope. DataRaw
// is the exact resp_data JSON string used for signature verification.
type AsyncNotify struct {
	RespCode string
	RespDesc string
	Sign     string
	DataRaw  json.RawMessage
	Data     map[string]any
}

// VerifyCallback parses and verifies a Huifu callback without re-marshalling
// resp_data before verification. It also binds an optional huifu_id in the
// signed data to this client's merchant identity.
func (c *Client) VerifyCallback(raw []byte) (*AsyncNotify, error) {
	if c == nil {
		return nil, errors.New("汇付客户端未初始化")
	}
	var envelope map[string]json.RawMessage
	if err := paywire.DecodeObject(raw, MaxResponseBody, &envelope); err != nil {
		return nil, fmt.Errorf("汇付回调JSON解析失败: %w", err)
	}
	var respCode, respDesc, sign string
	_ = json.Unmarshal(envelope["resp_code"], &respCode)
	_ = json.Unmarshal(envelope["resp_desc"], &respDesc)
	sysID, sysPresent, err := optionalStringField(envelope, "sys_id")
	if err != nil {
		return nil, &SignatureError{Message: "回调sys_id类型无效"}
	}
	productID, productPresent, err := optionalStringField(envelope, "product_id")
	if err != nil {
		return nil, &SignatureError{Message: "回调product_id类型无效"}
	}
	if sysPresent && sysID != c.SysID || productPresent && productID != c.ProductID {
		return nil, &SignatureError{Message: "回调外层商户身份不匹配"}
	}
	if err := json.Unmarshal(envelope["sign"], &sign); err != nil || strings.TrimSpace(sign) == "" {
		return nil, &SignatureError{Message: "回调缺少sign"}
	}
	respData, ok := envelope["resp_data"]
	if !ok || len(respData) == 0 {
		return nil, &SignatureError{Message: "回调缺少resp_data"}
	}
	var dataText string
	if err := json.Unmarshal(respData, &dataText); err == nil {
		respData = json.RawMessage(dataText)
	}
	respData = bytes.TrimSpace(respData)
	if len(respData) == 0 || bytes.Equal(respData, []byte("null")) {
		return nil, &SignatureError{Message: "回调resp_data为空"}
	}
	if err := c.VerifyDataSignature(respData, sign); err != nil {
		return nil, err
	}
	var data map[string]any
	decoder := json.NewDecoder(bytes.NewReader(respData))
	decoder.UseNumber()
	if err := paywire.DecodeObject(respData, MaxResponseBody, &data); err != nil {
		return nil, fmt.Errorf("汇付回调resp_data解析失败: %w", err)
	}
	if merchant, _ := data["huifu_id"].(string); merchant != "" && merchant != c.SysID {
		return nil, &SignatureError{Message: "回调商户身份不匹配"}
	}
	return &AsyncNotify{
		RespCode: respCode,
		RespDesc: respDesc,
		Sign:     sign,
		DataRaw:  append(json.RawMessage(nil), respData...),
		Data:     data,
	}, nil
}

// IsPaySuccess reports the normal signed payment success state in a callback.
func (n *AsyncNotify) IsPaySuccess() bool {
	if n == nil || (n.RespCode != "00000000" && n.RespCode != "00000") {
		return false
	}
	state, _ := n.Data["trans_stat"].(string)
	return state == "S"
}

// DataString returns a callback data field without losing json.Number text.
func (n *AsyncNotify) DataString(key string) string {
	if n == nil {
		return ""
	}
	switch value := n.Data[key].(type) {
	case string:
		return value
	case interface{ String() string }:
		return value.String()
	default:
		return ""
	}
}
