package huifu

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/xue-ding-e/gopay/internal/paywire"
)

// MerchantID returns the configured Huifu merchant identity without exposing
// signing keys to callers.
func (c *Client) MerchantID() string {
	if c == nil {
		return ""
	}
	if id := c.huifuIDOrSysID(); id != "" {
		return id
	}
	if c.Msc != nil {
		return c.Msc.SysId
	}
	return ""
}

func (c *Client) huifuIDOrSysID() string {
	if c.huifuID != "" {
		return c.huifuID
	}
	return c.SysID
}

// Configured reports whether the client has the identity and signing material
// required for a request.
func (c *Client) Configured() bool {
	return c != nil && ((c.keys != nil && c.SysID != "" && c.ProductID != "") ||
		c.Msc != nil && c.Msc.SysId != "")
}

func (c *Client) ensureLegacyClient() error {
	if c == nil {
		return fmt.Errorf("汇付客户端未初始化")
	}
	if c.keys == nil && c.Msc != nil {
		var keys *signKeys
		var err error
		if c.Msc.RsaMerchPrivateKey == "" {
			public, publicErr := paywire.RSAPublicKey([]byte(c.Msc.RsaHuifuPublicKey))
			if publicErr != nil {
				err = publicErr
			} else {
				keys = &signKeys{public: public, encryption: public}
			}
		} else {
			keys, err = newSignKeys(Config{
				ProductID:             c.Msc.ProductId,
				SysID:                 c.Msc.SysId,
				RsaMerchantPrivateKey: c.Msc.RsaMerchPrivateKey,
				RsaHuifuPublicKey:     c.Msc.RsaHuifuPublicKey,
			})
		}
		if err != nil {
			return err
		}
		c.keys = keys
		c.ProductID, c.SysID = c.Msc.ProductId, c.Msc.SysId
	}
	if c.keys == nil {
		return fmt.Errorf("汇付客户端未初始化")
	}
	if c.baseURL == "" {
		c.baseURL = TestBaseURL
	}
	if c.httpClient == nil {
		c.httpClient = huifuHTTPClient(http.DefaultClient)
	}
	if c.Msc != nil {
		// The deprecated facade is used by isolated tests that replace the
		// process transport between calls. Production clients use a fixed
		// injected HTTP policy created by NewClient and skip this path.
		c.httpClient = huifuHTTPClient(http.DefaultClient)
	}
	return nil
}

// MerchantConfigComplete is the business-facing replacement for the old
// BsPaySdk.MerchSysConfig.IsEmpty check.
func (c *Client) MerchantConfigComplete() bool {
	return c != nil && ((c.keys != nil && c.SysID != "" && c.ProductID != "") ||
		c.Msc != nil && c.Msc.SysId != "" && c.Msc.ProductId != "")
}

// CurrentDate returns the Huifu request date in the provider's yyyyMMdd form.
func CurrentDate() string { return time.Now().Format("20060102") }

// RequestID returns a locally unique request sequence suitable for an isolated
// SDK call. Business order IDs should be preferred when the business owns one.
func RequestID() string { return strconv.FormatInt(time.Now().UnixNano(), 10) }

func (c *Client) legacyRequest(path string, request any) (map[string]interface{}, error) {
	if err := c.ensureLegacyClient(); err != nil {
		return nil, err
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	var data map[string]any
	if err := json.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	if ext, ok := data["extend_infos"].(map[string]any); ok {
		delete(data, "extend_infos")
		for key, value := range ext {
			if existing, exists := data[key]; exists {
				if existing == nil || existing == "" || fmt.Sprint(existing) == fmt.Sprint(value) {
					data[key] = value
					continue
				}
				return nil, fmt.Errorf("汇付扩展字段与请求冲突: %s", key)
			}
			data[key] = value
		}
	}
	response, err := c.Execute(context.Background(), path, data)
	if err != nil {
		return nil, err
	}
	result := make(map[string]interface{}, len(response.Data)+2)
	result["data"] = response.Data
	if response.Sign != "" {
		result["sign"] = response.Sign
	}
	return result, nil
}

func (c *Client) V2TradePaymentJspayRequest(req JSPayRequest) (map[string]interface{}, error) {
	return c.legacyRequest(JSPayPath, req)
}

func (c *Client) V3TradePaymentScanpayQueryRequest(req ScanpayQueryRequest) (map[string]interface{}, error) {
	return c.legacyRequest(ScanpayQueryPath, req)
}

func (c *Client) V3TradePaymentScanpayRefundRequest(req ScanpayRefundRequest) (map[string]interface{}, error) {
	return c.legacyRequest(ScanpayRefundPath, req)
}

func (c *Client) V3TradePaymentScanpayRefundqueryRequest(req ScanpayRefundQueryRequest) (map[string]interface{}, error) {
	return c.legacyRequest(ScanpayRefundQueryPath, req)
}

func (c *Client) V2TradePaymentScanpayCloseRequest(req ScanpayCloseRequest) (map[string]interface{}, error) {
	return c.legacyRequest(ScanpayClosePath, req)
}

func (c *Client) V2TradeOnlinepaymentQueryRequest(req OnlinePaymentQueryRequest) (map[string]interface{}, error) {
	return c.legacyRequest(OnlinePaymentQueryPath, req)
}

func (c *Client) V2TradeOnlinepaymentQuickpayFrontpayRequest(req QuickpayFrontpayRequest) (map[string]interface{}, error) {
	return c.legacyRequest(QuickpayFrontpayPath, req)
}

func (c *Client) V2QuickbuckleOnekeyCardbindRequest(req OnekeyCardbindRequest) (map[string]interface{}, error) {
	return c.legacyRequest(OnekeyCardbindPath, req)
}

func (c *Client) V2QuickbuckleUnbindRequest(req QuickbuckleUnbindRequest) (map[string]interface{}, error) {
	return c.legacyRequest(QuickbuckleUnbindPath, req)
}

func (c *Client) V2QuickbuckleQueryRequest(req QuickbuckleQueryRequest) (map[string]interface{}, error) {
	return c.legacyRequest(QuickbuckleQueryPath, req)
}

func (c *Client) V2QuickbuckleWithholdApplyRequest(req WithholdApplyRequest) (map[string]interface{}, error) {
	return c.legacyRequest(WithholdApplyPath, req)
}

func (c *Client) V3TradeOnlinepaymentQuickpaySmssendRequest(req QuickpaySmsSendRequest) (map[string]interface{}, error) {
	return c.legacyRequest(QuickpaySmsSendPath, req)
}

func (c *Client) V3TradeOnlinepaymentQuickpayPayRequest(req QuickpayPayRequest) (map[string]interface{}, error) {
	return c.legacyRequest(QuickpayPayPath, req)
}

func (c *Client) V2UserBasicdataIndvRequest(req IndividualBasicDataRequest) (map[string]interface{}, error) {
	return c.legacyRequest(IndividualBasicDataPath, req)
}

func (c *Client) V2UserBusiOpenRequest(req BusiOpenRequest) (map[string]interface{}, error) {
	return c.legacyRequest(BusiOpenPath, req)
}

func (c *Client) V2TradeAcctpaymentBalanceQueryRequest(req AccountBalanceQueryRequest) (map[string]interface{}, error) {
	return c.legacyRequest(AccountBalanceQueryPath, req)
}

// LegacyError adds a stable provider prefix while retaining errors.Is support.
func LegacyError(path string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("汇付 %s 请求失败: %w", path, err)
}
