package huifu

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"strings"

	"github.com/huifurepo/bspay-go-sdk/BsPaySdk"
)

func (c *Client) signContent(content string) (string, error) {
	if c.merchantConfig.SignType == BsPaySdk.SIGN_TYPE_SM2 {
		return BsPaySdk.Sm2Sign(content, c.merchantConfig)
	}
	privateKey, err := parsePrivateKey(c.merchantConfig.RsaMerchPrivateKey)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(content))
	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

func (c *Client) verifyContent(sign, content string) (bool, error) {
	if c.merchantConfig.SignType == BsPaySdk.SIGN_TYPE_SM2 {
		return BsPaySdk.Sm2SignVerify(content, sign, c.merchantConfig)
	}
	publicKey, err := parsePublicKey(c.merchantConfig.RsaHuifuPublicKey)
	if err != nil {
		return false, err
	}
	signature, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return false, err
	}
	digest := sha256.Sum256([]byte(content))
	if err := rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, digest[:], signature); err != nil {
		return false, err
	}
	return true, nil
}

func parsePrivateKey(raw string) (*rsa.PrivateKey, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, errors.New("汇付RSA私钥为空")
	}
	var der []byte
	if block, _ := pem.Decode([]byte(value)); block != nil {
		der = block.Bytes
	} else {
		decoded, err := base64.StdEncoding.DecodeString(stripKeyWhitespace(value))
		if err != nil {
			return nil, errors.New("汇付RSA私钥格式无效")
		}
		der = decoded
	}
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		if legacy, legacyErr := x509.ParsePKCS1PrivateKey(der); legacyErr == nil {
			return legacy, nil
		}
		return nil, err
	}
	privateKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("汇付私钥不是RSA私钥")
	}
	return privateKey, nil
}

func parsePublicKey(raw string) (*rsa.PublicKey, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return nil, errors.New("汇付RSA公钥为空")
	}
	var der []byte
	if block, _ := pem.Decode([]byte(value)); block != nil {
		der = block.Bytes
	} else {
		decoded, err := base64.StdEncoding.DecodeString(stripKeyWhitespace(value))
		if err != nil {
			return nil, errors.New("汇付RSA公钥格式无效")
		}
		der = decoded
	}
	if parsed, err := x509.ParsePKIXPublicKey(der); err == nil {
		if publicKey, ok := parsed.(*rsa.PublicKey); ok {
			return publicKey, nil
		}
	}
	if publicKey, err := x509.ParsePKCS1PublicKey(der); err == nil {
		return publicKey, nil
	}
	return nil, errors.New("汇付公钥不是RSA公钥")
}

func stripKeyWhitespace(value string) string {
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	value = strings.ReplaceAll(value, " ", "")
	return strings.ReplaceAll(value, "\t", "")
}
