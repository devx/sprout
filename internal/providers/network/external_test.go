package network

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestExternalListAndGetNetwork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer token-1" {
			t.Fatalf("expected bearer token, got %q", r.Header.Get("Authorization"))
		}
		switch r.URL.Path {
		case "/networks":
			_, _ = w.Write([]byte(`{"items":[{"id":"network-1","siteId":"site-1","name":"provisioning","cidr":"192.0.2.0/24","gateway":"192.0.2.1","dns":["1.1.1.1"],"rangeStart":"192.0.2.10","rangeEnd":"192.0.2.50","purpose":"provisioning"}]}`))
		case "/networks/network-1":
			_, _ = w.Write([]byte(`{"id":"network-1","siteId":"site-1","name":"provisioning","cidr":"192.0.2.0/24","gateway":"192.0.2.1","dns":["1.1.1.1"],"rangeStart":"192.0.2.10","rangeEnd":"192.0.2.50","purpose":"provisioning"}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	provider := NewExternal(server.URL, "token-1", server.Client())

	items, err := provider.ListNetworks(context.Background(), "site-1")
	if err != nil {
		t.Fatalf("list networks: %v", err)
	}
	if len(items) != 1 || items[0].ID != "network-1" {
		t.Fatalf("unexpected list result %#v", items)
	}

	item, err := provider.GetNetwork(context.Background(), "network-1")
	if err != nil {
		t.Fatalf("get network: %v", err)
	}
	if item.Gateway != "192.0.2.1" {
		t.Fatalf("unexpected network %#v", item)
	}
}
