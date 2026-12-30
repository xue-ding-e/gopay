package alipay

import (
	"context"
	"errors"
	"testing"
)

func TestMonitorHeartbeatSynRejectsMissingCredentials(t *testing.T) {
	_, err := MonitorHeartbeatSyn(context.Background(), "APP_ID_REQUIRED", "", RSA2, "{}")
	if err == nil {
		t.Fatal("missing credentials accepted")
	}
}

func TestDecryptOpenDataToStructRejectsInvalidInput(t *testing.T) {
	if err := DecryptOpenDataToStruct("invalid", "invalid", new(UserPhone)); err == nil {
		t.Fatal("invalid encrypted input accepted")
	} else if errors.Is(err, context.Canceled) {
		t.Fatal("unexpected cancellation")
	}
}
