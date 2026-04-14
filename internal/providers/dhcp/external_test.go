package dhcp

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExternalEnsureAndReleaseLease(t *testing.T) {
	requests := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	provider := NewExternal(server.URL, "token-1", server.Client())
	if err := provider.EnsureLease(context.Background(), Lease{
		SiteID:     "site-1",
		MachineID:  "machine-1",
		NetworkID:  "network-1",
		Hostname:   "node-01",
		IPAddress:  "192.0.2.10",
		MACAddress: "52:54:00:12:34:56",
	}); err != nil {
		t.Fatalf("ensure lease: %v", err)
	}
	if err := provider.ReleaseLease(context.Background(), "site-1", "machine-1"); err != nil {
		t.Fatalf("release lease: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected two requests, got %d", len(requests))
	}
	if requests[0] != "PUT /leases/site-1/machine-1" {
		t.Fatalf("unexpected ensure request %q", requests[0])
	}
	if requests[1] != "DELETE /leases/site-1/machine-1" {
		t.Fatalf("unexpected delete request %q", requests[1])
	}
}
