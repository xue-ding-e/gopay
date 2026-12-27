package shouxinyi

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// BusinessError is a documented ERROR response, not a verified payment or refund terminal result.
// Error responses may omit hmac; successful responses still require a valid provider signature.
type BusinessError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	MerchantID string `json:"merchantId"`
	RequestID  string `json:"requestId,omitempty"`
}

func (e *BusinessError) Error() string {
	return fmt.Sprintf("首信易业务错误[%s]: %s", e.Code, e.Message)
}

func businessResponseError(data, merchantID, partnerID, requestID string) error {
	var response struct {
		ResponseObject
		MerchantID string `json:"merchantId"`
		PartnerID  string `json:"partnerId"`
		RequestID  string `json:"requestId"`
	}
	if err := json.Unmarshal([]byte(data), &response); err != nil {
		return fmt.Errorf("解析首信易异常响应失败: %w", err)
	}
	if strings.TrimSpace(response.Status) != TransferStatusError {
		return nil
	}
	if response.MerchantID != merchantID || (response.PartnerID != "" && response.PartnerID != partnerID) {
		return errors.New("首信易异常响应商户身份不一致")
	}
	if response.RequestID != "" && response.RequestID != requestID {
		return errors.New("首信易异常响应订单号不一致")
	}
	code := strings.TrimSpace(response.Code)
	if code == "" {
		return errors.New("首信易异常响应缺少错误码")
	}
	message := strings.TrimSpace(response.ErrorMsg)
	if message == "" {
		message = strings.TrimSpace(response.Error)
	}
	if message == "" {
		message = "渠道返回业务异常"
	}
	// cause may contain submitted personal/bank fields; preserve it only in the decoded response.
	return &BusinessError{Code: code, Message: message, MerchantID: response.MerchantID, RequestID: response.RequestID}
}
