package yeepay

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// 收银台站点配套接口(收银台页面同款,非签名 API;不在开放平台公开文档内,协议以实测为准)。
const (
	// CashierSiteBaseURL 收银台站点根。
	CashierSiteBaseURL = "https://cash.yeepay.com"
	// cashierQRCodeAPIPath 主扫二维码接口:GET /newpc/qrcode/pay/request?token=<newpc token>&payType=ALIPAY|WECHAT
	// → {bizStatus:"success", data:{qrCodeUrl:"https://qr.alipay.com/..."}}。
	// qrCodeUrl=支付宝/微信主扫收款链接,走「主扫」产品;实测 deviceToken 等参数不校验、无 cookie 依赖。
	cashierQRCodeAPIPath = "/newpc/qrcode/pay/request"
	// newpcRequestTokenPrefix 主扫接口只认 newpc token:收银台入口 302 跳转后的最终 URL 路径前缀。
	newpcRequestTokenPrefix = "/newpc/request/"
	// cashierPCUserAgent 换 token 必须带 PC UA:移动 UA 下收银台入口直接渲染 H5 页(未签约产品即
	// 3100022 失败页),不会 302 到 newpc(2026-09-06 实测双 UA 对照)。
	cashierPCUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
)

// cashierQRCodeHTTPClient 换 token + 主扫二维码接口专用短超时客户端:
// 两步均属下单后的体验增强(拿主扫链接),超时/故障必须快速降级回收银台链接,不可拖慢下单主流程。
var cashierQRCodeHTTPClient = &http.Client{Timeout: 3 * time.Second}

// FetchCashierQRCodeURL 调收银台拿「主扫收款链接」,两步；链接仅供唤起，不能证明付款。
//  1. 换 token:GET 收银台入口链接(PC UA,跟随 302)→ 最终 URL /newpc/request/<token> 提取。
//     主扫接口不认下单返回的 /cashier/uc?token=<原始token>(直接调报 3100016 业务参数有误)。
//  2. 调主扫接口:GET baseURL/newpc/qrcode/pay/request?token=<newpc token>&payType= → data.qrCodeUrl。
//
// payType=收银台侧枚举(ALIPAY/WECHAT,即 yepayLimitPayType 的返回值,空串报错由调用方降级)。
// baseURL 可注入(测试用 httptest)。任何一步失败返回 error,调用方(渠道层)降级回收银台链接。
//
// 背景:收银台移动端点支付方式走「手机网站支付/生活号」产品,商户未签约时收银台报
// 「商户未开通此支付方式(3100022)」;主扫产品已签约(收银台 PC 扫码即主扫)——APP 场景
// 拿主扫链接喂给前端 alipays://qrcode= 包装即可直达付款页,绕开未签约的移动端产品。
func FetchCashierQRCodeURL(httpClient *http.Client, baseURL, cashierURL, payType string) (string, error) {
	if payType == "" {
		return "", errors.New("收银台主扫二维码接口缺少支付方式")
	}
	token, err := exchangeCashierToken(httpClient, cashierURL)
	if err != nil {
		return "", err
	}
	if httpClient == nil {
		httpClient = cashierQRCodeHTTPClient
	}
	api := strings.TrimSuffix(baseURL, "/") + cashierQRCodeAPIPath +
		"?token=" + url.QueryEscape(token) + "&payType=" + url.QueryEscape(payType)
	httpResp, err := httpClient.Get(api)
	if err != nil {
		return "", errors.New("收银台主扫二维码接口请求失败")
	}
	defer httpResp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(httpResp.Body, 64<<10))
	if err != nil {
		return "", fmt.Errorf("收银台主扫二维码接口读取响应失败: %w", err)
	}
	if httpResp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("收银台主扫二维码接口 HTTP %d", httpResp.StatusCode)
	}
	var parsedResp struct {
		BizStatus string `json:"bizStatus"`
		ErrorCode any    `json:"errorcode"`
		ErrorMsg  string `json:"errormsg"`
		Data      struct {
			QrCodeURL string `json:"qrCodeUrl"`
		} `json:"data"`
	}
	if err := json.Unmarshal(body, &parsedResp); err != nil {
		return "", fmt.Errorf("收银台主扫二维码接口响应解析失败: %w", err)
	}
	if parsedResp.BizStatus != "success" {
		return "", fmt.Errorf("收银台主扫二维码接口业务失败: bizStatus=%s code=%v msg=%s",
			parsedResp.BizStatus, parsedResp.ErrorCode, parsedResp.ErrorMsg)
	}
	qr := strings.TrimSpace(parsedResp.Data.QrCodeURL)
	if qr == "" {
		return "", errors.New("收银台主扫二维码接口未返回收款链接")
	}
	return qr, nil
}

// exchangeCashierToken 收银台入口 token 换 newpc token:PC UA GET 入口 → 跟随 302 →
// 最终 URL 路径 /newpc/request/<token> 提取。入口未跳转(如移动 UA 渲染 H5 页)即失败。
func exchangeCashierToken(httpClient *http.Client, cashierURL string) (string, error) {
	if strings.TrimSpace(cashierURL) == "" {
		return "", errors.New("收银台链接为空,无法换取主扫 token")
	}
	if httpClient == nil {
		httpClient = cashierQRCodeHTTPClient
	}
	req, err := http.NewRequest(http.MethodGet, cashierURL, nil)
	if err != nil {
		return "", errors.New("收银台链接构造请求失败")
	}
	req.Header.Set("User-Agent", cashierPCUserAgent)
	resp, err := httpClient.Do(req)
	if err != nil {
		return "", errors.New("收银台入口请求失败")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4<<10))
	finalURL := resp.Request.URL.String()
	i := strings.Index(finalURL, newpcRequestTokenPrefix)
	if i < 0 {
		return "", errors.New("收银台入口未跳转到 newpc(未换到主扫 token)")
	}
	token := finalURL[i+len(newpcRequestTokenPrefix):]
	if j := strings.IndexAny(token, "?#"); j >= 0 {
		token = token[:j]
	}
	if strings.TrimSpace(token) == "" {
		return "", errors.New("newpc token 为空")
	}
	return token, nil
}
