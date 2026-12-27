package huifu

import "context"

func (c *Client) JSPay(ctx context.Context, req JSPayRequest) (*Response, error) {
	return c.Execute(ctx, JSPayPath, req)
}

func (c *Client) ScanpayQuery(ctx context.Context, req ScanpayQueryRequest) (*Response, error) {
	return c.Execute(ctx, ScanpayQueryPath, req)
}

func (c *Client) ScanpayRefund(ctx context.Context, req ScanpayRefundRequest) (*Response, error) {
	return c.Execute(ctx, ScanpayRefundPath, req)
}

func (c *Client) ScanpayRefundQuery(ctx context.Context, req ScanpayRefundQueryRequest) (*Response, error) {
	return c.Execute(ctx, ScanpayRefundQueryPath, req)
}

func (c *Client) ScanpayClose(ctx context.Context, req ScanpayCloseRequest) (*Response, error) {
	return c.Execute(ctx, ScanpayClosePath, req)
}

func (c *Client) OnlinePaymentQuery(ctx context.Context, req OnlinePaymentQueryRequest) (*Response, error) {
	return c.Execute(ctx, OnlinePaymentQueryPath, req)
}

func (c *Client) QuickpayFrontpay(ctx context.Context, req QuickpayFrontpayRequest) (*Response, error) {
	return c.Execute(ctx, QuickpayFrontpayPath, req)
}

func (c *Client) QuickpaySmsSend(ctx context.Context, req QuickpaySmsSendRequest) (*Response, error) {
	return c.Execute(ctx, QuickpaySmsSendPath, req)
}

func (c *Client) QuickpayPay(ctx context.Context, req QuickpayPayRequest) (*Response, error) {
	return c.Execute(ctx, QuickpayPayPath, req)
}

func (c *Client) OnekeyCardbind(ctx context.Context, req OnekeyCardbindRequest) (*Response, error) {
	return c.Execute(ctx, OnekeyCardbindPath, req)
}

func (c *Client) WithholdApply(ctx context.Context, req WithholdApplyRequest) (*Response, error) {
	return c.Execute(ctx, WithholdApplyPath, req)
}

func (c *Client) QuickbuckleUnbind(ctx context.Context, req QuickbuckleUnbindRequest) (*Response, error) {
	return c.Execute(ctx, QuickbuckleUnbindPath, req)
}

func (c *Client) QuickbuckleQuery(ctx context.Context, req QuickbuckleQueryRequest) (*Response, error) {
	return c.Execute(ctx, QuickbuckleQueryPath, req)
}

func (c *Client) IndividualBasicData(ctx context.Context, req IndividualBasicDataRequest) (*Response, error) {
	return c.Execute(ctx, IndividualBasicDataPath, req)
}
