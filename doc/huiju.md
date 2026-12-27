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

```go
raw, err := client.SinglePay(huiju.BodyMap{
    "merchantOrderNo": orderNo,
    "productCode":     "BANK_PAY_DAILY_ORDER",
    "paidAmount":      "0.01",
    "currency":        huiju.O人民币,
    "receiverAccountType": huiju.O对私账户,
})
```

`SinglePay`、`BatchPay` 和相关查询方法只负责通道协议。受理不代表到账，业务必须依据签名通知或查询结果推进资金状态。代付请求号、金额和收款账户应在业务侧持久化后再调用 SDK，SDK 不自动重试有不确定结果的资金请求。

## 状态边界

SDK 只负责汇聚协议层。它不负责以下业务语义

* 订单、充值、退款或提现的数据库状态机
* 回调幂等、入账和资金账本
* 自动重试、查单调度和风控决策
* 商户密钥的持久化和部署权限

调用方应把业务订单号、金额、商户身份和产品类型作为原始请求的一部分冻结，并在通知或查单验签之后再次核对。
