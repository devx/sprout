package main

import (
	"net/http"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/platform/config"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
	allocationprovider "github.com/opencenter/openCenter-sprout/internal/providers/allocation"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	ipamprovider "github.com/opencenter/openCenter-sprout/internal/providers/ipam"
	networkprovider "github.com/opencenter/openCenter-sprout/internal/providers/network"
)

func TestBuildProvidersUsesExternalClientsWhenConfigured(t *testing.T) {
	repo := store.NewMemory()

	providers, reports, err := buildProviders(config.Config{
		NetworkProvider:         "external",
		NetworkExternalURL:      "https://network.example.com",
		NetworkExternalToken:    "network-token",
		IPAMProvider:            "external",
		IPAMExternalURL:         "https://ipam.example.com",
		IPAMExternalToken:       "ipam-token",
		DNSProvider:             "external",
		DNSExternalURL:          "https://dns.example.com",
		DNSExternalToken:        "dns-token",
		AllocationProvider:      "external",
		AllocationExternalURL:   "https://allocation.example.com",
		AllocationExternalToken: "allocation-token",
	}, repo, http.DefaultClient)
	if err != nil {
		t.Fatalf("build providers: %v", err)
	}

	if _, ok := providers.Network.(*networkprovider.External); !ok {
		t.Fatalf("expected external network provider, got %T", providers.Network)
	}
	if _, ok := providers.IPAM.(*ipamprovider.External); !ok {
		t.Fatalf("expected external ipam provider, got %T", providers.IPAM)
	}
	if _, ok := providers.DNS.(*dnsprovider.External); !ok {
		t.Fatalf("expected external dns provider, got %T", providers.DNS)
	}
	if _, ok := providers.Allocation.(*allocationprovider.External); !ok {
		t.Fatalf("expected external allocation provider, got %T", providers.Allocation)
	}
	if len(reports) != 4 {
		t.Fatalf("expected provider reports, got %#v", reports)
	}
}
