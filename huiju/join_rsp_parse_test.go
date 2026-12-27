package huiju

import (
	"encoding/json"
	"testing"
)

// 105 查询响应【解析】回归——fixture 按协议字段类型构造
// (字段类型与空值形态保留，标识均为合成):statusCode 数字、status 字符串、paidAmount/fee
// 数字带尾零、中文收款人。曾因 struct 把 paidAmount 定义成裸 string,真实数字形态直接炸
// "cannot unmarshal number into ... type string"(2026-07-11 线上 queryHuiju 实锤)——
// FlexString 必须两种形态都收,且数字保留原始字面量(590.00 不丢尾零,与验签口径一致)。

// realShapeResp 协议响应同形态 fixture(字段顺序/类型/空串形态逐一保真)。
const realShapeResp = `{"data":{"status":"205","errorCode":"","errorDesc":"","userNo":"FIXTURE_MERCHANT_A",` +
	`"merchantOrderNo":"FIXTURE_ORDER_A","platformSerialNo":"FIXTURE_SERIAL_B",` +
	`"receiverAccountNoEnc":"FIXTURE_CARD_B","receiverNameEnc":"汇聚测试",` +
	`"paidAmount":590.00,"fee":1.00,"hmac":"00000000000000000000000000000000"},` +
	`"statusCode":2001,"message":"受理成功"}`

func TestSinglePayQueryData_解析真实形态(t *testing.T) {
	var top PaymentTop
	if err := json.Unmarshal([]byte(realShapeResp), &top); err != nil {
		t.Fatalf("外层解析失败: %v", err)
	}
	if top.StatusCode != 2001 {
		t.Errorf("statusCode=%d, 期望 2001", top.StatusCode)
	}
	var data SinglePayQueryData
	if err := json.Unmarshal(top.Data, &data); err != nil {
		t.Fatalf("data域解析失败(线上曾在此炸 paidAmount 数字形态): %v", err)
	}
	if data.Status.String() != "205" {
		t.Errorf("status=%q, 期望 205", data.Status)
	}
	if data.PaidAmount.String() != "590.00" {
		t.Errorf("paidAmount=%q, 期望保留原始字面量 590.00(不丢尾零)", data.PaidAmount)
	}
	if data.Fee.String() != "1.00" {
		t.Errorf("fee=%q, 期望 1.00", data.Fee)
	}
	if data.MerchantOrderNo != "FIXTURE_ORDER_A" {
		t.Errorf("merchantOrderNo=%q 解析错", data.MerchantOrderNo)
	}
}

func TestSinglePayQueryData_解析类型漂移形态(t *testing.T) {
	// 官方文档成功示例形态:status 是【数字】203(与真实响应的字符串"205"相反)——两种都必须能解析
	docShape := `{"statusCode":2001,"message":"查询成功","data":{"status":203,"userNo":"FIXTURE_MERCHANT_A",` +
		`"merchantOrderNo":"FIXTURE_ORDER_B","platformSerialNo":"FIXTURE_SERIAL_A",` +
		`"receiverAccountNoEnc":"FIXTURE_CARD_C","receiverNameEnc":"汇聚支付",` +
		`"paidAmount":1.00,"fee":0.11,"hmac":"81D3430BF3E4A1D05958FE99FB5434A4"}}`
	var top PaymentTop
	if err := json.Unmarshal([]byte(docShape), &top); err != nil {
		t.Fatalf("外层解析失败: %v", err)
	}
	var data SinglePayQueryData
	if err := json.Unmarshal(top.Data, &data); err != nil {
		t.Fatalf("data域解析失败(status 数字形态): %v", err)
	}
	if data.Status.String() != "203" {
		t.Errorf("status 数字形态应收成字面量 \"203\", 实际 %q", data.Status)
	}

	// 订单不存在形态:status 字符串、无金额字段
	notFound := `{"statusCode":2001,"message":"查询成功","data":{"status":"214","errorCode":"300002014",` +
		`"errorDesc":"订单记录不存在","userNo":"FIXTURE_MERCHANT_A","merchantOrderNo":"8800eee00000001",` +
		`"hmac":"57396ca5bc0c1b6834f61bcb04bf0af2"}}`
	if err := json.Unmarshal([]byte(notFound), &top); err != nil {
		t.Fatalf("外层解析失败: %v", err)
	}
	var nf SinglePayQueryData
	if err := json.Unmarshal(top.Data, &nf); err != nil {
		t.Fatalf("订单不存在形态解析失败: %v", err)
	}
	if nf.Status.String() != "214" || nf.ErrorDesc != "订单记录不存在" || nf.PaidAmount.String() != "" {
		t.Errorf("订单不存在形态字段解析错: status=%q errorDesc=%q paidAmount=%q", nf.Status, nf.ErrorDesc, nf.PaidAmount)
	}
}

// TestSinglePayQuery_验签加解析全链路 同一 fixture 走完 queryHuiju 的完整后处理链路
// (VerifySinglePayQuery→PaymentTop→SinglePayQueryData),防"验签过了解析炸"这类只测半截的回归。
func TestSinglePayQuery_验签加解析全链路(t *testing.T) {
	hmac := signMD5([]string{
		"2001", "受理成功", "205", "", "", "FIXTURE_MERCHANT_A",
		"FIXTURE_ORDER_A", "FIXTURE_SERIAL_B", "FIXTURE_CARD_B", "汇聚测试",
		"590.00", "1.00",
	}, testAPIKey)
	resp := `{"data":{"status":"205","errorCode":"","errorDesc":"","userNo":"FIXTURE_MERCHANT_A",` +
		`"merchantOrderNo":"FIXTURE_ORDER_A","platformSerialNo":"FIXTURE_SERIAL_B",` +
		`"receiverAccountNoEnc":"FIXTURE_CARD_B","receiverNameEnc":"汇聚测试",` +
		`"paidAmount":590.00,"fee":1.00,"hmac":"` + hmac + `"},"statusCode":2001,"message":"受理成功"}`

	ok, calc, err := VerifySinglePayQuery([]byte(resp), testAPIKey)
	if err != nil || !ok {
		t.Fatalf("验签失败: ok=%v calc=%s err=%v", ok, calc, err)
	}
	var top PaymentTop
	if err := json.Unmarshal([]byte(resp), &top); err != nil {
		t.Fatalf("外层解析失败: %v", err)
	}
	var data SinglePayQueryData
	if err := json.Unmarshal(top.Data, &data); err != nil {
		t.Fatalf("验签通过后解析炸了(正是线上第二层bug形态): %v", err)
	}
	if data.PaidAmount.String() != "590.00" || data.Status.String() != "205" {
		t.Errorf("全链路字段值错: paidAmount=%q status=%q", data.PaidAmount, data.Status)
	}
}
