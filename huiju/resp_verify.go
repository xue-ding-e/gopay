package huiju

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// toString converts common response field types to string
func toString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch vv := v.(type) {
	case string:
		return vv
	case json.Number:
		return vv.String()
	case float64:
		// avoid scientific notation
		return strings.TrimRight(strings.TrimRight(fmtFloat(vv), "0"), ".")
	case float32:
		return strings.TrimRight(strings.TrimRight(fmtFloat(float64(vv)), "0"), ".")
	case int:
		return strconv.Itoa(vv)
	case int64:
		return strconv.FormatInt(vv, 10)
	case uint64:
		return strconv.FormatUint(vv, 10)
	case bool:
		if vv {
			return "true"
		}
		return "false"
	case map[string]interface{}:
		b, _ := json.Marshal(vv)
		return string(b)
	default:
		return fmt.Sprintf("%v", vv)
	}
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// ===== Build response signature strings (follow Java demo order & optional rules) =====

func buildSinglePayRespSign(top, data map[string]interface{}) string {
	var sb strings.Builder
	// API 104 响应签名序: statusCode(1) → message(2) → errorCode(3) → errorDesc(4) → userNo(5) → merchantOrderNo(6)
	sb.WriteString(toString(top["statusCode"]))
	sb.WriteString(toString(top["message"]))
	sb.WriteString(toString(data["errorCode"]))
	sb.WriteString(toString(data["errorDesc"]))
	sb.WriteString(toString(data["userNo"]))
	sb.WriteString(toString(data["merchantOrderNo"]))
	return sb.String()
}

// API 105 响应签名序(文档 markdown/支付/汇聚/代付/105-单笔代付查询.md):
// statusCode(1) message(2) status(3) errorCode(4) errorDesc(5) userNo(6) tradeMerchantNo(7)
// merchantOrderNo(8) platformSerialNo(9) receiverAccountNoEnc(10) receiverNameEnc(11) paidAmount(12) fee(13)
func buildSinglePayQueryRespSign(m map[string]interface{}) string {
	var sb strings.Builder
	sb.WriteString(toString(m["statusCode"]))
	sb.WriteString(toString(m["message"]))
	sb.WriteString(toString(m["status"]))
	sb.WriteString(toString(m["errorCode"]))
	sb.WriteString(toString(m["errorDesc"]))
	sb.WriteString(toString(m["userNo"]))
	// tradeMerchantNo(报备商户号,签名序7)为可选:报备商户模式下响应携带并参与签名,缺席则不拼
	if v := m["tradeMerchantNo"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["merchantOrderNo"]))
	// optional fields
	if v := m["platformSerialNo"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["receiverAccountNoEnc"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["receiverNameEnc"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["paidAmount"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["fee"]; v != nil {
		sb.WriteString(toString(v))
	}
	return sb.String()
}

// BatchPay (submit)
func buildBatchPayRespSign(m map[string]interface{}) string {
	var sb strings.Builder
	sb.WriteString(toString(m["statusCode"]))
	sb.WriteString(toString(m["message"]))
	if v := m["status"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["errorCode"]))
	sb.WriteString(toString(m["errorDesc"]))
	sb.WriteString(toString(m["userNo"]))
	sb.WriteString(toString(m["merchantBatchNo"]))
	if v := m["acceptSuccessCount"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["acceptFailCount"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["requestCount"]))
	sb.WriteString(toString(m["requestAmount"]))
	return sb.String()
}

// BatchPayQuery
func buildBatchPayQueryRespSign(m map[string]interface{}) string {
	var sb strings.Builder
	sb.WriteString(toString(m["statusCode"]))
	sb.WriteString(toString(m["message"]))
	sb.WriteString(toString(m["status"]))
	if v := m["errorCode"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["errorDesc"]))
	sb.WriteString(toString(m["userNo"]))
	sb.WriteString(toString(m["merchantBatchNo"]))
	if v := m["platformBatchNo"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["successCount"]))
	sb.WriteString(toString(m["successAmount"]))
	sb.WriteString(toString(m["failCount"]))
	sb.WriteString(toString(m["failAmount"]))
	sb.WriteString(toString(m["processCount"]))
	sb.WriteString(toString(m["processAmount"]))
	sb.WriteString(toString(m["requestCount"]))
	sb.WriteString(toString(m["requestAmount"]))
	if v := m["feeSum"]; v != nil {
		sb.WriteString(toString(v))
	}
	// batchList 拼接：需按每个明细固定顺序
	if blRaw, ok := m["batchList"]; ok && blRaw != nil {
		if bl, ok := blRaw.([]interface{}); ok {
			for _, it := range bl {
				if mm, ok := it.(map[string]interface{}); ok {
					sb.WriteString(toString(mm["status"]))
					sb.WriteString(toString(mm["errorCode"]))
					sb.WriteString(toString(mm["errorDesc"]))
					sb.WriteString(toString(mm["userNo"]))
					sb.WriteString(toString(mm["merchantOrderNo"]))
					if v := mm["platformSerialNo"]; v != nil {
						sb.WriteString(toString(v))
					}
					sb.WriteString(toString(mm["receiverAccountNoEnc"]))
					sb.WriteString(toString(mm["receiverNameEnc"]))
					sb.WriteString(toString(mm["paidAmount"]))
					sb.WriteString(toString(mm["fee"]))
				}
			}
		}
	}
	return sb.String()
}

func buildAccountBalanceRespSign(m map[string]interface{}) string {
	var sb strings.Builder
	sb.WriteString(toString(m["statusCode"]))
	sb.WriteString(toString(m["message"]))
	sb.WriteString(toString(m["userNo"]))
	if v := m["userName"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["currency"]))
	if v := m["useAbleSettAmount"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["availableSettAmountFrozen"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["errorCode"]; v != nil {
		sb.WriteString(toString(v))
	}
	if v := m["errorDesc"]; v != nil {
		sb.WriteString(toString(v))
	}
	return sb.String()
}

func buildAdvanceRespSign(m map[string]interface{}) string {
	var sb strings.Builder
	sb.WriteString(toString(m["statusCode"]))
	sb.WriteString(toString(m["message"]))
	sb.WriteString(toString(m["userNo"]))
	sb.WriteString(toString(m["userName"]))
	sb.WriteString(toString(m["currency"]))
	if v := m["useAbleAdvanceAmount"]; v != nil {
		sb.WriteString(toString(v))
	}
	sb.WriteString(toString(m["currentAdvanceAmount"]))
	sb.WriteString(toString(m["usedAdvanceAmount"]))
	sb.WriteString(toString(m["advanceFrozenAmount"]))
	return sb.String()
}

// ===== Generic verify helpers: input top-level response JSON (with data, statusCode, message) =====

func extractTop(jsonBytes []byte) (map[string]interface{}, map[string]interface{}, error) {
	var top map[string]interface{}
	// UseNumber 保留数字的原始 JSON 字面量(json.Number):汇聚按 BigDecimal 原样字符串拼签名串,
	// 金额 590.00/1.00 若经 float64 解析会变 "590"/"1",拼串必错 → 全部响应验签恒失败
	// (2026-07-10 用提现2879的真实105响应逐字段核签实证:字面量拼串与响应hmac完全一致,float64化不一致)。
	dec := json.NewDecoder(bytes.NewReader(jsonBytes))
	dec.UseNumber()
	if err := dec.Decode(&top); err != nil {
		return nil, nil, err
	}
	data, _ := top["data"].(map[string]interface{})
	// 将顶层 statusCode / message 填充到 data 中以匹配 Java Demo 的签名策略
	if data == nil {
		data = make(map[string]interface{})
	}
	if v, ok := top["statusCode"]; ok {
		data["statusCode"] = v
	}
	if v, ok := top["message"]; ok {
		data["message"] = v
	}
	return top, data, nil
}

func VerifySinglePay(jsonBytes []byte, apiKey string) (bool, string, error) {
	top, data, err := extractTop(jsonBytes)
	if err != nil {
		return false, "", err
	}
	req := buildSinglePayRespSign(top, data)
	calc := md5Upper(req + apiKey)
	resp := strings.ToUpper(toString(data["hmac"]))
	return strings.EqualFold(calc, resp), calc, nil
}

func VerifySinglePayQuery(jsonBytes []byte, apiKey string) (bool, string, error) {
	_, data, err := extractTop(jsonBytes)
	if err != nil {
		return false, "", err
	}
	req := buildSinglePayQueryRespSign(data)
	calc := md5Upper(req + apiKey)
	resp := strings.ToUpper(toString(data["hmac"]))
	return strings.EqualFold(calc, resp), calc, nil
}

func VerifyBatchPay(jsonBytes []byte, apiKey string) (bool, string, error) {
	_, data, err := extractTop(jsonBytes)
	if err != nil {
		return false, "", err
	}
	req := buildBatchPayRespSign(data)
	calc := md5Upper(req + apiKey)
	resp := strings.ToUpper(toString(data["hmac"]))
	return strings.EqualFold(calc, resp), calc, nil
}

func VerifyBatchPayQuery(jsonBytes []byte, apiKey string) (bool, string, error) {
	_, data, err := extractTop(jsonBytes)
	if err != nil {
		return false, "", err
	}
	req := buildBatchPayQueryRespSign(data)
	calc := md5Upper(req + apiKey)
	resp := strings.ToUpper(toString(data["hmac"]))
	return strings.EqualFold(calc, resp), calc, nil
}

func VerifyAccountBalance(jsonBytes []byte, apiKey string) (bool, string, error) {
	_, data, err := extractTop(jsonBytes)
	if err != nil {
		return false, "", err
	}
	req := buildAccountBalanceRespSign(data)
	calc := md5Upper(req + apiKey)
	resp := strings.ToUpper(toString(data["hmac"]))
	return strings.EqualFold(calc, resp), calc, nil
}

func VerifyAdvance(jsonBytes []byte, apiKey string) (bool, string, error) {
	_, data, err := extractTop(jsonBytes)
	if err != nil {
		return false, "", err
	}
	req := buildAdvanceRespSign(data)
	calc := md5Upper(req + apiKey)
	resp := strings.ToUpper(toString(data["hmac"]))
	return strings.EqualFold(calc, resp), calc, nil
}

func Verify(s Response, apiKey string) (bool, string) {
	calc := md5Upper(s.BuildVerifyString() + apiKey)
	resp := strings.ToUpper(s.GetHmac())
	return strings.EqualFold(calc, resp), calc
}
