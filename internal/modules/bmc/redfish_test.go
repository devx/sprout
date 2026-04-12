package bmc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRedfishPowerCyclePostsResetAction(t *testing.T) {
	t.Helper()

	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/redfish/v1/Systems/system-1/Actions/ComputerSystem.Reset" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}
		if user, pass, ok := r.BasicAuth(); !ok || user != "admin" || pass != "secret" {
			t.Fatalf("expected basic auth credentials")
		}

		var payload map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		if payload["ResetType"] != "ForceRestart" {
			t.Fatalf("unexpected reset type %q", payload["ResetType"])
		}

		requests++
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewRedfishClient(staticResolver{
		creds: Credentials{
			Username: "admin",
			Password: "secret",
		},
	}, server.Client())

	err := client.PowerCycle(context.Background(), Endpoint{
		Address:       server.URL,
		SystemID:      "system-1",
		CredentialRef: "lab-bmc",
	})
	if err != nil {
		t.Fatalf("power cycle: %v", err)
	}
	if requests != 1 {
		t.Fatalf("expected 1 request, got %d", requests)
	}
}

type staticResolver struct {
	creds Credentials
}

func (s staticResolver) Resolve(context.Context, string) (Credentials, error) {
	return s.creds, nil
}
