# 汇付支付协议矩阵

GoPay `huifu` 使用汇付官方 BSPay SDK 作为协议依赖，同时自己维护 HTTP 策略、响应大小、原始 `data` 验签和商户身份核对。

## 配置与协议边界

| 项目 | 规则 |
| --- | --- |
| 商户身份 | `ProductID`、`SysID`、汇付商户号 |
| 签名模式 | RSA，明确开通国密时使用 SM2 |
| 请求模型 | 官方 SDK 结构体加 `ExtendInfos` |
| 响应证据 | `Response.DataRaw` 保留原始 JSON，数字用 `json.Number` |
| 网络 | 每个客户端可注入独立 `http.Client` 和 context |
| Endpoint 边界 | 自定义网关必须通过 HTTPS/回环校验，路径不允许查询串、片段或路径穿越 |
| 回包身份 | 核对外层及签名内回显的 `sys_id` 和 `product_id`，交易身份使用 `huifu_id` |
| 不做的事 | 不写业务订单，不做自动重试，不把受理当成到账 |

## 当前能力矩阵

| 能力 | GoPay 方法 | 业务核对 |
| --- | --- | --- |
| 聚合下单 | `JSPay` | 商户、请求日期、请求流水、金额、支付产品 |
| 扫码查单 | `ScanpayQuery` | 原请求日期、请求流水、汇付流水、状态 |
| 扫码退款 | `ScanpayRefund` | 原订单、退款流水、退款金额和商户 |
| 退款查询 | `ScanpayRefundQuery` | 原退款请求与最终状态 |
| 关闭订单 | `ScanpayClose` | 仅未完成原订单 |
| 网银查单 | `OnlinePaymentQuery` | 原请求和产品 |
| 托管快捷 | `QuickpayFrontpay` | 页面调起结果不是到账证据 |
| 卡基快捷 | `QuickpaySmsSend`、`QuickpayPay` | 绑卡身份、短信状态、原金额 |
| 一键绑卡 | `OnekeyCardbind` | 绑卡关系和商户 |
| 代扣绑卡 | `WithholdApply` | 协议关系和原请求 |
| 解约和绑卡查询 | `QuickbuckleUnbind`、`QuickbuckleQuery` | 原协议号和商户 |
| 回调 | `VerifyCallback`、`VerifyFormCallback` | `resp_data` 原文、签名、签名内业务码、`huifu_id` |

```mermaid
sequenceDiagram
    participant B as 业务
    participant H as GoPay huifu
    participant P as 汇付平台
    B->>H: 请求日期、请求流水、金额和产品
    H->>H: BuildRequest 合并扩展字段并签名
    H->>P: HTTP 请求
    P-->>H: 原始响应 data 和签名
    H->>H: VerifyResponse 保留 data 原文并验签
    H-->>B: 已认证响应证据
```

## 原始 JSON 验签

回调和同步响应中的 `data` 可能包含金额尾零、嵌套 JSON 和扩展字段。验签前不能把 `data` 解析到 `map[string]any` 后重新序列化。调用 `VerifyDataSignature` 或 `VerifyCallback` 时直接传原始响应字节，业务再核对原订单和金额。

```mermaid
flowchart TD
    A[收到响应或回调] --> B[限制原始 body 大小]
    B --> C[取出原始 resp_data]
    C --> D[按平台字段验签]
    D -->|失败| X[拒绝，不读取金融字段]
    D -->|通过| E[保留 json.Number 和原始数据]
    E --> F[核对签名内商户和已保存的原请求]
    F --> G[业务幂等并按原单查证]
```

## 金额和状态

汇付不同产品的金额字段可能是元字符串或扩展字段。SDK 保留原始字面量，业务层统一按当前支付契约转换一次。同步受理码、支付状态、退款状态和结算状态要分开处理。

- 下单成功表示拿到支付参数
- 关单成功表示平台接受关单操作
- 退款受理成功表示退款请求被接受
- 回调或查单终态才可以更新资金状态
- 网络超时必须使用原请求号查单

## 官方依赖问题审查

官方 [`bspay-go-sdk`](https://github.com/huifurepo/bspay-go-sdk) 的开放 Issue 涉及 logger 暴露、923 状态错误和 pkg.go.dev 文档。GoPay 因此不使用它的默认全局日志和 HTTP 行为作为业务边界。官方 SDK 升级时必须重新运行 `huifu` 的签名、响应体、身份和回调 fixture。
