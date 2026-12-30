package alipay

import "os"

func exampleAppID() string {
	if value := os.Getenv("GOPAY_ALIPAY_APP_ID"); value != "" {
		return value
	}
	return "APP_ID_REQUIRED"
}

func examplePrivateKey() string {
	return os.Getenv("GOPAY_ALIPAY_PRIVATE_KEY")
}
