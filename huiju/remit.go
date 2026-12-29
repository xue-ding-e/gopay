package huiju

import (
	"context"
	"crypto/hmac"
	"encoding/json"
	"errors"
	"net/url"
	"unicode/utf8"
)

const (
	MethodRemit      = "pay.singlePay"
	MethodRemitQuery = "pay.singlePayQuery"
	remitPath        = "/remit"
)

// RemitRequest uses the net amount in yuan. The account and name are sealed
// by the configured key service. Review is explicitly required.
type RemitRequest struct {
	OrderNo, Amount                                                   string
	AccountNo                                                         string `json:"-"`
	Name                                                              string `json:"-"`
	AccountType, Branch, Description, Use, CallbackURL, TradeMerchant string
}

type RemitResult struct {
	OrderNo       string     `json:"merchant_order_no"`
	Status        FlexString `json:"status"`
	PlatformNo    string     `json:"platform_serial_no"`
	Amount        FlexString `json:"paid_amount"`
	Fee           FlexString `json:"fee"`
	CompletedAt   string     `json:"complete_time"`
	TradeMerchant string     `json:"trade_merchant_no"`
	ErrorCode     string     `json:"err_code"`
}

// RemitError preserves the signed acceptance codes without exposing a bank message.
type RemitError struct{ ResponseCode, BusinessCode string }

func (e *RemitError) Error() string { return "joinpay: remit request not confirmed" }

// ValidateRemit validates one V2 remit instruction without signing or sending
// a request. It is intended for offline tools and CI checks.
func ValidateRemit(request RemitRequest) error { return request.validate() }

func (r RemitRequest) validate() error {
	if !aggregateOrder.MatchString(r.OrderNo) || len(r.OrderNo) > 30 || !requestAmount.MatchString(r.Amount) || len(r.Amount) > 13 || aggregateCents(r.Amount) == "" || r.AccountNo == "" || r.Name == "" {
		return ErrInput
	}
	if r.AccountType != "201" && r.AccountType != "204" || r.AccountType == "204" && r.Branch == "" || len(r.Branch) > 15 || r.Description == "" || utf8.RuneCountInString(r.Description) > 30 {
		return ErrInput
	}
	switch r.Use {
	case "201", "202", "203", "204", "205", "206", "207", "208", "209", "210", "211":
	default:
		return ErrInput
	}
	if r.CallbackURL != "" {
		u, err := url.Parse(r.CallbackURL)
		if err != nil || !validOrderURL(r.CallbackURL) || len(r.CallbackURL) > 140 || u.RawQuery != "" {
			return ErrInput
		}
	}
	return nil
}

// SubmitRemit sends one V2 instruction. Status 201 acknowledges receipt only.
func (c *FastpayClient) SubmitRemit(ctx context.Context, x RemitRequest) (*RemitResult, error) {
	if err := x.validate(); err != nil {
		return nil, err
	}
	data := map[string]any{"merchant_order_no": x.OrderNo, "product_code": ProductCodeDailyOrder, "receiver_account_type": x.AccountType,
		"paid_amount": x.Amount, "is_checked": "201", "paid_desc": x.Description, "paid_use": x.Use}
	putIf(data, "trade_merchant_no", x.TradeMerchant)
	putIf(data, "callback_url", x.CallbackURL)
	putIf(data, "receiver_bank_channel_no", x.Branch)
	r, err := c.protected(ctx, remitPath, MethodRemit, "2.0", data, map[string]string{"receiver_name": x.Name, "receiver_account_no": x.AccountNo})
	if err != nil {
		return nil, err
	}
	return c.remitResult(ctx, r, MethodRemit, x)
}

// QueryRemit compares terminal receipts against the frozen instruction. It
// sends only the order ID and reporting merchant to the provider.
func (c *FastpayClient) QueryRemit(ctx context.Context, x RemitRequest) (*RemitResult, error) {
	if err := x.validate(); err != nil {
		return nil, err
	}
	data := map[string]any{"merchant_order_no": x.OrderNo}
	putIf(data, "trade_merchant_no", x.TradeMerchant)
	r, err := c.DoRequestContext(ctx, remitPath, MethodRemitQuery, "2.0", data, "")
	if err != nil {
		return nil, err
	}
	return c.remitResult(ctx, r, MethodRemitQuery, x)
}

// VerifyRemitNotify checks the notification against a stored instruction.
// An incoming ID may only be used as a lookup hint until this check succeeds.
func (c *FastpayClient) VerifyRemitNotify(ctx context.Context, raw []byte, x RemitRequest) (*RemitResult, error) {
	if err := x.validate(); err != nil {
		return nil, err
	}
	r, err := c.verified(ctx, raw)
	if err != nil {
		return nil, err
	}
	return c.remitResult(ctx, r, "", x)
}

func (c *FastpayClient) remitResult(ctx context.Context, r *FastpayResp, op string, x RemitRequest) (*RemitResult, error) {
	if r.Method != "" && r.Method != op || op == "" && r.RespCode != "" {
		return nil, ErrIdentity
	}
	if r.BizCode != "JS000000" || op != "" && !r.AcceptOK() {
		return nil, &RemitError{r.RespCode, r.BizCode}
	}
	var out RemitResult
	if json.Unmarshal([]byte(r.DataRaw), &out) != nil || out.OrderNo != x.OrderNo || out.TradeMerchant != x.TradeMerchant {
		return nil, ErrIdentity
	}
	if out.Amount != "" && aggregateCents(string(out.Amount)) != aggregateCents(x.Amount) {
		return nil, ErrIdentity
	}
	if out.ErrorCode == "300002011" || out.ErrorCode == "300002015" || out.ErrorCode == "300003017" {
		return nil, errors.New("joinpay: unresolved remit result")
	}
	if op == MethodRemit {
		if out.Status != "201" || out.ErrorCode != "" || out.PlatformNo != "" || out.Amount != "" {
			return nil, errors.New("joinpay: ambiguous remit acknowledgement")
		}
		return &out, nil
	}
	switch out.Status {
	case "204", "205", "208":
		if out.PlatformNo == "" || out.Amount == "" {
			return nil, ErrIdentity
		}
		sensitive, err := c.DecryptFields(ctx, []byte(r.Raw), "receiver_account_no", "receiver_name")
		if err != nil || !hmac.Equal([]byte(x.AccountNo), []byte(sensitive["receiver_account_no"])) || !hmac.Equal([]byte(x.Name), []byte(sensitive["receiver_name"])) {
			return nil, ErrIdentity
		}
	case "201", "202", "203", "210", "211", "212", "213", "214":
		if op == "" {
			return nil, ErrIdentity
		}
	default:
		return nil, ErrIdentity
	}
	return &out, nil
}
