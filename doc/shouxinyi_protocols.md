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
| 退款 | `RefundOrder`、`ExecuteRequestContext` | 按原订单和退款请求号查最终状态 |
| 分账模型 | `SplitOrder`、相关响应模型 | 按平台返回的分账证据对账 |
| 单笔代付 | `SingleTransfer` | 提交受理，不代表到账 |
| 代付查询 | `SingleTransferQuery` | 按原 requestId 查询 |
| 支付回调 | `VerifyCallback` | 解密、验签、身份绑定 |
| 代付回调 | `VerifyTransferCallback` | 解密、验签、requestId 绑定 |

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
