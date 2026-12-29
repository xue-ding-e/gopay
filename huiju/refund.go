package huiju

import (
	"context"
	"net/url"
	"unicode/utf8"
)

// 聚合支付 2.3 的同步应答字段顺序与 V2.6.12 表 4-8 相同。
// 2.4 请求的同步应答表仍标 2.3，不能据此改变后续查询或通知版本。
var refundResponseFields = []string{
	"r0_Version", "r1_MerchantNo", "r2_OrderNo", "r3_RefundOrderNo", "r4_RefundAmount",
	"r5_RefundTrxNo", "ra_Status", "rb_Code", "rc_CodeMsg", "re_FundsAccount",
}

// RefundRequest 是聚合退款的原单信息。Amount 使用元，保留两位小数。
type RefundRequest struct {
	OrderNo      string
	RefundNo     string
	Amount       string
	Reason       string
	NotifyURL    string
	FundsAccount string
}

// AggregateRefund 使用 2.4 提交一次退款。到账结果由通知或单笔查询确认。
func (c *JoinClient) AggregateRefund(ctx context.Context, order, refund, amount, reason string) (OrderQueryEvidence, error) {
	return c.SubmitRefund(ctx, RefundRequest{OrderNo: order, RefundNo: refund, Amount: amount, Reason: reason})
}

// SubmitRefund 提交 2.4 退款，允许指定通知地址和退款资金账户。
func (c *JoinClient) SubmitRefund(ctx context.Context, req RefundRequest) (OrderQueryEvidence, error) {
	return c.submitRefund(ctx, req, "2.4")
}

// SubmitRefundV23 按 2.3 协议提交退款。该版本要求提供通知地址。
func (c *JoinClient) SubmitRefundV23(ctx context.Context, req RefundRequest) (OrderQueryEvidence, error) {
	return c.submitRefund(ctx, req, "2.3")
}

func validRefundNo(no string) bool {
	return len(no) <= 30 && aggregateOrder.MatchString(no)
}

func validRefundState(status, code string) bool {
	switch status {
	case RefundQueryStatusSuccess, RefundQueryStatusProcessing:
		return code == "100"
	case RefundQueryStatusFailed:
		return code != "" && code != "100"
	default:
		// 未查到退款等业务错误可没有退款状态，不能当作退款失败。
		return status == "" && code != "" && code != "100"
	}
}

// Validate 按请求版本校验聚合退款资料，不触发签名或网络操作。
func (req RefundRequest) Validate(version string) error {
	if version != "2.3" && version != "2.4" || version == "2.3" && req.NotifyURL == "" {
		return ErrInput
	}
	if req.FundsAccount != "" && req.FundsAccount != "SETTLED" && req.FundsAccount != "ADVANCE" {
		return ErrInput
	}
	if !aggregateOrder.MatchString(req.OrderNo) || !validRefundNo(req.RefundNo) || req.OrderNo == req.RefundNo {
		return ErrInput
	}
	if !requestAmount.MatchString(req.Amount) || aggregateCents(req.Amount) == "" ||
		!utf8.ValidString(req.Reason) || utf8.RuneCountInString(req.Reason) > 400 ||
		req.NotifyURL != "" && !validOrderURL(req.NotifyURL) {
		return ErrInput
	}

	return nil
}

func (c *JoinClient) submitRefund(ctx context.Context, req RefundRequest, version string) (OrderQueryEvidence, error) {
	if c == nil {
		return nil, ErrInput
	}
	if err := req.Validate(version); err != nil {
		return nil, err
	}
	var form = url.Values{
		"p0_Version": {version}, "p1_MerchantNo": {c.MerchantNo}, "p2_OrderNo": {req.OrderNo},
		"p3_RefundOrderNo": {req.RefundNo}, "p4_RefundAmount": {req.Amount},
	}
	if req.Reason != "" {
		form.Set("p5_RefundReason", req.Reason)
	}
	if req.NotifyURL != "" {
		form.Set("p6_NotifyUrl", req.NotifyURL)
	}
	if req.FundsAccount != "" {
		form.Set("pa_FundsAccount", req.FundsAccount)
	}
	r, err := c.verifiedTradeRt(ctx, "refund", form, refundResponseFields)
	if err != nil {
		return nil, err
	}
	if r["r0_Version"] != version && !(version == "2.4" && r["r0_Version"] == "2.3") {
		return nil, ErrIdentity
	}
	if r["r2_OrderNo"] != req.OrderNo || r["r3_RefundOrderNo"] != req.RefundNo ||
		aggregateCents(r["r4_RefundAmount"]) != aggregateCents(req.Amount) ||
		req.FundsAccount != "" && r["re_FundsAccount"] != req.FundsAccount {
		return nil, ErrIdentity
	}
	if !validRefundState(r["ra_Status"], r["rb_Code"]) || r["ra_Status"] == RefundQueryStatusSuccess && r["r5_RefundTrxNo"] == "" {
		return nil, ErrIdentity
	}
	return r, nil
}
