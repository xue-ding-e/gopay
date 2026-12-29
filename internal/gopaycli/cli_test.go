package gopaycli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-pay/gopay/internal/paywire"
)

func runJSON(t *testing.T, args ...string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := Run(context.Background(), args, &out, &out); err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err := json.Unmarshal(out.Bytes(), &result); err != nil {
		t.Fatalf("invalid JSON output %q: %v", out.String(), err)
	}
	return result
}

func TestVersionCommand(t *testing.T) {
	result := runJSON(t, "version")
	if result["version"] == "" {
		t.Fatal("version was not returned")
	}
}

func TestPayoutSubmitDefaultsToDryRun(t *testing.T) {
	result := runJSON(t, "yeepay", "payout-submit", "--merchant-no", "M", "--request-no", "R", "--amount", "1.00", "--receiver-account-no", "A", "--receiver-account-name", "N", "--bank-account-type", "DEBIT_CARD", "--receiver-bank-code", "B")
	if result["command"] != "yeepay payout-submit" || result["mode"] != "dry-run" || result["live"] != false || result["accepted"] != true {
		t.Fatalf("unexpected dry-run result %#v", result)
	}
	if strings.Contains(string(mustJSON(t, result)), "receiver-account") {
		t.Fatal("dry-run output exposed receiver field")
	}
}

func TestFinancialSubmitRequiresExplicitConfirmation(t *testing.T) {
	var out bytes.Buffer
	err := Run(context.Background(), []string{"yeepay", "payout-submit", "--live", "--merchant-no", "M", "--request-no", "R", "--amount", "1.00", "--receiver-account-no", "A", "--receiver-account-name", "N", "--bank-account-type", "DEBIT_CARD", "--receiver-bank-code", "B"}, &out, &out)
	if err == nil || !strings.Contains(err.Error(), "--confirm LIVE") {
		t.Fatalf("missing live confirmation was accepted: %v", err)
	}
}

func TestReadOnlyCommandsDefaultToDryRun(t *testing.T) {
	result := runJSON(t, "yeepay", "payout-query", "--merchant-no", "M", "--request-no", "R")
	if result["command"] != "yeepay payout-query" || result["mode"] != "dry-run" {
		t.Fatalf("unexpected query plan %#v", result)
	}
	result = runJSON(t, "huiju", "aggregate-query", "--merchant-no", "M", "--order-no", "O")
	if result["command"] != "huiju aggregate-query" || result["mode"] != "dry-run" {
		t.Fatalf("unexpected aggregate query plan %#v", result)
	}
}

func TestOperationErrorMarksTransportAsUnknown(t *testing.T) {
	var out bytes.Buffer
	c := &cli{out: &out}
	err := c.reportOperationError(commandResult{Command: "test", Provider: "test", Mode: "live", Live: true}, paywire.ErrTransport)
	if err == nil {
		t.Fatal("transport error was lost")
	}
	var result map[string]any
	if decodeErr := json.Unmarshal(out.Bytes(), &result); decodeErr != nil {
		t.Fatal(decodeErr)
	}
	if result["unknown"] != true {
		t.Fatalf("transport error was not marked unknown: %#v", result)
	}
}

func TestHuifuAndShouxinyiDryRunCommands(t *testing.T) {
	requestFile := filepath.Join(t.TempDir(), "request.json")
	if err := os.WriteFile(requestFile, []byte(`{"req_seq_id":"REQ-1","huifu_id":"MERCHANT"}`), 0600); err != nil {
		t.Fatal(err)
	}
	result := runJSON(t, "huifu", "request", "--operation", "query", "--path", "/v3/trade/payment/scanpay/query", "--request-file", requestFile)
	if result["provider"] != "huifu" || result["mode"] != "dry-run" || result["accepted"] != true {
		t.Fatalf("unexpected Huifu plan %#v", result)
	}
	result = runJSON(t, "shouxinyi", "transfer-submit", "--merchant-id", "MERCHANT", "--partner-id", "PARTNER", "--request-id", "REQ-1", "--amount", "100", "--payee-name", "test", "--bank-card-num", "CARD", "--notify-url", "https://notify.invalid/payout")
	if result["provider"] != "shouxinyi" || result["mode"] != "dry-run" || result["accepted"] != true {
		t.Fatalf("unexpected Shouxinyi plan %#v", result)
	}
	if strings.Contains(string(mustJSON(t, result)), "CARD") {
		t.Fatal("Shouxinyi dry-run exposed card number")
	}
}

func TestHuijuRemitDryRun(t *testing.T) {
	result := runJSON(t, "huiju", "remit-submit", "--merchant-no", "MERCHANT", "--order-no", "ORDER", "--amount", "1.00", "--account-no", "ACCOUNT", "--name", "test", "--description", "test")
	if result["command"] != "huiju remit-submit" || result["mode"] != "dry-run" || result["accepted"] != true {
		t.Fatalf("unexpected Huiju remit plan %#v", result)
	}
	if strings.Contains(string(mustJSON(t, result)), "ACCOUNT") {
		t.Fatal("Huiju dry-run exposed receiver account")
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
