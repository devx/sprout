package main

import (
	"net/http"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/platform/config"
	dhcpprovider "github.com/opencenter/openCenter-sprout/internal/providers/dhcp"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	hwtestprovider "github.com/opencenter/openCenter-sprout/internal/providers/hwtest"
)

func TestBuildProvidersUsesExternalClientsWhenConfigured(t *testing.T) {
	providers, reports, err := buildProviders(config.Config{
		DHCPProvider:        "external",
		DHCPExternalURL:     "https://dhcp.example.com",
		DHCPExternalToken:   "dhcp-token",
		DNSProvider:         "external",
		DNSExternalURL:      "https://dns.example.com",
		DNSExternalToken:    "dns-token",
		HWTestProvider:      "external",
		HWTestExternalURL:   "https://hwtest.example.com",
		HWTestExternalToken: "hwtest-token",
	}, http.DefaultClient, nil)
	if err != nil {
		t.Fatalf("build providers: %v", err)
	}
	if _, ok := providers.DHCP.(*dhcpprovider.External); !ok {
		t.Fatalf("expected external DHCP provider, got %T", providers.DHCP)
	}
	if _, ok := providers.DNS.(*dnsprovider.External); !ok {
		t.Fatalf("expected external DNS provider, got %T", providers.DNS)
	}
	if _, ok := providers.HWTest.(*hwtestprovider.External); !ok {
		t.Fatalf("expected external HW test provider, got %T", providers.HWTest)
	}
	if len(reports) != 3 {
		t.Fatalf("expected provider reports, got %#v", reports)
	}
}
