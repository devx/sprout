package hwtest

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	corehwtest "github.com/opencenter/openCenter-sprout/internal/core/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

func TestExternalRunSuite(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/suites/run" {
			t.Fatalf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"status":"passed","summary":"hardware test suite passed","checks":[{"name":"cpu-inventory","status":"passed","required":true}]}`))
	}))
	defer server.Close()

	provider := NewExternal(server.URL, "token-1", server.Client())
	result, err := provider.RunSuite(context.Background(), Request{
		Machine: machine.Machine{ID: "machine-1", SiteID: "site-1"},
	})
	if err != nil {
		t.Fatalf("run suite: %v", err)
	}
	if result.Status != corehwtest.StatusPassed || len(result.Checks) != 1 {
		t.Fatalf("unexpected suite result %#v", result)
	}
}
