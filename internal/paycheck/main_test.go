package main

import (
	"strings"
	"testing"
)

func TestReportRequiresExecutedPassingTests(t *testing.T) {
	line := func(action, name string) string {
		return `{"Package":"github.com/go-pay/gopay/sample","Action":"` + action + `","Test":"` + name + `"}` + "\n"
	}
	ran, pass, end := line("run", "TestPay"), line("pass", "TestPay"), line("pass", "")
	for _, tc := range []struct {
		label, stream string
		ok            bool
	}{
		{"ok", ran + pass + end, true}, {"no tests", end, false}, {"missing package", "", false},
		{"crash", ran + pass, false}, {"failed", ran + line("fail", "TestPay") + end, false},
		{"skipped subtest", ran + line("skip", "TestPay/callback") + pass + end, false},
		{"incomplete", ran + end, false}, {"bad JSON", ran + "{", false},
	} {
		t.Run(tc.label, func(t *testing.T) {
			if (report(strings.NewReader(tc.stream), []string{"sample"}) == nil) != tc.ok {
				t.Error("wrong gate outcome")
			}
		})
	}
}
