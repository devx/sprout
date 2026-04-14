package dns

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExternalEnsureAndDeleteRecord(t *testing.T) {
	requests := make([]string, 0, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	provider := NewExternal(server.URL, "token-1", server.Client())
	if err := provider.EnsureRecord(context.Background(), Record{
		SiteID:    "site-1",
		MachineID: "machine-1",
		Zone:      "provisioning.sprout.local",
		Hostname:  "node-01",
		Address:   "192.0.2.10",
	}); err != nil {
		t.Fatalf("ensure record: %v", err)
	}
	if err := provider.DeleteRecord(context.Background(), "provisioning.sprout.local", "node-01"); err != nil {
		t.Fatalf("delete record: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected two requests, got %d", len(requests))
	}
	if requests[0] != "PUT /records/provisioning.sprout.local/node-01" {
		t.Fatalf("unexpected ensure request %q", requests[0])
	}
	if requests[1] != "DELETE /records/provisioning.sprout.local/node-01" {
		t.Fatalf("unexpected delete request %q", requests[1])
	}
}
