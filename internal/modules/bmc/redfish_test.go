package bmc

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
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

func TestRedfishSetBootSourcePatchesSystem(t *testing.T) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Fatalf("expected PATCH, got %s", r.Method)
		}
		if r.URL.Path != "/redfish/v1/Systems/system-1" {
			t.Fatalf("unexpected path %q", r.URL.Path)
		}

		var payload map[string]map[string]string
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		if payload["Boot"]["BootSourceOverrideTarget"] != "Pxe" {
			t.Fatalf("unexpected boot target %q", payload["Boot"]["BootSourceOverrideTarget"])
		}

		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	client := NewRedfishClient(staticResolver{
		creds: Credentials{
			Username: "admin",
			Password: "secret",
		},
	}, server.Client())

	if err := client.SetBootSource(context.Background(), Endpoint{
		Address:       server.URL,
		SystemID:      "system-1",
		CredentialRef: "lab-bmc",
	}, machine.BootSourcePXE); err != nil {
		t.Fatalf("set boot source: %v", err)
	}
}

func TestRedfishAttachVirtualMediaPostsInsertMedia(t *testing.T) {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		expected := "/redfish/v1/Managers/BMC/VirtualMedia/CD1/Actions/VirtualMedia.InsertMedia"
		if r.URL.Path != expected {
			t.Fatalf("expected %q, got %q", expected, r.URL.Path)
		}

		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode payload: %v", err)
		}
		if payload["Image"] != "https://cache.example.com/ubuntu.iso" {
			t.Fatalf("unexpected image value %v", payload["Image"])
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	client := NewRedfishClient(staticResolver{
		creds: Credentials{
			Username: "admin",
			Password: "secret",
		},
	}, server.Client())

	if err := client.AttachVirtualMedia(context.Background(), Endpoint{
		Address:       server.URL,
		CredentialRef: "lab-bmc",
	}, "https://cache.example.com/ubuntu.iso"); err != nil {
		t.Fatalf("attach virtual media: %v", err)
	}
}

type staticResolver struct {
	creds Credentials
}

func (s staticResolver) Resolve(context.Context, string) (Credentials, error) {
	return s.creds, nil
}
