package paywire

import (
	"bytes"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
)

// ErrKey 不包含密钥、证书或解码器的原始输入。
var ErrKey = errors.New("payment: unsupported RSA key")

// keyDER 接收单个 PEM 块、原始 DER 或 Base64 DER。
func keyDER(raw []byte) ([]byte, error) {
	if len(raw) == 0 || len(raw) > 64<<10 {
		return nil, ErrKey
	}
	if raw[0] == 0x30 {
		return raw, nil
	}
	raw = bytes.TrimSpace(raw)
	if bytes.HasPrefix(raw, []byte("-----BEGIN ")) {
		b, rest := pem.Decode(raw)
		if b == nil || len(bytes.TrimSpace(rest)) != 0 || len(b.Headers) != 0 {
			return nil, ErrKey
		}
		return b.Bytes, nil
	}
	der, err := base64.StdEncoding.DecodeString(string(bytes.Join(bytes.Fields(raw), nil)))
	if err != nil {
		return nil, ErrKey
	}
	return der, nil
}

// RSAPrivateKey 解析 PKCS#1 或 PKCS#8 商户私钥。
func RSAPrivateKey(raw []byte) (*rsa.PrivateKey, error) {
	der, err := keyDER(raw)
	if err != nil {
		return nil, err
	}
	if k, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return k, nil
	}
	k, err := x509.ParsePKCS8PrivateKey(der)
	if key, ok := k.(*rsa.PrivateKey); err == nil && ok {
		return key, nil
	}
	return nil, ErrKey
}

// RSAPublicKey 读取已由调用方确认来源的 PKIX、PKCS#1 公钥或固定证书。
// 提取证书公钥不构成对证书链或商户授权的验证。
func RSAPublicKey(raw []byte) (*rsa.PublicKey, error) {
	der, err := keyDER(raw)
	if err != nil {
		return nil, err
	}
	if k, err := x509.ParsePKIXPublicKey(der); err == nil {
		if key, ok := k.(*rsa.PublicKey); ok {
			return key, nil
		}
	}
	if k, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return k, nil
	}
	if cert, err := x509.ParseCertificate(der); err == nil {
		if key, ok := cert.PublicKey.(*rsa.PublicKey); ok {
			return key, nil
		}
	}
	return nil, ErrKey
}
