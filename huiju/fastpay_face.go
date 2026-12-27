package huiju

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"unicode/utf8"
)

// 汇聚支付人脸核身接口 V1.0.2 §4.1–4.2.
const (
	MethodFaceApply    = "faceId.apply"
	MethodFaceQuery    = "faceId.query"
	MethodFaceCallback = "faceId.apply.callback"
	FaceRequiredCode   = "JS100043"
)

var faceOrderNumber = regexp.MustCompile(`^[0-9A-Za-z_]{1,50}$`)

type FaceApplyRequest struct {
	OrderNo     string
	Name        string
	IDNo        string
	ReturnURL   string
	CallbackURL string
	Source      string // app, browser or xcx. Omit to use the provider's browser default.
}

// An application yields a launch URL. Its transaction number alone is insufficient for payment.
type FaceApplication struct {
	OrderNo   string `json:"mch_order_no"`
	FaceTrxNo string `json:"face_trx_no"`
	FaceURL   string `json:"face_url"`
}

type FaceResult struct {
	OrderNo     string `json:"mch_order_no"`
	FaceTrxNo   string `json:"face_trx_no"`
	Status      string `json:"status"`
	UsedStatus  string `json:"used_status"`
	UsedBizType string `json:"used_biz_type"`
	ErrCode     string `json:"err_code"`
}

// Usable reports whether a signed query or callback permits a new use of this verification.
func (r FaceResult) Usable() bool {
	return r.Status == "100" && r.UsedStatus == "0" && r.FaceTrxNo != "" && (r.ErrCode == "" || r.ErrCode == "0")
}

func validFaceURL(raw string, isReturn bool) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	return !isReturn || (u.RawQuery == "" && !u.ForceQuery)
}

func (c *FastpayClient) FaceApply(ctx context.Context, req FaceApplyRequest) (*FaceApplication, error) {
	if !faceOrderNumber.MatchString(req.OrderNo) || req.Name == "" || utf8.RuneCountInString(req.Name) > 30 || len(req.IDNo) != 18 {
		return nil, errors.New("汇聚核身申请单号或实名资料不完整")
	}
	if !validFaceURL(req.ReturnURL, true) || len(req.ReturnURL) > 256 ||
		(req.CallbackURL != "" && (!validFaceURL(req.CallbackURL, false) || len(req.CallbackURL) > 256)) {
		return nil, errors.New("汇聚核身回跳或通知地址不符合接口格式")
	}
	switch req.Source {
	case "", "app", "browser", "xcx":
	default:
		return nil, errors.New("汇聚核身来源无效")
	}
	key, err := randAlnum(16)
	if err != nil {
		return nil, err
	}
	data := map[string]any{"mch_order_no": req.OrderNo, "return_url": req.ReturnURL}
	putIf(data, "from", req.Source)
	putIf(data, "callback_url", req.CallbackURL)
	putEnc(data, "name", req.Name, key, &err)
	putEnc(data, "id_no", req.IDNo, key, &err)
	if err != nil {
		return nil, err
	}
	r, err := c.DoRequestContext(ctx, "/user", MethodFaceApply, "1.0", data, key)
	if err != nil {
		return nil, err
	}
	if err := faceResponseOK(r, MethodFaceApply); err != nil {
		return nil, err
	}
	var app FaceApplication
	if json.Unmarshal([]byte(r.DataRaw), &app) != nil || app.OrderNo != req.OrderNo || !validFaceURL(app.FaceURL, false) {
		return nil, errors.New("汇聚核身申请响应与原单不符或缺少启动地址")
	}
	return &app, nil
}

func (c *FastpayClient) FaceQuery(ctx context.Context, orderNo string) (*FaceResult, error) {
	if !faceOrderNumber.MatchString(orderNo) {
		return nil, errors.New("汇聚核身查询缺少原申请单号")
	}
	r, err := c.DoRequestContext(ctx, "/user", MethodFaceQuery, "1.0", map[string]any{"mch_order_no": orderNo}, "")
	if err != nil {
		return nil, err
	}
	if err := faceResponseOK(r, MethodFaceQuery); err != nil {
		return nil, err
	}
	result, err := parseFaceResult(r)
	if err != nil {
		return nil, err
	}
	if result.OrderNo != orderNo {
		return nil, errors.New("汇聚核身查询响应与原单不符")
	}
	return result, nil
}

func faceResponseOK(r *FastpayResp, method string) error {
	if !r.AcceptOK() || r.BizCode != "JS000000" || (r.Method != "" && r.Method != method) {
		return fmt.Errorf("汇聚核身请求未成功 (%s)", r.BizCode)
	}
	return nil
}

// VerifyFaceCallback authenticates the platform, merchant and callback type.
// The application must associate the result with its original user and operation.
func (c *FastpayClient) VerifyFaceCallback(body []byte) (*FaceResult, error) {
	r, err := c.VerifyNotify(body)
	if err != nil {
		return nil, err
	}
	if r.Method != MethodFaceCallback || r.BizCode != "JS000000" {
		return nil, errors.New("汇聚核身通知类型或业务状态不符")
	}
	return parseFaceResult(r)
}

func parseFaceResult(r *FastpayResp) (*FaceResult, error) {
	var result FaceResult
	if json.Unmarshal([]byte(r.DataRaw), &result) != nil || !faceOrderNumber.MatchString(result.OrderNo) ||
		result.FaceTrxNo == "" || (result.UsedStatus != "0" && result.UsedStatus != "1") {
		return nil, errors.New("汇聚核身结果字段不完整")
	}
	switch result.Status {
	case "100", "101", "102", "107", "108":
		return &result, nil
	default:
		return nil, errors.New("汇聚核身认证状态未知")
	}
}
