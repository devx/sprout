package allocation

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	coreallocation "github.com/opencenter/openCenter-sprout/internal/core/allocation"
)

func TestExternalAllocate(t *testing.T) {
	var authHeader string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader = r.Header.Get("Authorization")
		if r.Method != http.MethodPost || r.URL.Path != "/machine-allocations" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"items":[{"machineId":"machine-1","hostname":"node-01","siteId":"site-1","labels":{"role":"worker"}}]}`))
	}))
	defer server.Close()

	provider := NewExternal(server.URL, "token-1", server.Client())
	items, err := provider.Allocate(context.Background(), coreallocation.Request{
		SiteID:       "site-1",
		Count:        1,
		Labels:       map[string]string{"role": "worker"},
		Architecture: "x86_64",
		MinMemoryMiB: 16384,
		MinDiskBytes: 1073741824,
		NetworkID:    "network-1",
	})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if authHeader != "Bearer token-1" {
		t.Fatalf("expected bearer token, got %q", authHeader)
	}
	if len(items) != 1 || items[0].MachineID != "machine-1" {
		t.Fatalf("unexpected response %#v", items)
	}
}
