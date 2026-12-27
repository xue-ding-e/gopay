package utils

///对数据进行加密、解密、验签等方法
import (
	"crypto"
	"crypto/aes"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
)

// 对数字进行Sha1加密
func Sha1(data string) string {
	//产生一个散列值得方式是 sha1.New()，sha1.Write(bytes)，然后 sha1.Sum([]byte{})。这里我们从一个新的散列开始。
	h := sha1.New()
	//写入要处理的字节。如果是一个字符串，需要使用[]byte(s) 来强制转换成字节数组。
	h.Write([]byte(data))
	//这个用来得到最终的散列值的字符切片。Sum 的参数可以用来都现有的字符切片追加额外的字节切片：一般不需要要。
	bs := h.Sum(nil)
	base64Str := base64.StdEncoding.EncodeToString(bs)
	return base64Str
}

// 根据私钥证书对数据进行私钥加密,返回Base64数据
func Sign(data string, privateKey *rsa.PrivateKey) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	hash := md5.New()
	hash.Write(ciphertext)
	hashed := hash.Sum(nil)
	signer, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.MD5, hashed[:])
	if err != nil {
		return "", err
	}
	base64Str := base64.StdEncoding.EncodeToString(signer)
	return base64Str, nil
}

func VerifySign(data string, publicKey *rsa.PublicKey, sign string) error {
	datasign, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return err
	}
	hash := md5.New()
	hash.Write(datasign)
	hashed := hash.Sum(nil)

	signdata, err := base64.StdEncoding.DecodeString(sign)
	if err != nil {
		return err
	}
	//对Sign验签
	return rsa.VerifyPKCS1v15(publicKey, crypto.MD5, hashed[:], signdata)
}

// 使用已解析的公钥对数据进行加密，避免重复读取文件
func PublicEncrypt(data string, publicKey *rsa.PublicKey) (string, error) {
	dataByte := []byte(data)
	//对明文进行加密
	cipherText, err := rsa.EncryptPKCS1v15(rand.Reader, publicKey, dataByte)
	if err != nil {
		return "", err
	}
	//返回密文
	base64Str := base64.StdEncoding.EncodeToString(cipherText)
	return base64Str, nil
}

// 使用已解析的私钥对数据进行解密，避免重复读取文件
func PrivateDecrypt(data string, privateKey *rsa.PrivateKey) (string, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	result, err := rsa.DecryptPKCS1v15(rand.Reader, privateKey, ciphertext)

	return string(result), err
}

// AES/ECB/PKCS7模式加密--签名加密方式
func AesECBEncrypt(data string, key string) (string, error) {
	newKey := []byte(key)
	dataByte := []byte(data)
	block, err := aes.NewCipher(newKey)
	if err != nil {
		return "", err
	}
	ecb := NewECBEncryptEr(block)
	// 加PKCS7填充
	content := PKCS7Padding(dataByte, block.BlockSize())
	encryptData := make([]byte, len(content))
	// 生成加密数据
	ecb.CryptBlocks(encryptData, content)
	base64Str := base64.StdEncoding.EncodeToString(encryptData)
	return base64Str, nil
}

// AES/ECB/PKCS7模式解密--签名解密方式
func AesECBDecrypt(data string, key string) (string, error) {
	newKey := []byte(key)
	dataByte, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(newKey)
	if err != nil {
		return "", err
	}
	if len(dataByte) == 0 || len(dataByte)%block.BlockSize() != 0 {
		return "", errors.New("AES密文长度无效")
	}
	ecb := NewECBDecryptEr(block)
	retData := make([]byte, len(dataByte))
	ecb.CryptBlocks(retData, dataByte)
	// 解PKCS7填充
	retData, err = unpadPKCS7(retData, block.BlockSize())
	if err != nil {
		return "", err
	}
	return string(retData), nil
}

// 从证书文件中解析公钥
func ParsePublicKeyFromCert(certData []byte) (*rsa.PublicKey, error) {
	pub := base64.StdEncoding.EncodeToString(certData)
	var temp string
	split(pub, &temp)
	public_key := "\n-----BEGIN CERTIFICATE-----\n" + temp + "-----END CERTIFICATE-----\n"
	var publicKeyByte = []byte(public_key)

	// 解析PEM格式的证书
	block, _ := pem.Decode(publicKeyByte)
	if block == nil {
		return nil, errors.New("无法解析PEM格式的证书")
	}

	// 解析X.509证书
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("解析X.509证书失败: %v", err)
	}

	// 提取公钥
	publicKey, ok := cert.PublicKey.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("证书中的公钥不是RSA类型")
	}

	return publicKey, nil
}
