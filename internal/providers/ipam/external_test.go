package ipam

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExternalAllocateListAndRelease(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-1" {
			t.Fatalf("expected bearer token, got %q", r.Header.Get("Authorization"))
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/allocations":
			var payload map[string]string
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Fatalf("decode allocate payload: %v", err)
			}
			if payload["networkId"] != "network-1" || payload["machineId"] != "machine-1" {
				t.Fatalf("unexpected allocate payload %#v", payload)
			}
			_, _ = w.Write([]byte(`{"id":"alloc-1","networkId":"network-1","machineId":"machine-1","ipAddress":"192.0.2.10","macAddress":"52:54:00:12:34:56","hostname":"node-01","allocatedAt":"2026-04-14T14:00:00Z"}`))
		case r.Method == http.MethodGet && r.URL.Path == "/allocations":
			_, _ = w.Write([]byte(`{"items":[{"id":"alloc-1","networkId":"network-1","machineId":"machine-1","ipAddress":"192.0.2.10","macAddress":"52:54:00:12:34:56","hostname":"node-01","allocatedAt":"2026-04-14T14:00:00Z"}]}`))
		case r.Method == http.MethodDelete && r.URL.Path == "/allocations/network-1/machine-1":
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	provider := NewExternal(server.URL, "token-1", server.Client())

	item, err := provider.Allocate(context.Background(), AllocationRequest{
		NetworkID:  "network-1",
		MachineID:  "machine-1",
		MACAddress: "52:54:00:12:34:56",
		Hostname:   "node-01",
	})
	if err != nil {
		t.Fatalf("allocate: %v", err)
	}
	if item.IPAddress != "192.0.2.10" {
		t.Fatalf("unexpected allocation %#v", item)
	}

	items, err := provider.List(context.Background(), "network-1", "machine-1")
	if err != nil {
		t.Fatalf("list allocations: %v", err)
	}
	if len(items) != 1 || items[0].ID != item.ID {
		t.Fatalf("unexpected list result %#v", items)
	}

	if err := provider.Release(context.Background(), "network-1", "machine-1"); err != nil {
		t.Fatalf("release: %v", err)
	}
}
