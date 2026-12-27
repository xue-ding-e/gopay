package yeepay

import (
	"encoding/json"
	"errors"
)

// AccountPreparation calls a fixed prerequisite API for the configured merchant.
func (c *Client) AccountPreparation(operation string, params map[string]string) (json.RawMessage, error) {
	if c == nil {
		return nil, errors.New("易宝客户端未初始化")
	}
	body := make(map[string]string, len(params)+1)
	for key, value := range params {
		body[key] = value
	}
	path, method := "", "POST"
	switch operation {
	case "accountBalance":
		path, method = "/rest/v1.0/account/balance/query", "GET"
		body = map[string]string{"merchantNo": c.MerchantNo}
	case "allBalances":
		path, method = "/rest/v1.0/account/accountinfos/query", "GET"
		body = map[string]string{"merchantNo": c.MerchantNo}
	case "individualApply":
		path = "/rest/v1.0/account/individual/apply"
		body["merchantNo"] = c.MerchantNo
	case "individualProgress":
		path = "/rest/v1.0/account/individual/query-progress"
		body = map[string]string{"requestNo": params["requestNo"]}
	case "individualList":
		path = "/rest/v1.0/account/individual/query"
		body = map[string]string{"merchantNo": c.MerchantNo}
	case "dfdfBalance":
		return c.PostForm("/rest/v1.0/balance/query_customer_amount", nil)
	default:
		return nil, errors.New("不支持的易宝前置操作")
	}
	if method == "GET" {
		return c.GetQuery(path, body)
	}
	return c.PostForm(path, body)
}

// CreateIndividualPayout pays a previously approved supplier/individual ID.
func (c *Client) CreateIndividualPayout(params map[string]string) (json.RawMessage, error) {
	if c == nil {
		return nil, errors.New("易宝客户端未初始化")
	}
	body := make(map[string]string, len(params)+2)
	for key, value := range params {
		body[key] = value
	}
	body["merchantNo"], body["parentMerchantNo"] = c.MerchantNo, c.ParentMerchantNo
	if body["parentMerchantNo"] == "" {
		body["parentMerchantNo"] = c.MerchantNo
	}
	data, err := c.PostForm("/rest/v1.0/account/supplier/pay/order", body)
	return parsePayoutResponse(data, err)
}

// CreateDFDFPayout sends one explicitly selected WTJS/RJT order without retry.
func (c *Client) CreateDFDFPayout(params map[string]string) (json.RawMessage, error) {
	return c.PostForm("/rest/v1.0/balance/transfer_send", params)
}

// QueryDFDFPayout queries only the original batch, order and product.
func (c *Client) QueryDFDFPayout(batchNo, orderID, product string) (json.RawMessage, error) {
	return c.PostForm("/rest/v1.0/balance/transfer_query", map[string]string{
		"batchNo": batchNo, "orderId": orderID, "product": product, "pageNo": "1", "pageSize": "100",
	})
}
