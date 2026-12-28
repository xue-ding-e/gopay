package shouxinyi

import (
	"strings"
	"testing"
)

func FuzzDecryptResponseDataNoPanic(f *testing.F) {
	for _, seed := range []string{"", "AAAA", strings.Repeat("A", 24), strings.Repeat("A", 32)} {
		f.Add(seed)
	}
	f.Fuzz(func(_ *testing.T, raw string) {
		_, _ = decryptResponseData(raw, strings.Repeat("a", 16))
	})
}
