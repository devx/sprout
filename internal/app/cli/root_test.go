package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSitesHealthCommandRequestsSiteHealthEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/sites/site-1/health" {
			t.Fatalf("expected /v1/sites/site-1/health, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"siteId":"site-1","status":"degraded"}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"sites", "health", "site-1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute sites health command: %v", err)
	}
}

func TestImagesListCommandRequestsImagesEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/images" {
			t.Fatalf("expected /v1/images, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"images", "list"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute images list command: %v", err)
	}
}

func TestMachinesPowerOnCommandRequestsEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/machines/machine-1/actions/power-on" {
			t.Fatalf("expected /v1/machines/machine-1/actions/power-on, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"workflow-1","type":"power-on","status":"pending"}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"machines", "power-on", "machine-1", "--reason", "restore service"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute machines power-on command: %v", err)
	}
}

func TestMachinesRemoteTaskCommandRequestsActionExecutionEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/action-executions" {
			t.Fatalf("expected /v1/action-executions, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"exec-1","action":"remote-task","status":"pending"}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"machines", "remote-task", "machine-1", "--command", "uptime", "--approval-id", "approval-1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute machines remote-task command: %v", err)
	}
}

func TestPolicyDecisionsListCommandRequestsEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/policy-decisions" {
			t.Fatalf("expected /v1/policy-decisions, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"policy-decisions", "list"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute policy-decisions list command: %v", err)
	}
}

func TestSyncJobsListCommandRequestsEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/sync-jobs" {
			t.Fatalf("expected /v1/sync-jobs, got %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[]}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"sync-jobs", "list"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute sync-jobs list command: %v", err)
	}
}

func TestIntegrationJobsRunCommandRequestsEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/integration-jobs/job-1/actions/run" {
			t.Fatalf("expected /v1/integration-jobs/job-1/actions/run, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"job-1","status":"succeeded"}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"integration-jobs", "run", "job-1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute integration-jobs run command: %v", err)
	}
}

func TestNetworksCreateCommandRequestsEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/networks" {
			t.Fatalf("expected /v1/networks, got %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("expected POST, got %s", r.Method)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if payload["siteId"] != "site-1" || payload["name"] != "provisioning" || payload["cidr"] != "192.0.2.0/24" {
			t.Fatalf("unexpected request payload %#v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"network-1","siteId":"site-1","name":"provisioning"}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"networks", "create", "--site-id", "site-1", "--name", "provisioning", "--cidr", "192.0.2.0/24", "--gateway", "192.0.2.1", "--dns", "1.1.1.1,8.8.8.8", "--range-start", "192.0.2.10", "--range-end", "192.0.2.50", "--vlan-id", "120"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute networks create command: %v", err)
	}
}

func TestMachinesProvisionCommandIncludesNetworkID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/machines/machine-1/actions/provision" {
			t.Fatalf("expected provision endpoint, got %s", r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if payload["networkId"] != "network-1" {
			t.Fatalf("expected networkId in payload, got %#v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"workflow-1","type":"provision","status":"pending"}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"machines", "provision", "machine-1", "--image-ref", "ubuntu-24.04", "--profile-ref", "default", "--network-id", "network-1"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute machines provision command: %v", err)
	}
}

func TestMachinesCreateCommandIncludesInterfaces(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/machines" {
			t.Fatalf("expected /v1/machines, got %s", r.URL.Path)
		}
		var payload struct {
			SiteID     string `json:"siteId"`
			Interfaces []struct {
				ID         string `json:"id"`
				Name       string `json:"name"`
				MACAddress string `json:"macAddress"`
				PXEEnabled bool   `json:"pxeEnabled"`
			} `json:"interfaces"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if payload.SiteID != "site-1" || len(payload.Interfaces) != 1 || !payload.Interfaces[0].PXEEnabled {
			t.Fatalf("unexpected request payload %#v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"machine-1","siteId":"site-1","architecture":"x86_64","lifecycleState":"discovered","powerState":"unknown","labels":{},"interfaces":[{"id":"iface-1","name":"eth0","macAddress":"52:54:00:12:34:56","pxeEnabled":true}]}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"machines", "create", "--site-id", "site-1", "--hostname", "node-01", "--architecture", "x86_64", "--interface", "id=iface-1,name=eth0,macAddress=52:54:00:12:34:56,pxeEnabled=true,networkName=provisioning"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute machines create command: %v", err)
	}
}

func TestMachinesAllocateCommandRequestsEndpoint(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/machine-allocations" {
			t.Fatalf("expected /v1/machine-allocations, got %s", r.URL.Path)
		}
		var payload map[string]any
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if payload["siteId"] != "site-1" || payload["count"] != float64(2) {
			t.Fatalf("unexpected request payload %#v", payload)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"items":[{"machineId":"machine-1","hostname":"node-01"}]}`))
	}))
	defer server.Close()

	cmd := NewRootCommand(Config{
		BaseURL: server.URL,
		Token:   "token-1",
	})
	var stdout bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stdout)
	cmd.SetArgs([]string{"machines", "allocate", "--site-id", "site-1", "--count", "2", "--label", "role=worker", "--architecture", "x86_64", "--min-memory-mib", "16384"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("execute machines allocate command: %v", err)
	}
}

func TestImagePresetsAndImportPresetCommands(t *testing.T) {
	var seenArtifact, seenImage, seenSync bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/v1/image-presets":
			_, _ = w.Write([]byte(`{"items":[{"id":"ubuntu-24.04-x86_64","osFamily":"ubuntu","version":"24.04","architecture":"x86_64","name":"Ubuntu 24.04 LTS (x86_64)","defaultPrefix":"ubuntu/24.04/x86_64","kernelPath":"vmlinuz","initrdPath":"initrd","stage2Path":"live-server.iso","recommendedCmdline":"ip=dhcp autoinstall","upstream":{"osFamily":"ubuntu","version":"24.04","architecture":"x86_64"}}]}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/artifacts":
			seenArtifact = true
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode artifact body: %v", err)
			}
			upstream, ok := body["upstream"].(map[string]any)
			if !ok || upstream["osFamily"] != "ubuntu" || upstream["includeStage2"] != true {
				t.Fatalf("unexpected upstream payload: %#v", body["upstream"])
			}
			_, _ = w.Write([]byte(`{"id":"art-1","ref":"ubuntu-24.04-x86_64-cache"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/images":
			seenImage = true
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("decode image body: %v", err)
			}
			if body["osFamily"] != "ubuntu" || body["stage2Path"] != "live-server.iso" {
				t.Fatalf("unexpected image body: %#v", body)
			}
			_, _ = w.Write([]byte(`{"id":"img-1","ref":"ubuntu-24.04-x86_64"}`))
		case r.Method == http.MethodPost && r.URL.Path == "/v1/sync-jobs":
			seenSync = true
			_, _ = w.Write([]byte(`{"id":"job-1","status":"pending"}`))
		default:
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
		}
	}))
	defer server.Close()

	listCmd := NewRootCommand(Config{BaseURL: server.URL, Token: "token-1"})
	var listOut bytes.Buffer
	listCmd.SetOut(&listOut)
	listCmd.SetArgs([]string{"image-presets", "list", "--os-family", "ubuntu"})
	if err := listCmd.Execute(); err != nil {
		t.Fatalf("execute image-presets list: %v", err)
	}

	importCmd := NewRootCommand(Config{BaseURL: server.URL, Token: "token-1"})
	var importOut bytes.Buffer
	importCmd.SetOut(&importOut)
	importCmd.SetArgs([]string{"images", "import-preset", "--preset-id", "ubuntu-24.04-x86_64", "--site-id", "site-1", "--include-stage2", "--sync"})
	if err := importCmd.Execute(); err != nil {
		t.Fatalf("execute images import-preset: %v", err)
	}
	if !seenArtifact || !seenImage || !seenSync {
		t.Fatalf("expected artifact, image, and sync requests; got artifact=%t image=%t sync=%t", seenArtifact, seenImage, seenSync)
	}
}
