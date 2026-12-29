# 首信易支付协议矩阵

这里统一使用“首信易”，Go 包名为 `shouxinyi`。Provider 负责首信易协议和加解密，业务层负责订单、回调幂等和资金记账。

## 协议封装

| 阶段 | SDK 行为 | 必须核对 |
| --- | --- | --- |
| 请求 | 生成 AES 会话密钥，RSA 加密 `encryptKey`，对请求 JSON 加密并签名 | 商户号、服务商号、requestId |
| 响应 | 解密 JSON，验签 hmac，分类业务错误 | 商户身份、订单号、状态、金额 |
| Endpoint | 只允许 HTTPS 或受控回环测试地址，API 路径不含查询串、片段和路径穿越 | 防止密文和签名请求发往非预期地址 |
| 支付回调 | `VerifyCallback` 解密和验签 | 原支付订单、金额、币种、幂等状态 |
| 代付回调 | `VerifyTransferCallback` 解密和验签 | 原代付 requestId、金额、币种、交易流水和终态。通知不回显收款账户 |

```mermaid
sequenceDiagram
    participant B as 业务
    participant S as GoPay shouxinyi
    participant P as 首信易
    B->>S: 结构化请求
    S->>S: 生成 AES key
    S->>S: RSA 加密 encryptKey
    S->>S: AES-ECB/PKCS7 加密 body
    S->>P: merchantId、partnerId、encryptKey、data
    P-->>S: 加密响应和 hmac
    S->>S: RSA 解出 AES key
    S->>S: 解密并验签原始 hmac
    S-->>B: 已认证协议结果
```

## 能力矩阵

| 能力 | 模型或方法 | 业务结果 |
| --- | --- | --- |
| 统一收单 | `ValidatePay`、`Pay` | 支付参数受理，不代表到账 |
| 订单查询 | `QueryOrder`、`QueryOrderDetail` | 按原 requestId 查状态、核对整数分金额 |
| 取消订单 | `CancelOrder` | 接口调用成功后另查原订单终态 |
| 退款申请 | `ValidateRefund`、`Refund` | 绑定原支付流水和独立退款请求号，受理后另查证 |
| 退款查询 | `QueryRefund`、`QueryRefundDetail` | 按退款请求号查询，核对申请金额 |
| 退款回调 | `VerifyRefundCallback` | 仅接受已保存退款请求的终态 |
| 分账模型 | `SplitOrder`、相关响应模型 | 按平台返回的分账证据对账 |
| 单笔代付 | `SingleTransfer` | 提交受理，不代表到账 |
| 代付查询 | `SingleTransferQuery` | 按原 requestId 查询 |
| 支付回调 | `VerifyCallback` | 解密、验签、身份绑定 |
| 代付回调 | `VerifyTransferCallback` | 解密、验签、requestId 绑定 |

## 退款单号和状态

下表按统一收单资料中的订单、订单查询、订单取消、退款、退款查询五张接口表分别核对。所有路径均相对于 `https://apis.5upay.com`，产品地址不混用。

| 路径 | 商户请求号 | 其他关键字段 | 状态含义 |
| --- | --- | --- | --- |
| `/onlinePay/order` | 支付号 A | `orderAmount`、`orderCurrency`、商品、付款人、通知和回跳地址 | `SUCCESS` 为受理，`REDIRECT` 需拉起页面或小程序，`FAILED` 为失败 |
| `/onlinePay/query` | A | 保存支付流水 S，即 `serialNumber` | `INIT`、`SUCCESS`、`FAILED`、`CANCEL` |
| `/onlinePay/cancelOrder` | A | 不传平台流水替代 A | `SUCCESS`、`FAILED` 仅为取消接口结果 |
| `/onlinePay/refund` | 新退款号 B | `orderId=S`，`amount` 为退款分金额 | 同步成功为受理，返回的流水是退款交易流水 |
| `/onlinePay/refundQuery` | B | 校验退款 `amount`、`currency` 和退款流水 | `INIT`、`SUCCESS`、`FAILED` |

```mermaid
sequenceDiagram
    participant B as 接入方
    participant S as GoPay
    participant P as 首信易
    B->>S: Pay 支付号 A
    S->>P: 统一收单
    P-->>S: SUCCESS 或 REDIRECT
    B->>S: QueryOrderDetail 支付号 A 和支付金额
    S->>P: 查询 A
    P-->>S: 已支付和支付流水 S
    S-->>B: 核对支付金额后保存 S
    B->>S: Refund 退款号 B 原支付流水 S
    S->>P: 提交退款
    P-->>S: 已受理
    P-->>B: 退款通知
    B->>S: VerifyRefundCallback 核对 B 和退款金额
    B->>S: QueryRefundDetail 按 B 查证
    S->>P: 查询 B
    P-->>S: 退款状态及退款流水
    S-->>B: 通过验签和身份核对的结果
```

`ERROR` 按异常响应处理，可能缺少签名，只能作为诊断信息。退款和代付的通知可能具有完全相同的字段。按已配置的独立通知地址进入对应验签方法，分开保存各产品的请求号和流水。若缺少已保存的原单、金额或产品依据，先按原请求号查证。不要依次尝试不同产品的验签方法来推断交易种类。

## 银行退票通知

资料为首信易代付 API 及提现 API 各自的《退票通知》。商户向首信易另行登记接收地址。银行曾返回成功但收款人未到账时，平台可能在 T+1 对账后发送退票，原支付单据需要独立核查。回执字段 `status=SUCCESS` 指退票成功。

| 专用路由 | 向 GoPay 提供的原平台流水 | 方法 |
| --- | --- | --- |
| 代付退票 | `serialNumber` | `VerifyTransferReturnCallback` |
| 提现退票 | `orderId` | `VerifyWithdrawReturnCallback` |

两个入口都解密原始通知并验签，核对商户、回显的服务商、`requestId`、平台流水、`amount` 分金额与 `currency=CNY`。混有其他产品字段、同时带两种平台流水或无法辨明退票原因时返回错误。普通代付和退款通知拒绝 `reason` 字段。缺少 `reason` 时，代付退票可能与普通成功通知形状相同，不能依靠字段推断路由。退票原因可能含银行或个人信息，不应转发到公共日志。

~~~mermaid
sequenceDiagram
    participant P as 首信易
    participant C as 接入方
    participant G as GoPay
    P-->>C: 原代付或提现的终态通知
    C->>G: 按原产品验签
    G-->>C: 核对结果并保存原平台流水
    opt 后续银行退票
        P-->>C: 专用退票通知地址
        C->>G: 原始加密通知和已有交易记录
        G-->>C: 已核对的退票结果或错误
        C->>C: 原单与退票分别幂等处理
    end
~~~

[独立签名和交叉拒绝回归](../shouxinyi/return_test.go)

## 回调流程

```mermaid
flowchart TD
    A[收到 HTTP 回调] --> B[读取 encryptKey header]
    B --> C[RSA 解密 AES key]
    C --> D[AES 解密 data]
    D --> E[按原字段重建 hmac]
    E -->|失败| X[拒绝并返回失败]
    E -->|通过| F[核对商户、requestId、订单和金额]
    F --> G[业务事务幂等处理]
    G --> H[按平台协议应答]
```

## 金额和状态

首信易代付金额原生使用分字符串。业务契约也使用分时不做换算，业务契约使用元时才在边界处进行一次转换。响应状态必须结合平台状态和回调类型判断，不能只看 HTTP 200 或通用 `success` 字段。

代付提交、支付下单和退款请求都必须保存原请求号。网络结果未知时使用原请求号查单，不能生成新请求号重发。

## 密钥和错误边界

- 商户私钥和平台公钥只在受控初始化边界出现
- AES 明文、卡号、证件号和手机号不进入日志
- 响应错误不得包含完整上游 body
- 业务错误只向调用方暴露稳定错误码，不把平台描述或 `cause` 原文带入错误字符串
- 回调解密成功不等于业务成功
- SDK 不写业务数据库，不自动入账
