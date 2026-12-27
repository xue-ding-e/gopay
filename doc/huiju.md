# 汇聚支付

`huiju` 包覆盖汇聚支付的聚合支付、退款、查单、关单、云闪付 App、快捷支付、网银、代付和人脸核身协议。各产品协议保留独立方法和客户端，业务可以按需要组合，网络策略也可以按产品隔离。

## 聚合支付

新接入优先使用当前 `tradeRt` 协议。

```go
client, err := huiju.NewClient(merchantNo, apiKey, true)
if err != nil {
    return err
}

client.SetHTTPClient(&http.Client{Timeout: 30 * time.Second})

prepay, err := client.AggregatePrepay(ctx, huiju.BodyMap{
    "p2_OrderNo":     orderNo,
    "p3_Amount":      "0.01",
    "p4_Cur":         "1",
    "p5_ProductName": "测试商品",
    "p6_ProductDesc": "测试描述",
    "p9_NotifyUrl":   notifyURL,
    "q1_FrpCode":     huiju.TradeType_Unionpay_Cashier,
    "qa_TradeMerchantNo": registeredMerchantNo,
})
```

`AggregatePrepay` 使用 V2.6 `tradeRt/uniPay` 入口，返回值只有在平台 HMAC、商户号、订单号、金额、币种和交易类型都匹配时才会交给调用方。`AggregateQuery` 使用当前 `tradeRt/queryOrder` 入口，并强制验证查单响应签名。

旧商户如果仍使用旧网关，可以继续使用 `UniPayApi`、`QueryOrder` 和 `Refund` 等兼容入口。新代码应明确选择当前 `tradeRt` 方法，避免在同一业务里混淆两套签名规则。

旧 `.action` 入口的签名和响应字段独立于 `tradeRt`。`UniPayApi` 使用文档规定的固定请求字段顺序，`Refund`、`QueryOrder` 和 `QueryRefund` 分别按各自响应字段顺序验签。SDK 只有在响应 HMAC、商户号、原订单号或退款订单号及金额核对通过后才返回金融结果。`OnlinePay` 返回的是网关启动页面，不能作为支付成功凭证。

## 退款和关单

```go
refund, err := client.AggregateRefund(ctx, orderNo, refundOrderNo, "0.01", "用户申请退款")
refundQuery, err := client.AggregateRefundQuery(ctx, refundOrderNo)
err = client.AggregateClose(ctx, orderNo, huiju.TradeType_Unionpay_Cashier)
```

退款申请的受理结果和最终退款状态分开处理。`AggregateRefundQuery` 用签名查单结果作为最终状态证据。`AggregateClose` 只处理未付款订单，不能用于取消协议支付或退款成功订单。网络超时或受理结果不明确时，业务层应查原订单，不能盲目重发。

## 聚合通知

V2.6.12 的收款、退款、资金解冻、平台退款分别调用 VerifyPaymentNotify、VerifyRefundNotify、VerifyUnfreezeNotify、VerifyPlatformRefundNotify。传入原始 GET 查询串（不含问号）、POST 表单或 JSON 字节。不要在传入前做 URL 解码。只使用签名字段，另行比对原单和已冻结的金额、产品、状态。退款通知 2.4 的 rf_RefundDiscountAmount 也参与验签。QueryFunds 用于查询发货管理订单资金状态。

聚合签验可使用 NewAggregateClient 注入 AggregateSecurity。NewAggregateMD5 和 NewAggregateRSA 提供本地实现，按账号约定选择，不能自动切换。旧版 V1.2 的 LegacyClose 走 .action，签名响应只回显商户号，必须随后查原单。当前 [官方接入资料](https://github.com/Joinpay-Official/hj-payment-skills) 的 tradeRt/closeOrder 单独走 AggregateClose。SubmitRefund 允许按需提供通知地址和资金账户。非生产模式须显式配置测试地址，默认不会向生产地址发送。

旧聚合支付通知可以用 `ParseJoinNotifyResult` 解析，再用 `VerifyPayResultSign` 验签。平台异步通知处理成功后应返回小写 `success`。验签通过以后，业务层仍然需要核对商户号、订单号、金额、币种和本地幂等状态。

## 快捷支付

快捷支付家族使用独立的 JSON envelope、RSA 签名和 AES 敏感字段加密，与旧聚合支付的 MD5/HMAC 表单协议不同。

```go
fastpay, err := huiju.NewFastpayClient(
    merchantNo,
    merchantPrivateKey,
    platformPublicKey,
    "",
)
if err != nil {
    return err
}

sms, err := fastpay.DirectPaySms(huiju.DirectPaySmsReq{
    OrderNo:     orderNo,
    Amount:      "0.01",
    ReqTime:     requestTime,
    OrderDesc:   "测试商品",
    PayerName:   payerName,
    IDType:      "1",
    IDNo:        idNo,
    BankCardNo:  cardNo,
    MobileNo:    mobile,
    CallbackURL: notifyURL,
})
```

支持的快捷能力包括以下内容

* `DirectPaySms` 和 `DirectSmsPay`，直接支付的发短信与短信确认
* `AgreementSignSms`、`AgreementGwSign`、`AgreementPay`、`AgreementPaySms`、`AgreementSmsPay` 和 `AgreementUnSign`，协议签约、协议支付和解约
* `Query`、`Refund` 和 `QueryFastpayRefund`，快捷订单和退款查询
* `NetbankPrePayParams` 和 `NetbankQuery`，网银预下单表单与查单
* `FaceApply`、`FaceQuery` 和 `VerifyFaceCallback`，人脸核身申请、查询和通知验签
* `VerifyNotify`，快捷支付响应或异步通知的统一验签入口

快捷协议的敏感字段只在方法内部用于 AES 加密，`sec_key` 使用平台 RSA 公钥加密。响应验签会使用收到的 JSON 字段值重建签名串，不会先把数据重新序列化成另一种字面形式。

## 代付

旧版 104–108 协议通过 SinglePay、SinglePayQuery、BatchPay、BatchPayQuery、AccountBalanceQuery、AdvanceQuery 调用。示例见 [payout_test.go](../huiju/payout_test.go)。金额以元表示，保留两位小数。代付请求号和批次号为 12 到 25 位字母数字，批量明细保持提交顺序。请求总金额、笔数、每条的报备号与原订单号均需按文档填写。不得把商户号或签名交给外部用户传入。

SDK 会验证响应签名和商户、订单或批次。返回的原始字节可能含未签扩展字段，仅以协议签名序列中的字段作为依据。读取业务状态前另行检查 statusCode、原金额、收款身份、状态及错误码。VerifyLegacyPayoutNotify 用于 104 单笔代付通知，该通知有独立的 JSON 应答。代付请求不能按网络超时自动重发。

## 快捷签验服务

按商户签约配置选择 2（RSA）或 3（RSA2，SHA-512）。`NewFastpayWithSecurity` 接收与商户及算法绑定的 `FastpaySecurity`。在独立签验进程中可用 `NewFastpayRSA` 创建本地实现。`SealFastpay` 负责加密敏感字段、封装会话密钥并签名，`OpenFields` 在按白名单解密前重新验签。网关进程无需持有 RSA 私钥或 AES 明文密钥。调用方仍应保护传入的持卡人资料和一次性验证码。

使用 `fastpay.WithContext(ctx)` 给签约、发短信、确认、支付、退款和查询分别设置期限。按路由调用 `VerifyPaymentNotify`、`VerifyRefundNotify`、`VerifyAgreementNotify`、`VerifyFaceCallback`。前两类结果分别看 order_status、refund_status，不能混用。先绑定商户、原单、产品、金额和状态，持久化后再返回对应的应答。`AcceptOK` 只判断同步受理码。详见 [合成报文测试](../huiju/fastpay_notify_test.go)。

## 委托付款 V2.0.1

此版走 `/remit`，报文版本为 `2.0`。用 `FastpayClient.SubmitRemit(ctx, instruction)` 提交一次，`201` 仅表示受理。`QueryRemit` 和 `VerifyRemitNotify` 均传入已冻结的同一份指令。查单请求只发送原订单标识和可选报备商户号。终态核对加密收款人、卡号、金额和平台流水，不把明文带回结果。通过 `WithTransport` 为此产品设置独立网络出口，不允许失败后换出口补发。调用示例见 [remit_test.go](../huiju/remit_test.go)。
