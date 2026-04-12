package identity

import "testing"

func TestSPIFFEIDBuildsExpectedPath(t *testing.T) {
	id := SPIFFEID("sprout.local", "site-a", "agent", "agent-1")
	if id != "spiffe://sprout.local/site/site-a/agent/agent-1" {
		t.Fatalf("unexpected spiffe id %q", id)
	}
}
