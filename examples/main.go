package main

import (
	"context"
	"os"

	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"github.com/go-pay/xlog"
)

func main() {
	appID := os.Getenv("GOPAY_ALIPAY_APP_ID")
	privateKey := os.Getenv("GOPAY_ALIPAY_PRIVATE_KEY")
	if appID == "" || privateKey == "" {
		xlog.Error("set GOPAY_ALIPAY_APP_ID and GOPAY_ALIPAY_PRIVATE_KEY to run this example")
		return
	}
	client, err := alipay.NewClient(appID, privateKey, false)
	if err != nil {
		xlog.Error(err)
		return
	}
	client.SetCharset("utf-8").SetSignType(alipay.RSA2).SetNotifyUrl("https://merchant.invalid/alipay/notify")
	bm := gopay.BodyMap{}
	bm.Set("out_order_no", "DEMO_ORDER").Set("out_request_no", "DEMO_REQUEST").Set("remark", "synthetic example")
	rs, err := client.FundAuthOperationCancel(context.Background(), bm)
	xlog.Infof("rs:%v, err:%+v", rs, err)
}
