# 易宝支付（YOP）

`yeepay` 包封装易宝开放平台的请求签名、平台响应验签、异步通知数字信封解密与常用支付产品调用。底层使用易宝官方 `yop-go-sdk`，业务代码只需要依赖 GoPay 的 `yeepay` 包。

## 初始化

```go
client, err := yeepay.NewClient(
    appKey,
    merchantNo,
    parentMerchantNo,
    merchantPrivateKey,
    platformPublicKey,
    serverRoot,
)
if err != nil {
    return err
}
```

`parentMerchantNo` 为空时回退为 `merchantNo`。商户私钥同时兼容 PKCS#8 PEM 和易宝后台复制的裸 Base64 内容。`platformPublicKey` 为空时使用官方 SDK 内置的平台公钥。`serverRoot` 为空时使用官方生产网关，联调时可以传入受控的网关地址。

生产环境应显式管理 HTTP 客户端和超时策略。客户端会在每次调用前复制 HTTP policy，再绑定调用方 context，不会修改 GoPay 或官方 SDK 的全局 HTTP 客户端。

```go
client.SetHttpClient(&http.Client{
    Timeout: 30 * time.Second,
})
```

## 统一的低层请求入口

易宝不同产品的字段集合差异较大，因此保留了细粒度的原始参数入口。SDK 会负责注入应用和商户身份、请求签名、平台响应验签、`result` 节点解析和业务码判断。

```go
result, err := client.PostForm("/rest/v1.0/cashier/unified/order", map[string]string{
    "orderId":     orderID,
    "orderAmount": "0.01",
    "goodsName":   "测试商品",
    "notifyUrl":   notifyURL,
})
if err != nil {
    var businessErr *yeepay.BusinessError
    if errors.As(err, &businessErr) {
        // 业务被易宝拒绝。result 仍保留原始 result 节点，便于记录受控证据。
    }
    return err
}
```

`PostForm` 和 `GetQuery` 不会自动重试、切换商户或切换支付产品。网络结果不明确时，业务层应使用原订单号查单，不能盲目重发可能已经受理的请求。

## 强制验签查单

普通请求入口遵循官方 SDK 的通用响应处理。对于会驱动账务收尾、自动结算或恢复流程的查单，应使用强制验签入口。

```go
result, err := client.QueryOrderVerifiedContext(ctx, orderID)
```

缺少平台签名、平台签名无效、响应订单号不匹配或业务码失败都会返回错误。这个入口不会把未验签的响应交给调用方。

## 异步通知

易宝通知的 `response` 是数字信封。`DecryptNotify` 会使用商户私钥解出 AES 密钥，解密明文，并使用平台公钥验签。支付结果通知和退款结果通知共用同一个解密入口，调用方根据业务路由将明文解析成对应结构。

```go
plain, err := client.DecryptNotify(form.Get("response"))
if err != nil {
    return err
}
```

验签通过以后，业务层仍然需要核对商户号、父商户号、订单号、金额和当前业务状态。SDK 不负责入账、订单状态迁移或幂等处理。

## 企业付款

```go
accepted, err := client.CreatePayout(map[string]string{
    "requestNo":           requestNo,
    "orderAmount":         "0.01",
    "receiveType":         "REAL_TIME",
    "receiverAccountNo":   receiverAccountNo,
    "receiverAccountName": receiverAccountName,
    "bankAccountType":     "DEBIT_CARD",
    "receiverBankCode":    bankCode,
})
```

`CreatePayout` 返回 `UA00000` 只表示易宝受理请求。到账状态必须通过异步通知或 `QueryPayout` / `QueryPayoutVerifiedContext` 获取。SDK 不会在受理不确定时自动补发付款。

## 其他能力

* `AccountPreparation` 和 `CreateIndividualPayout` 用于易宝已经开通的账户及个体商户产品。
* `CreateDFDFPayout` 和 `QueryDFDFPayout` 保留 WTJS/RJT 产品的显式调用入口。
* `QueryCardBIN` 只接受 6 至 32 位数字，并返回银行编码、银行名称和借记卡/贷记卡类型。
* `FetchCashierQRCodeURL` 用 PC User-Agent 换取收银台的 `newpc` token，再请求主扫收款链接。这个收银台配套接口不是 YOP 签名 API，业务层应始终保留正式收银台链接作为降级路径。

## 状态边界

SDK 只负责易宝协议层。它不负责以下业务语义：

* 订单、充值、退款或提现的数据库状态机
* 金额单位从业务分转换为易宝元字符串
* 回调幂等、入账和资金账本
* 自动重试、查单调度和风险决策
* 支付密钥的持久化和部署权限

这样可以让 GoPay 在后续拆分网络 IO、验签服务和业务服务时保持调用边界稳定。
