package yeepay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const (
	accountPayoutPath      = "/rest/v1.0/account/pay/order"
	accountPayoutQueryPath = "/rest/v1.0/account/pay/system/query"
)

// CreatePayout 调用官方企业付款接口，不重试、不切换渠道。
// RSA 也可以对应 CFCA 国际证书；证书与应用的绑定由易宝校验，不能仅凭私钥 PEM 形态断言无资格。
// 此方法仅提供通道能力，调用方必须先持久化请求号、金额及操作者，再显式发起付款。
func (c *Client) CreatePayout(params map[string]string) (json.RawMessage, error) {
	return c.CreatePayoutContext(context.Background(), params)
}
func (c *Client) CreatePayoutContext(ctx context.Context, params map[string]string) (json.RawMessage, error) {
	if c == nil {
		return nil, errors.New("易宝客户端未初始化")
	}
	var body, err = buildPayoutParams(c.MerchantNo, c.ParentMerchantNo, params)
	if err != nil {
		return nil, err
	}
	var data, callErr = c.PostFormContext(ctx, accountPayoutPath, body)
	return parsePayoutResponse(data, callErr)
}

// QueryPayout 按原请求号查询企业付款结果，不触发重新付款。
func (c *Client) QueryPayout(requestNo string) (json.RawMessage, error) {
	return c.QueryPayoutContext(context.Background(), requestNo)
}

// QueryPayoutContext queries one original payout request with caller cancellation.
func (c *Client) QueryPayoutContext(ctx context.Context, requestNo string) (json.RawMessage, error) {
	if c == nil {
		return nil, errors.New("易宝客户端未初始化")
	}
	if requestNo != strings.TrimSpace(requestNo) {
		return nil, ErrInput
	}
	if requestNo == "" || len(requestNo) > 32 {
		return nil, errors.New("易宝付款请求号必须为 1 至 32 个字符")
	}
	var data, err = c.GetQueryContext(ctx, accountPayoutQueryPath, map[string]string{
		"merchantNo": c.MerchantNo, "requestNo": requestNo,
	})
	return parsePayoutResponse(data, err)
}

// ValidatePayoutParams validates a payout request without creating a client or
// performing network I/O. It is intended for offline tools and CI checks.
func ValidatePayoutParams(merchantNo, parentMerchantNo string, input map[string]string) error {
	_, err := buildPayoutParams(merchantNo, parentMerchantNo, input)
	return err
}

func buildPayoutParams(merchantNo, parentMerchantNo string, input map[string]string) (map[string]string, error) {
	if strings.TrimSpace(merchantNo) == "" {
		return nil, errors.New("易宝商户号不能为空")
	}
	var params = make(map[string]string, len(input)+2)
	const allowed = " requestNo orderAmount receiveType receiverAccountNo receiverAccountName bankAccountType branchBankCode receiverBankCode feeChargeSide comments terminalType notifyUrl remark receiptComments "
	for key, value := range input {
		if key == "" || strings.ContainsAny(key, " \t\r\n") || !strings.Contains(allowed, " "+key+" ") {
			return nil, ErrInput
		}
		if value != strings.TrimSpace(value) {
			return nil, ErrInput
		}
		if value != "" {
			params[key] = value
		}
	}
	for _, key := range []string{"requestNo", "orderAmount", "receiveType", "receiverAccountNo", "receiverAccountName", "bankAccountType"} {
		if params[key] == "" {
			return nil, fmt.Errorf("企业付款缺少参数 %s", key)
		}
	}
	if !validAmount(params["orderAmount"]) || !tokenID.MatchString(params["requestNo"]) || params["notifyUrl"] != "" && !callbackURL(params["notifyUrl"]) {
		return nil, ErrInput
	}
	if len(params["requestNo"]) > 32 {
		return nil, errors.New("易宝付款请求号最多 32 个字符")
	}
	if params["branchBankCode"] == "" && params["receiverBankCode"] == "" {
		return nil, errors.New("易宝付款必须填写总行编码或支行编码")
	}
	if parentMerchantNo == "" {
		parentMerchantNo = merchantNo
	}
	params["merchantNo"], params["parentMerchantNo"] = merchantNo, parentMerchantNo
	return params, nil
}

// UA00000 仅代表接口受理，不等于到账；SUCCESS/FAIL 等终态由调用方按原请求核实。
func parsePayoutResponse(data json.RawMessage, callErr error) (json.RawMessage, error) {
	if callErr != nil {
		return data, callErr
	}
	var result struct {
		ReturnCode string `json:"returnCode"`
		ReturnMsg  string `json:"returnMsg"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return data, errors.New("易宝企业付款响应格式错误")
	}
	if result.ReturnCode != "UA00000" {
		return data, &BusinessError{Code: result.ReturnCode, Message: result.ReturnMsg}
	}
	return data, nil
}
