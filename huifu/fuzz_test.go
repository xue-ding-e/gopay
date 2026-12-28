package huifu

import (
	"net/http"
	"testing"
)

func FuzzHuifuResponseNoPanic(f *testing.F) {
	for _, seed := range []string{`{"sign":"x","data":{}}`, `{"data":null}`, `{`, `[]`, `null`} {
		f.Add([]byte(seed))
	}
	client := &Client{}
	f.Fuzz(func(_ *testing.T, raw []byte) {
		_, _ = client.decodeResponse(http.StatusOK, raw)
	})
}
