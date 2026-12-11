package site

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHealthOmitsZeroLastHeartbeatAt(t *testing.T) {
	payload, err := json.Marshal(Health{
		SiteID: "site-1",
		Status: StatusActive,
	})
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	if strings.Contains(string(payload), "lastHeartbeatAt") {
		t.Fatalf("expected zero lastHeartbeatAt to be omitted, got %s", string(payload))
	}
}
