package yeepay

import (
	"strings"

	"github.com/sirupsen/logrus"
)

// The upstream SDK logs these signing details through the process-wide logger.
// Register once during package initialization, before concurrent requests begin;
// never change the logger's output, level, or unrelated messages per request.
func init() {
	logrus.AddHook(sdkSigningLogHook{})
}

type sdkSigningLogHook struct{}

func (sdkSigningLogHook) Levels() []logrus.Level { return logrus.AllLevels }

func (sdkSigningLogHook) Fire(entry *logrus.Entry) error {
	for _, prefix := range []string{
		"authString:", "contentHash:", "canonicalRequest:",
		"signature:", "Authorization:", "encodedParameters:",
	} {
		if strings.HasPrefix(entry.Message, prefix) {
			entry.Message = "YeePay SDK signing detail redacted"
			return nil
		}
	}
	return nil
}
