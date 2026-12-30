package alipay

import (
	"github.com/go-pay/gopay"
	"github.com/go-pay/gopay/alipay"
	"github.com/go-pay/xlog"
)

func TradeOrderSettle() {
	privateKey := examplePrivateKey()
	//初始化支付宝客户端
	//    appId：应用ID
	//    privateKey：应用秘钥
	//    isProd：是否是正式环境
	client, err := alipay.NewClient(exampleAppID(), privateKey, false)
	if err != nil {
		xlog.Error(err)
		return
	}
	//配置公共参数
	client.SetCharset("utf-8").
		SetSignType(alipay.RSA2)

	//请求参数
	bm := make(gopay.BodyMap)
	bm.Set("out_request_no", "201907301518083384")
	bm.Set("trade_no", "2019072522001484690549776067")

	var listParams []*alipay.RoyaltyDetailInfoPojo
	listParams = append(listParams, &alipay.RoyaltyDetailInfoPojo{
		RoyaltyType:  "transfer",
		TransOut:     "2088802095984694",
		TransOutType: "userId",
		TransInType:  "userId",
		TransIn:      "2088102363632794",
		Amount:       "0.01",
		Desc:         "分账给2088102363632794",
	})

	bm.Set("royalty_parameters", listParams)
	xlog.Debug("listParams:", bm.GetString("royalty_parameters"))

	//发起交易结算接口
	aliRsp, err := client.TradeOrderSettle(ctx, bm)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("aliRsp:", *aliRsp)
}
