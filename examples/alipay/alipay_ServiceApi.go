package alipay

import (
	"context"
	"log"
	"net/http"

	"github.com/go-pay/crypto/xrsa"
	"github.com/go-pay/gopay/alipay"
	"github.com/go-pay/xlog"
)

var ctx = context.Background()

func FormatPrivateKey() {
	privateKey := examplePrivateKey()

	pKey := xrsa.FormatAlipayPrivateKey(privateKey)
	xlog.Debug(pKey)
}

func FormatPublicKey() {
	aliPayPublicKey := "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAp8gueNlkbiDidz6FBQEBpqoRgH8h7JtsPtYW0nzAqy1MME4mFnDSMfSKlreUomS3a55gmBopL1eF4/Km/dEnaL5tCY9+24SKn1D4iyls+lvz/ZjvUjVwxoUYBh8kkcxMZSDeDz8//o+9qZTrICVP2a4sBB8T0XmU4gxfw8FsmtoomBH1nLk3AO7wgRN2a3+SRSAmxrhIGDmF1lljSlhY32eJpJ2TZQKaWNW+7yDBU/0Wt3kQVY84vr14yYagnSCiIfqyVFqePayRtmVJDr5qvSXr51tdqs2zKZCu+26X7JAF4BSsaq4gmY5DmDTm4TohCnBduI1+bPGD+igVmtl05wIDAQAB"

	pKey := xrsa.FormatAlipayPublicKey(aliPayPublicKey)
	xlog.Debug(pKey)
}

func SystemOauthToken2() {
	privateKey := examplePrivateKey()
	rsp, err := alipay.SystemOauthToken(ctx, exampleAppID(), privateKey, "", "06e8961891d647c0ac99bb1cebe7SE69", alipay.RSA2)
	if err != nil {
		xlog.Debug("SystemOauthToken:", err)
		return
	}
	xlog.Debug("rsp:", *rsp)
}

func DecryptOpenDataToStruct() {
	data := "MkvuiIZsGOC8S038cu/JIpoRKnF+ZFjoIRGf5d/K4+ctYjCtb/eEkwgrdB5TeH/93bxff1Ylb+SE+UGStlpvcg=="
	key := "TDftre9FpItr46e9BVNJcw=="
	rsp := new(alipay.UserPhone)
	err := alipay.DecryptOpenDataToStruct(data, key, rsp)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("rsp.Code:", rsp.Code)
	xlog.Debug("rsp.Msg:", rsp.Msg)
	xlog.Debug("rsp.SubCode:", rsp.SubCode)
	xlog.Debug("rsp.SubMsg:", rsp.SubMsg)
	xlog.Debug("rsp.Mobile:", rsp.Mobile)
}

func VerifySyncSign() {
	aliPayPublicKey := "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA1wn1sU/8Q0rYLlZ6sq3enrPZw2ptp6FecHR2bBFLjJ+sKzepROd0bKddgj+Mr1ffr3Ej78mLdWV8IzLfpXUi945DkrQcOUWLY0MHhYVG2jSs/qzFfpzmtut2Cl2TozYpE84zom9ei06u2AXLMBkU6VpznZl+R4qIgnUfByt3Ix5b3h4Cl6gzXMAB1hJrrrCkq+WvWb3Fy0vmk/DUbJEz8i8mQPff2gsHBE1nMPvHVAMw1GMk9ImB4PxucVek4ZbUzVqxZXphaAgUXFK2FSFU+Q+q1SPvHbUsjtIyL+cLA6H/6ybFF9Ffp27Y14AHPw29+243/SpMisbGcj2KD+evBwIDAQAB"
	signData := "aaaaaaaaaaaaaaaaaaaaaa"
	sign := "asdkjsdhfgkjdshflksdjfl"

	ok, err := alipay.VerifySyncSign(aliPayPublicKey, signData, sign)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("ok:", ok)
}

func ParseNotifyAndVerifySign(req *http.Request) {
	aliPayPublicKey := "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEA1wn1sU/8Q0rYLlZ6sq3enrPZw2ptp6FecHR2bBFLjJ+sKzepROd0bKddgj+Mr1ffr3Ej78mLdWV8IzLfpXUi945DkrQcOUWLY0MHhYVG2jSs/qzFfpzmtut2Cl2TozYpE84zom9ei06u2AXLMBkU6VpznZl+R4qIgnUfByt3Ix5b3h4Cl6gzXMAB1hJrrrCkq+WvWb3Fy0vmk/DUbJEz8i8mQPff2gsHBE1nMPvHVAMw1GMk9ImB4PxucVek4ZbUzVqxZXphaAgUXFK2FSFU+Q+q1SPvHbUsjtIyL+cLA6H/6ybFF9Ffp27Y14AHPw29+243/SpMisbGcj2KD+evBwIDAQAB"

	// 解析请求参数
	bm, err := alipay.ParseNotifyToBodyMap(req)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("notifyReq:", bm)

	// 验签
	ok, err := alipay.VerifySign(aliPayPublicKey, bm)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	log.Println("支付宝验签是否通过:", ok)
}

func ParseNotifyAndVerifySignWithCert(req *http.Request) {
	aliPayPublicKeyPathOrContent := "/root/alipay/cert/alipayPublicCert.crt"

	// 解析请求参数
	bm, err := alipay.ParseNotifyToBodyMap(req)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("notifyReq:", bm)

	// 验签
	ok, err := alipay.VerifySignWithCert(aliPayPublicKeyPathOrContent, bm)
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	log.Println("支付宝验签是否通过:", ok)
}

func GetCertSN() {
	sn, err := alipay.GetCertSN("cert/appPublicCert.crt")
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("sn:", sn)

	sn, err = alipay.GetCertSN("cert/alipayPublicCert.crt")
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("sn:", sn)
}

func GetRootCertSN() {
	sn, err := alipay.GetRootCertSN("cert/alipayRootCert.crt")
	if err != nil {
		xlog.Error("err:", err)
		return
	}
	xlog.Debug("sn:", sn)
}
