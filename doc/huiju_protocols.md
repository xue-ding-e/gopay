# 汇聚支付协议矩阵

本文是 GoPay `huiju` Provider 的长期协议索引。它把官方 PDF、汇聚开放平台入口和本地脱敏资料整理成可检索的字段与流程说明。

## 资料基线

| 协议 | 资料 | 关键页 | GoPay 入口 |
| --- | --- | ---: | --- |
| 聚合支付 | `汇聚支付聚合支付API接口文档V2.6.12.pdf` | 20–60 | `AggregatePrepay`、`AggregateQuery`、`SubmitRefund`、`AggregateRefundQuery` |
| 旧聚合入口 | 同上 | 60 附录及旧商户资料 | `UniPayApi`、`QueryOrder`、`Refund`、`QueryRefund` |
| 关单 | `聚合支付（关单）API接口文档 V1.2.pdf` | 4–5 | `AggregateClose`、`LegacyClose` |
| 快捷协议 | `汇聚支付快捷协议支付API文档V1.6.pdf` | 16–69 | `AgreementSignSms`、`AgreementPay`、`AgreementUnSign` |
| 快捷人脸 | `快捷人脸核身对接指引.pdf`、`汇聚支付人脸核身接口V1.0.2.pdf` | 1–17 | `FaceApply`、`FaceQuery`、`VerifyFaceCallback` |
| 委托付款 | `委托付款API接口V2.0.1.pdf` | 12–25 | `SubmitRemit`、`QueryRemit`、`VerifyRemitNotify` |
| 密钥 | `配置及获取密钥.pdf` | 1–7 | 仅作为部署资料，不进入 SDK fixture |

资料中的商户号、密钥、证书、银行卡号、身份证号和真实通知报文不进入 GoPay 仓库。

## 协议总览

| 协议族 | 网关 | 报文 | 签验 | 敏感字段 | 当前 SDK 状态 |
| --- | --- | --- | --- | --- | --- |
| 聚合 | `trade.joinpay.com/tradeRt/*` | form 请求，JSON 响应 | MD5 或 RSA，按接口字段顺序 | 通常没有卡资料 | 已接入主要生命周期 |
| 旧聚合 | `www.joinpay.com/trade/*.action` | form 请求，JSON 或页面响应 | MD5，旧接口字段顺序独立 | 通常没有卡资料 | 兼容入口已隔离 |
| 快捷 | `api.joinpay.com/fastpay`、`/netpay` | JSON envelope | RSA、AES/ECB、`sec_key` | 卡号、姓名、证件、手机号 | 已有主要协议客户端，按商户开通使用 |
| 人脸 | `api.joinpay.com/fastpay` | JSON envelope | RSA，回调另有签名 | 人脸核身链路字段 | 已有申请、查询、回调验签 |
| 委托付款 | `api.joinpay.com/remit` | JSON envelope | RSA，敏感字段 AES/ECB | 收款卡号、收款人 | 已有单笔 V2 |

```mermaid
flowchart TB
    B[业务层] --> G[GoPay huiju Provider]
    G --> A[tradeRt 聚合协议]
    G --> L[旧 action 兼容协议]
    G --> F[fastpay 快捷协议]
    G --> R[remit 委托付款协议]
    F --> K[本地或远程签验层]
    R --> K
    A --> K
    L --> K
    K --> J[汇聚平台]
    J --> G
    G --> B
```

## 聚合支付

### 当前入口

| 能力 | 路径 | 请求版本 | SDK 方法 | 终态依据 |
| --- | --- | --- | --- | --- |
| 统一下单 | `/tradeRt/uniPay` | `2.6` | `AggregatePrepay` | 签名、商户、原单、金额、币种、产品和响应码 |
| 订单查询 | `/tradeRt/queryOrder` | `2.6` | `AggregateQuery` | 签名、商户、原单、金额和订单状态 |
| 退款申请 | `/tradeRt/refund` | `2.3` 或 `2.4` | `SubmitRefundV23`、`SubmitRefund` | 签名、原单、退款号、金额、状态和响应码 |
| 单笔退款查询 | `/tradeRt/queryRefund` | `2.3` 或 `2.4` | `AggregateRefundQueryV23`、`AggregateRefundQuery` | 签名、退款号、退款金额、状态和响应码 |
| 订单退款明细 | `/tradeRt/queryRefundInfo` | `2.3` 或商户约定格式 | `QueryRefundInfo`、`QueryRefundInfoWithoutVersion` | 签名、原单、汇总金额和原始退款列表 |
| 关单 | `/tradeRt/closeOrder` | `1.0` | `AggregateClose` | 签名、原单、产品和 `ra_Code` |
| 资金管控查询 | `/tradeRt/queryFundsControlOrder` | `1.0` | `QueryFunds` | 签名、原单、资金状态 |

### 金额规则

聚合协议的金额单位是元，字符串保留两位小数。GoPay 不使用浮点数参与签名或金额核对。

```mermaid
sequenceDiagram
    participant B as 业务
    participant G as GoPay
    participant K as 签验层
    participant J as 汇聚
    B->>G: 原订单、金额、产品和商户范围
    G->>K: 请求签名
    K-->>G: hmac 或 RSA 签名
    G->>J: form 请求
    J-->>G: JSON 响应
    G->>K: 验证响应签名
    G->>G: 核对商户、订单、金额、产品和状态
    G-->>B: 只返回已认证证据
```

### 签名顺序

聚合请求和响应都排除 `hmac`。字段按该接口文档的签名顺序拼接原始值，空值按文档规则处理，最后追加商户密钥。不能把旧 `.action` 的字典序规则套到 `tradeRt`。

`huiju` 现有测试固定了以下重要字段。

| 接口 | 请求签名字段 | 主要响应签名字段 |
| --- | --- | --- |
| `uniPay` | `p0_`、`p1_`、`p2_`、`p3_`、`p4_`、`p5_`、`p6_`、`p7_`、`p8_`、`p9_`、`q1_` 至 `qn_` | `r0_Version` 至 `rd_Pic` |
| `queryOrder` | `p0_Version`、`p1_MerchantNo`、`p2_OrderNo` | `r0_Version`、`r1_MerchantNo`、`r2_OrderNo`、`r3_Amount`、`r4_ProductName`、`r5_TrxNo`、`r6_BankTrxNo`、`r7_Fee`、`r8_FrpCode`、`ra_Status`、`rb_Code`、`rc_CodeMsg` 及剩余文档字段 |
| `refund` | `p0_Version` 至 `p6_NotifyUrl`、`pa_FundsAccount` | `r0_Version`、`r1_MerchantNo`、`r2_OrderNo`、`r3_RefundOrderNo`、`r4_RefundAmount`、`r5_RefundTrxNo`、`ra_Status`、`rb_Code`、`rc_CodeMsg`、`re_FundsAccount` |
| `queryRefund` 2.3 | `p0_Version`、`p1_MerchantNo`、`p2_RefundOrderNo` | 13 个字段，最后是 `re_FundsAccount` |
| `queryRefund` 2.4 | `p0_Version`、`p1_MerchantNo`、`p2_RefundOrderNo` | 14 个字段，末尾增加 `rf_RefundDiscountAmount` |

## 退款版本矩阵

| 操作 | 2.3 | 2.4 |
| --- | --- | --- |
| 申请 | `SubmitRefundV23`，要求通知地址 | `SubmitRefund` 或 `AggregateRefund` |
| 同步响应 | `r0_Version=2.3`，10 个响应签名位置 | 当前文档请求为 2.4，同步表仍出现 2.3，兼容接受 2.3/2.4 |
| 单笔查询 | `AggregateRefundQueryV23`，13 个位置 | `AggregateRefundQuery`，14 个位置 |
| 退款通知 | `VerifyRefundNotifyV23`，12 个位置 | `VerifyRefundNotify`，15 个位置 |

受理成功不等于退款到账。`ra_Status=100` 且 `rb_Code=100` 才是平台报告成功。`ra_Status=102` 仍需查单，`ra_Status=101` 需要保留失败码。网络超时、缺签或身份错配不能自动补发同一退款。

## 订单维度退款明细

`QueryRefundInfo` 只发送商户号和原支付订单号，返回的 `r7_RefundInfo` 是一个 JSON 数组字符串。官方 Java 示例给出了四个汇总金额和数组字段，但没有给出数组行的稳定字段表。

GoPay 的处理边界是以下几步。

1. 先验签外层响应原始字段
2. 核对商户号和原支付订单号
3. 核对原订单金额和剩余可退金额
4. 保留 `r7_RefundInfo` 原始字符串
5. 再用有界、有序 JSON 数组解析器读取明细
6. 不替明细行猜测业务字段含义

```mermaid
flowchart TD
    A[QueryRefundInfo] --> B[验签外层响应]
    B -->|失败| X[拒绝并保留待核对]
    B -->|通过| C[核对商户和原支付单号]
    C --> D[核对原订单金额与剩余可退金额]
    D --> E[保留 r7_RefundInfo 原字符串]
    E --> F[有界解析 JSON 数组]
    F --> G[按原顺序返回 BodyMap 列表]
    G --> H[单笔退款仍按退款号查询终态]
```

## 旧 `.action` 兼容协议

旧协议与 `tradeRt` 完全分离。

| 方法 | 路径 | 请求签名 | 响应处理 |
| --- | --- | --- | --- |
| `UniPayApi` | `/trade/uniPayApi.action` | 固定字段顺序 | HMAC、商户、订单、金额、币种、产品 |
| `Refund` | `/trade/refund.action` | 旧聚合字段顺序 | HMAC、商户、原单、退款号、金额 |
| `QueryOrder` | `/trade/queryOrder.action` | 旧聚合字段顺序 | HMAC、商户、原单 |
| `QueryRefund` | `/trade/queryRefund.action` | 旧退款查询顺序 | HMAC、商户、退款号 |
| `OnlinePay` | `/gateway/gateway_init.action` | 旧网银签名 | 只返回页面，不代表付款成功 |

## 关单

```mermaid
sequenceDiagram
    participant G as GoPay
    participant J as 汇聚
    G->>J: p0_Version=1.0、原单、原产品、可选平台流水
    J-->>G: ra_Code 和 hmac
    G->>G: 验签并核对原单、商户、产品
    G->>J: 再次查询原单
    J-->>G: 已认证订单状态
```

关单受理不代表订单已经关闭。业务应在收到关单响应后再次查原单。快捷协议和已付款订单不能套用聚合关单。

## 快捷协议支付

### 公共 envelope

快捷协议使用 JSON envelope，不能复用聚合的 form 和 MD5 字段。

| 字段 | 说明 |
| --- | --- |
| `method` | 产品方法名 |
| `version` | 协议版本，主要方法为 `1.0`，快捷查询为 `1.1` |
| `data` | JSON 字符串 |
| `rand_str` | 32 位随机字符串 |
| `sign_type` | `2` 或 `3` |
| `mch_no` | 商户号 |
| `sign` | RSA 签名，不参与签名原文 |
| `sec_key` | AES 会话密钥的 RSA 密文 |

敏感字段先用 AES/ECB/PKCS5Padding 加密，AES 密钥再用汇聚平台 RSA 公钥加密为 `sec_key`。收到响应或通知后先验签，再解密 `data`。

### 方法矩阵

| 能力 | method | 版本 | 主要输入 |
| --- | --- | --- | --- |
| 签约发短信 | `fastPay.agreement.signSms` | `1.0` | 商户、订单、卡号、姓名、证件、手机号 |
| 短信签约 | `fastPay.agreement.smsSign` | `1.0` | 订单、短信码 |
| 网关签约 | `fastPay.agreement.gwSign` | `1.0` | 银行、卡类型、回调和跳转字段 |
| 签约查询 | `fastPay.agreement.qrySign` | `1.0` | 签约订单或协议号 |
| 无短支付 | `fastPay.agreement.pay` | `1.0` | 协议号、订单、金额 |
| 有短支付前置 | `fastPay.agreement.paySms` | `1.0` | 协议号、订单和短信流程字段 |
| 有短支付确认 | `fastPay.agreement.smsPay` | `1.0` | 订单和短信码 |
| 解约 | `fastPay.agreement.unSign` | `1.0` | 协议号 |
| 快捷查单 | `fastPay.query` | `1.1` | 原订单号 |
| 快捷退款 | `fastPay.refund` | `1.0` | 退款号、金额、原单和通知 |
| 退款查询 | `refund.query` | `1.0` | 退款号 |

快捷支付可以走网关跳转，也可以在 App 内收集卡资料。App 内收集卡号、证件和手机号需要独立合规确认，不能因为 SDK 提供了协议方法就默认开放给普通业务页面。

```mermaid
flowchart TD
    A[选择快捷产品] --> B{是否 App 内收卡}
    B -->|否| C[网关签约或网银跳转]
    B -->|是| D[敏感字段 AES 加密]
    D --> E[sec_key RSA 加密]
    E --> F[RSA 签名 JSON envelope]
    C --> G[回调或查询签约结果]
    F --> G
    G --> H[保存协议号和原订单快照]
    H --> I[无短或有短支付]
    I --> J[验签、核对原单和金额]
```

## 人脸核身

快捷协议签约前的人脸核身是独立产品链路。

| 阶段 | method | 输出 |
| --- | --- | --- |
| 申请 | `faceId.apply` | `face_trx_no` 和 `face_url` |
| 用户完成 | 页面或小程序跳转 | 平台异步通知 |
| 查询 | `faceId.query` | 核身状态和业务类型 |
| 回调 | `faceId.apply.callback` | 验签后的核身状态 |

人脸链接只用于跳转，申请成功不代表签约成功。回调和主动查询都要绑定原商户、原订单和 `face_trx_no`。

## 委托付款 V2.0.1

### 单笔和批量方法

| 能力 | method | 版本 | 说明 |
| --- | --- | --- | --- |
| 单笔提交 | `pay.singlePay` | `2.0` | 单笔受理 |
| 单笔查询 | `pay.singlePayQuery` | `2.0` | 原商户订单查询 |
| 批量提交 | `pay.batchPay` | `2.0` | `SubmitBatchRemit`，`details` 最多 200 条 |
| 批量查询 | `pay.batchPayQuery` | `2.0` | `QueryBatchRemit`，返回批次汇总和明细 |
| 批量通知 | `pay.batchPay` callback | `2.0` | `VerifyBatchRemitNotify`，绑定原批次号 |

批量明细包含 `merchant_order_no`、加密后的收款账户和收款人、账户类型、联行号、`paid_amount`、`is_checked`、`paid_desc` 和 `paid_use`。批量受理状态不代表每一笔已经到账，必须查询批次明细或核对异步通知。

批量提交目前要求使用本地密钥客户端，因为每一条明细都需要用同一批次会话密钥加密收款账户和收款人。远程签验服务要支持嵌套明细的逐字段加密后，才能接入该方法。批量查询不包含敏感请求字段，可以使用普通签验客户端。

### 状态和不可重试规则

```mermaid
stateDiagram-v2
    [*] --> Submitted
    Submitted --> Accepted: 201 或受理成功
    Submitted --> Rejected: 204 或明确失败
    Accepted --> Processing: 银行处理中
    Accepted --> Success: 明细终态成功
    Accepted --> Failed: 明细终态失败
    Processing --> Success: 后续查询确认
    Processing --> Failed: 后续查询确认
    Submitted --> Unknown: 网络超时或验签失败
    Unknown --> QueryOnly: 使用原批次号和原订单号查证
    Success --> [*]
    Failed --> [*]
```

无论单笔还是批量，网络超时都不能重新生成订单号发起第二次付款。密钥、AES 明文、银行卡和身份证资料不能进入日志、fixture 或 Markdown。

## SDK 使用边界

`huiju` 只负责协议原语和已认证响应。业务层还必须负责以下动作。

1. 持久化商户、产品、订单号、退款号、金额和协议版本
2. 在网络调用前固定幂等意图
3. 对通知做幂等处理
4. 对处理中、未知和冲退状态继续查证
5. 只有业务事务完成后才向平台回复成功
6. 不用页面跳转、受理码或 `success` 文本直接增加余额
