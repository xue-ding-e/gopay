package huiju

import (
	"context"
	"errors"
	"unicode/utf8"
)

const (
	MethodBatchRemit      = "pay.batchPay"
	MethodBatchRemitQuery = "pay.batchPayQuery"
)

var batchRemitOrder = aggregateOrder

// BatchRemitDetail is one detail in a V2.0 batch remit. Account and name are
// encrypted inside the SDK and never appear in the JSON envelope as plaintext.
type BatchRemitDetail struct {
	TradeMerchantNo       string
	MerchantOrderNo       string
	ReceiverAccountNo     string `json:"-"`
	ReceiverName          string `json:"-"`
	ReceiverAccountType   string
	ReceiverBankChannelNo string
	PaidAmount            string
	IsChecked             string
	PaidDesc              string
	PaidUse               string
}

// BatchRemitRequest describes one immutable batch submission.
type BatchRemitRequest struct {
	ProductCode      string
	MerchantBatchNo  string
	CallbackURL      string
	FirstProductCode string
	Details          []BatchRemitDetail
}

// BatchRemitDetailResult is a signed detail returned by the batch query.
// Sensitive account fields remain encrypted strings.
type BatchRemitDetailResult struct {
	Status            FlexString `json:"status"`
	ErrorCode         string     `json:"err_code"`
	ErrorMessage      string     `json:"err_msg"`
	TradeMerchantNo   string     `json:"trade_merchant_no"`
	MerchantOrderNo   string     `json:"merchant_order_no"`
	PlatformSerialNo  string     `json:"platform_serial_no"`
	ReceiverAccountNo string     `json:"receiver_account_no"`
	ReceiverName      string     `json:"receiver_name"`
	PaidAmount        FlexString `json:"paid_amount"`
	Fee               FlexString `json:"fee"`
	CompleteTime      string     `json:"complete_time"`
}

// BatchRemitResult is the signed batch summary. A successful submission is
// only an acceptance receipt. Query the original batch for final results.
type BatchRemitResult struct {
	Status          FlexString               `json:"batch_status,omitempty"` // 查询和通知
	SubmitStatus    FlexString               `json:"status,omitempty"`       // 仅提交应答
	MerchantBatchNo string                   `json:"merchant_batch_no"`
	PlatformBatchNo string                   `json:"platform_batch_no"`
	SuccessCount    FlexString               `json:"success_count"`
	SuccessAmount   FlexString               `json:"success_amount"`
	FailCount       FlexString               `json:"fail_count"`
	FailAmount      FlexString               `json:"fail_amount"`
	ProcessCount    FlexString               `json:"process_count"`
	ProcessAmount   FlexString               `json:"process_amount"`
	RequestCount    FlexString               `json:"request_count"`
	RequestAmount   FlexString               `json:"request_amount"`
	AcceptCount     FlexString               `json:"accept_count"`
	AcceptAmount    FlexString               `json:"accept_amount"`
	FeeSum          FlexString               `json:"fee_sum"`
	Details         []BatchRemitDetailResult `json:"details"`
}

// ValidateBatchRemit 在签名和发送前检查批次、产品、收款人和金额。
func ValidateBatchRemit(r BatchRemitRequest) error { return r.validate() }

func (r BatchRemitRequest) validate() error {
	if !batchRemitOrder.MatchString(r.MerchantBatchNo) || len(r.MerchantBatchNo) > 30 || len(r.Details) == 0 || len(r.Details) > 200 {
		return ErrInput
	}
	if r.CallbackURL != "" && (utf8.RuneCountInString(r.CallbackURL) > 140 || !validOrderURL(r.CallbackURL)) {
		return ErrInput
	}
	if !validRemitProduct(r.ProductCode, r.FirstProductCode) {
		return ErrInput
	}
	seen := make(map[string]struct{}, len(r.Details))
	for _, d := range r.Details {
		if err := d.validate(); err != nil {
			return err
		}
		if _, ok := seen[d.MerchantOrderNo]; ok {
			return ErrInput
		}
		seen[d.MerchantOrderNo] = struct{}{}
	}
	// 同步受理金额字段最长 15 位，含小数点和两位分。
	if total, err := batchRemitRequestAmount(r); err != nil || total > 99_999_999_999_999 {
		return ErrInput
	}
	return nil
}

func (d BatchRemitDetail) validate() error {
	if !remitDetailOrder.MatchString(d.MerchantOrderNo) || !remitText(d.ReceiverAccountNo, 0, true) || !remitText(d.ReceiverName, 0, true) || !validRemitAmount(d.PaidAmount) {
		return ErrInput
	}
	if d.ReceiverAccountType != "201" && d.ReceiverAccountType != "204" || !remitText(d.ReceiverBankChannelNo, 15, d.ReceiverAccountType == "204") {
		return ErrInput
	}
	if d.IsChecked != "201" && d.IsChecked != "202" || !validRemitUse(d.PaidUse) || !remitText(d.PaidDesc, 30, true) || !remitText(d.TradeMerchantNo, 15, false) {
		return ErrInput
	}
	return nil
}

// SubmitBatchRemit submits a V2.0 batch. It requires local RSA/AES keys
// because each detail has its own encrypted sensitive fields.
func (c *FastpayClient) SubmitBatchRemit(ctx context.Context, req BatchRemitRequest) (*BatchRemitResult, error) {
	if ctx == nil {
		return nil, ErrInput
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := req.validate(); err != nil || c == nil || c.security != nil {
		if err != nil {
			return nil, err
		}
		return nil, ErrInput
	}
	key := GetRandomString(16)
	if len(key) != 16 {
		return nil, errors.New("汇聚批量委托付款会话密钥生成失败")
	}
	data, err := c.batchRemitData(req, key)
	if err != nil {
		return nil, err
	}
	body, err := c.buildRequestBody(MethodBatchRemit, "2.0", data, key)
	if err != nil {
		return nil, err
	}
	resp, err := c.sendSigned(ctx, remitPath, MethodBatchRemit, data, body)
	if err != nil {
		return nil, err
	}
	result, err := parseBatchRemitResult(resp, req.MerchantBatchNo, MethodBatchRemit)
	if err != nil {
		return nil, err
	}
	if err := validateBatchRemitAcknowledgement(result, req); err != nil {
		return nil, err
	}
	return result, nil
}

// QueryBatchRemit queries the original immutable batch number.
func (c *FastpayClient) QueryBatchRemit(ctx context.Context, batchNo string) (*BatchRemitResult, error) {
	if c == nil || !batchRemitOrder.MatchString(batchNo) || len(batchNo) > 30 {
		return nil, ErrInput
	}
	resp, err := c.batchQuery(ctx, batchNo)
	if err != nil {
		return nil, err
	}
	return parseBatchRemitResult(resp, batchNo, MethodBatchRemitQuery)
}

func (c *FastpayClient) batchQuery(ctx context.Context, batchNo string) (*FastpayResp, error) {
	return c.DoRequestContext(ctx, remitPath, MethodBatchRemitQuery, "2.0", map[string]any{"merchant_batch_no": batchNo}, "")
}

// VerifyBatchRemitNotify verifies an asynchronous batch notification and
// binds it to the persisted original batch number.
func (c *FastpayClient) VerifyBatchRemitNotify(ctx context.Context, raw []byte, batchNo string) (*BatchRemitResult, error) {
	if c == nil || !batchRemitOrder.MatchString(batchNo) || len(batchNo) > 30 {
		return nil, ErrInput
	}
	resp, err := c.verified(ctx, raw)
	if err != nil {
		return nil, err
	}
	return parseBatchRemitResult(resp, batchNo, "")
}

func (c *FastpayClient) batchRemitData(req BatchRemitRequest, key string) (map[string]any, error) {
	details := make([]map[string]any, 0, len(req.Details))
	for _, d := range req.Details {
		account, err := AesECBEncrypt(d.ReceiverAccountNo, key)
		if err != nil {
			return nil, err
		}
		name, err := AesECBEncrypt(d.ReceiverName, key)
		if err != nil {
			return nil, err
		}
		item := map[string]any{
			"merchant_order_no": d.MerchantOrderNo, "receiver_account_no": account, "receiver_name": name,
			"receiver_account_type": d.ReceiverAccountType, "paid_amount": d.PaidAmount,
			"is_checked": d.IsChecked, "paid_desc": d.PaidDesc, "paid_use": d.PaidUse,
		}
		putIf(item, "trade_merchant_no", d.TradeMerchantNo)
		putIf(item, "receiver_bank_channel_no", d.ReceiverBankChannelNo)
		details = append(details, item)
	}
	data := map[string]any{"product_code": remitProduct(req.ProductCode), "merchant_batch_no": req.MerchantBatchNo, "details": details}
	putIf(data, "callback_url", req.CallbackURL)
	putIf(data, "first_product_code", req.FirstProductCode)
	return data, nil
}
