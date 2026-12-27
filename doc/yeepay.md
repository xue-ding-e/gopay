# 易宝支付（YOP）

本包按 YOP v3 RSA2048 协议签名，使用易宝 Go SDK v1.4.49 的网关和默认公钥常量。请求参数、鉴权头和返回值对照[官方 SDK](https://github.com/yop-platform/yop-go-sdk)及[开放平台](https://open.yeepay.com/api)维护。没有进程级日志钩子。

## 密钥和网络

本地模式使用 `NewClient(appKey, merchantNo, parentMerchantNo, privateKey, platformKey, gateway)`，商户私钥支持 PKCS#1 或 PKCS#8，公钥支持 PKIX 或 PKCS#1，均可用 PEM 或 Base64 DER。空父商编沿用商户号，空网关使用官方生产地址，空平台公钥使用官方 SDK 固定的公钥。证书轮换时应显式设置平台公钥并构造新客户端。

密钥服务模式使用 `NewClientWithSecurity(Config{...}, security)`。密钥服务实现 `Security`，在受控进程内调用 `NewRSA`。它负责签名、平台验签、解密并验签通知。固定公钥模式只信任该公钥。按序列号轮换时，在受信服务校验序列号及商户范围。

`BuildRequest` 构造已签请求且不发送，`VerifyResponse` 核实完整同步信封。分步使用时仍需按原单验证产品码及身份。`SetHttpClient` 仅在并发使用前配置，`WithHttpClient` 创建实例副本。禁止重定向，响应和回调上限 1 MiB。每个调用最多发起一次 SDK 请求。

## 查单和通知

~~~go
result, err := client.QueryOrderVerifiedContext(ctx, orderID)
if err != nil {
    return err
}
var row yeepay.PaymentNotification
if err = json.Unmarshal(result, &row); err != nil {
    return err
}
~~~

`QueryOrderVerifiedContext` 校验平台签名、网关状态、商户、原单、OPR00000 和非空状态。企业付款查询按 `requestNo` 与 UA00000 核实。父商编有回显时必须相符。支付、退款、代付的成功码不同。商户还要逐项核对保存的原始金额、币种、平台流水、支付产品及最终状态。代付必须优先检查 `isReversed`。

将原始 POST 表单字节分别交给 `VerifyPaymentNotify`、`VerifyRefundNotify`、`VerifyPayoutNotify`。它们区分通知类型，核对应用与签名内的商户，拒绝重复字段。只在原单核对、持久化与幂等处理完成后回复 HTTP 200 和大写 `SUCCESS`。不得记录表单原文或明文。`DecryptNotify` 只处理单个 response 值，不包含外层应用核验。

## 通用请求

`PostFormContext` 和 `GetQueryContext` 接受固定 API 路径与原始字符串参数，不替调用方选择或填入产品业务参数。网关签名必需，渠道未提供有效签名时返回错误，不可作为自动入账凭据。已签名的渠道拒绝可以用 `errors.As` 识别 `*BusinessError`，详情仅限受控诊断。通用接口不推断没有业务码的产品终态。
