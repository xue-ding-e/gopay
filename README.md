<div align=center><img width="240" height="240" alt="Logo was Loading Faild!" src="logo.png"/></div>

# GoPay

### 微信、支付宝、抖音、QQ、通联支付、拉卡拉、PayPal、扫呗、Apple、易宝支付、汇聚支付、汇付支付、首信易支付的 Golang 版本 SDK

[![Github](https://img.shields.io/github/followers/iGoogle-ink?label=Follow&style=social)](https://github.com/iGoogle-ink)
[![Github](https://img.shields.io/github/forks/go-pay/gopay?label=Fork&style=social)](https://github.com/xue-ding-e/gopay/fork)

[![Golang](https://img.shields.io/badge/golang-1.25.0-brightgreen.svg)](https://golang.google.cn)
[![GoDoc](https://img.shields.io/badge/doc-pkg.go.dev-informational.svg)](https://pkg.go.dev/github.com/xue-ding-e/gopay)
[![Go](https://github.com/xue-ding-e/gopay/actions/workflows/go.yml/badge.svg)](https://github.com/xue-ding-e/gopay/actions/workflows/go.yml)
[![GitHub Release](https://img.shields.io/github/v/release/go-pay/gopay)](https://github.com/xue-ding-e/gopay/releases)
[![License](https://img.shields.io/github/license/go-pay/gopay)](https://www.apache.org/licenses/LICENSE-2.0)
[![Go Report Card](https://goreportcard.com/badge/github.com/xue-ding-e/gopay)](https://goreportcard.com/report/github.com/xue-ding-e/gopay)

---

# 一、安装

```bash
go get github.com/xue-ding-e/gopay
```

#### 查看 GoPay 版本

  [版本更新记录](release_note.md)

```go
import (
    "github.com/xue-ding-e/gopay"
    "github.com/go-pay/xlog"
)

func main() {
    xlog.Info("GoPay Version: ", gopay.Version)
}
```

---

<br>

# 二、文档目录

> ### 点击查看不同支付方式的使用文档。方便的话，请留下您认可的小星星，十分感谢！

* #### [支付宝支付（V3版）](https://github.com/xue-ding-e/gopay/blob/main/doc/alipay_v3.md)
* #### [支付宝支付](https://github.com/xue-ding-e/gopay/blob/main/doc/alipay.md)
* #### [微信支付（V3版）](https://github.com/xue-ding-e/gopay/blob/main/doc/wechat_v3.md)
  * 微信商家转账产品升级，目前已支持新版商家转账接口
* #### [微信支付（V2版，不推荐）](https://github.com/xue-ding-e/gopay/blob/main/doc/wechat_v2.md)
* #### [抖音支付](https://github.com/xue-ding-e/gopay/blob/main/doc/douyin.md)
* #### [招商银行聚合支付](https://github.com/xue-ding-e/gopay/blob/main/doc/cmbpay.md)
* #### [QQ支付](https://github.com/xue-ding-e/gopay/blob/main/doc/qq.md)
* #### [通联支付](https://github.com/xue-ding-e/gopay/blob/main/doc/allinpay.md)
* #### [拉卡拉支付](https://github.com/xue-ding-e/gopay/blob/main/doc/lakala.md)
* #### [Paypal支付](https://github.com/xue-ding-e/gopay/blob/main/doc/paypal.md)
* #### [Apple支付校验](https://github.com/xue-ding-e/gopay/blob/main/doc/apple.md)
* #### [扫呗支付](https://github.com/xue-ding-e/gopay/blob/main/doc/saobei.md)
* #### [易宝支付](doc/yeepay.md)
* #### [易宝支付协议矩阵](doc/yeepay_protocols.md)
  * [商户账户充值](doc/yeepay_recharge.md) · [账户与记账簿](doc/yeepay_protocols.md#账户查询)
* #### [汇聚支付](doc/huiju.md)
* #### [汇聚支付协议矩阵](doc/huiju_protocols.md)
  * [快捷支付](doc/huiju_fastpay.md) · [人脸核身](doc/huiju_face.md) · [网银支付](doc/huiju_netbank.md) · [委托付款](doc/huiju_remit.md)
* #### [汇付支付](doc/huifu.md)
* #### [汇付支付协议矩阵](doc/huifu_protocols.md)
  * [卡基快捷支付](doc/huifu_quickpay.md) · [取现与银行卡代发](doc/huifu_settlement.md) · [余额和 DM 额度](doc/huifu_protocols.md#余额查询)
* #### [首信易支付](doc/shouxinyi.md)
* #### [首信易支付协议矩阵](doc/shouxinyi_protocols.md)
  * [商户提现](doc/shouxinyi_protocols.md#商户提现) · [银行退票](doc/shouxinyi_protocols.md#银行退票通知) · [余额查询](doc/shouxinyi_protocols.md#余额查询)
* #### [支付 Provider 规划与能力矩阵](doc/provider_plan.md)
* #### [四家渠道的离线接入模板](doc/provider_testing.md)
* #### [GoPay CLI](doc/cli.md)

#### GoPay 命令行

本分支的四家新增渠道和命令行需使用本分支源码。进入 GoPay 仓库根目录即可查看命令或离线校验。

```bash
go run -mod=readonly ./cmd/gopay help
go run -mod=readonly ./cmd/gopay help --all
go run -mod=readonly ./cmd/gopay huiju aggregate-query --merchant-no DEMO --order-no DEMO_01 --amount 0.01
```

命令默认不联网。`help --all` 返回所有命令的必要参数、金额单位和离线示例。资金提交还需核对本次校验摘要。敏感资料、支付调起文件和本地防重记录的使用方式见 [GoPay CLI](doc/cli.md)。

---

<br>

# 三、其他说明

* **【v1.5.119 起 TLS 证书校验默认开启】** 此前 `pkg/xhttp.NewClient()` 默认 `tls.Config{InsecureSkipVerify: true}`，存在中间人攻击风险（CWE-295），自 v1.5.119 起改为使用 Go 标准库默认安全配置。
  * **不影响生产环境**：所有支付平台官方域名证书均受信任。
  * **沙箱 / 自签证书场景需手动恢复**：New Client 后调用 `SetHttpClient` 注入跳过校验的 xhttp.Client：
    ```go
    import (
        "crypto/tls"
        "github.com/xue-ding-e/gopay/pkg/xhttp"
    )

    hc := xhttp.NewClient().SetHttpTLSConfig(&tls.Config{InsecureSkipVerify: true})
    client.SetHttpClient(hc) // wechat / alipay / douyin / paypal / qq / allinpay / lakala / saobei 均支持
    ```

* 如需自定义Log输出，New Client 后，调用 `client.SetLogger()` 方法设置自定义Logger，自定义Logger实现 `xlog.XLogger` interface即可。

* 各支付方式接入，请仔细查看 `xxx_test.go` 使用方式
    * `gopay/wechat/v3/client_test.go`
    * `gopay/alipay/v3/client_test.go`
    * `gopay/alipay/client_test.go`
    * `gopay/examples/douyin/douyin.go`（示例代码）
    * `gopay/qq/client_test.go`
    * `gopay/allinpay/client_test.go`
    * `gopay/lakala/client_test.go`
    * `gopay/paypal/client_test.go`
    * `gopay/apple/verify_test.go`
    * 或 examples
* 接入gopay示例项目(可参考接入使用方式)：[gopay-platform](https://github.com/xue-ding-e/gopay-platform)
* 有问题请加微信群 或 关注抖音账号，加入首页粉丝群拉微信群。在此，非常感谢提出宝贵意见和反馈问题的同志们！
* 开发过程中，请尽量使用正式环境，1分钱测试法！
* 有偿承接技术咨询、开发，如需要加微信联系。

<br>

---

## 赞赏多少是您的心意，感谢支持！

微信赞赏码： <img width="200" height="200" src=".github/zanshang.png"/>
&nbsp;&nbsp;&nbsp;&nbsp;
支付宝赞助码： <img width="200" height="200" src=".github/zanshang_zfb.png"/>

---

## 问题沟通（非必要不用加微信）
> 微信: **[85411418](.github/wechat_jerry.png)**（加个人微信备注清楚来意，谢谢）。

[//]: # (关注抖音：)

[//]: # (<img width="240" height="240" src=".github/douyin_jerry.png"/>)

[//]: # (&nbsp;&nbsp;&nbsp;&nbsp;QQ群：)

[//]: # (<img width="240" height="240" src=".github/wx_gopay.png"/>)

---

<br>

## 鸣谢

> [GoLand](https://www.jetbrains.com/go/?from=gopay) A Go IDE with extended support for JavaScript, TypeScript, and Databases。

特别感谢 [JetBrains](https://www.jetbrains.com/?from=gopay) 为开源项目提供免费的 [GoLand](https://www.jetbrains.com/go/?from=gopay) 等 IDE 的授权  
<br>
[<img src=".github/jetbrains.png" width="300"/>](https://www.jetbrains.com/?from=gopay)

> Copyright © 2025 JetBrains s.r.o. JetBrains and the JetBrains logo are trademarks of JetBrains s.r.o.

