package api

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

func TestCreateSiteAndListAuditEvents(t *testing.T) {
	svc := controlplane.NewService(store.NewMemory(), controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-viewers":   auth.RoleViewer,
			"sprout-operators": auth.RoleOperator,
			"sprout-admins":    auth.RoleAdmin,
		},
	})
	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token":  {Subject: "admin-1", Groups: []string{"sprout-admins"}},
				"viewer-token": {Subject: "viewer-1", Groups: []string{"sprout-viewers"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/v1/sites", bytes.NewBufferString(`{"name":"Lab A","slug":"lab-a"}`))
	createReq.Header.Set("Authorization", "Bearer admin-token")
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createResp.Code, createResp.Body.String())
	}

	auditReq := httptest.NewRequest(http.MethodGet, "/v1/audit-events", nil)
	auditReq.Header.Set("Authorization", "Bearer viewer-token")
	auditResp := httptest.NewRecorder()
	handler.ServeHTTP(auditResp, auditReq)
	if auditResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", auditResp.Code, auditResp.Body.String())
	}

	var payload struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.NewDecoder(auditResp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode audit payload: %v", err)
	}
	if len(payload.Items) == 0 {
		t.Fatalf("expected audit events in response")
	}
}

func TestViewerCannotCreateSite(t *testing.T) {
	svc := controlplane.NewService(store.NewMemory(), controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-viewers": auth.RoleViewer,
		},
	})
	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"viewer-token": {Subject: "viewer-1", Groups: []string{"sprout-viewers"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/sites", bytes.NewBufferString(`{"name":"Lab A","slug":"lab-a"}`))
	req.Header.Set("Authorization", "Bearer viewer-token")
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)

	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", resp.Code, resp.Body.String())
	}
}

func TestRegisterAndListAgents(t *testing.T) {
	svc := controlplane.NewService(store.NewMemory(), controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins": auth.RoleAdmin,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token": {Subject: "admin-1", Groups: []string{"sprout-admins"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	registerReq := httptest.NewRequest(http.MethodPost, "/v1/agents/registrations", bytes.NewBufferString(`{"siteId":"`+siteRecord.ID+`","agentName":"agent-a","version":"0.1.0","capabilities":["commission","provision","power-cycle"]}`))
	registerReq.Header.Set("X-Sprout-Registration-Token", "sprout-registration-token")
	registerReq.Header.Set("Content-Type", "application/json")
	registerResp := httptest.NewRecorder()
	handler.ServeHTTP(registerResp, registerReq)
	if registerResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", registerResp.Code, registerResp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/agents?siteId="+siteRecord.ID, nil)
	listReq.Header.Set("Authorization", "Bearer admin-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}
}

func TestCreateAndListNetworks(t *testing.T) {
	svc := controlplane.NewService(store.NewMemory(), controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins": auth.RoleAdmin,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token": {Subject: "admin-1", Groups: []string{"sprout-admins"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/v1/networks", bytes.NewBufferString(`{"siteId":"`+siteRecord.ID+`","name":"provisioning","cidr":"192.0.2.0/24","gateway":"192.0.2.1","dns":["1.1.1.1","8.8.8.8"],"rangeStart":"192.0.2.10","rangeEnd":"192.0.2.50","vlanId":120,"purpose":"provisioning"}`))
	createReq.Header.Set("Authorization", "Bearer admin-token")
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createResp.Code, createResp.Body.String())
	}

	var created struct {
		ID      string   `json:"id"`
		SiteID  string   `json:"siteId"`
		Name    string   `json:"name"`
		DNS     []string `json:"dns"`
		Purpose string   `json:"purpose"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if created.SiteID != siteRecord.ID || created.Name != "provisioning" || len(created.DNS) != 2 || created.Purpose != "provisioning" {
		t.Fatalf("unexpected created network %#v", created)
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/networks?siteId="+siteRecord.ID, nil)
	listReq.Header.Set("Authorization", "Bearer admin-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}

	var payload struct {
		Items []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"items"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(payload.Items) != 1 || payload.Items[0].ID != created.ID || payload.Items[0].Name != "provisioning" {
		t.Fatalf("unexpected list payload %#v", payload)
	}
}

func TestCreateMachinePersistsInterfaces(t *testing.T) {
	svc := controlplane.NewService(store.NewMemory(), controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins": auth.RoleAdmin,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token": {Subject: "admin-1", Groups: []string{"sprout-admins"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/machines", bytes.NewBufferString(`{"siteId":"`+siteRecord.ID+`","hostname":"node-01","architecture":"x86_64","interfaces":[{"id":"iface-1","name":"eth0","macAddress":"52:54:00:12:34:56","pxeEnabled":true,"networkName":"provisioning"}]}`))
	req.Header.Set("Authorization", "Bearer admin-token")
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Interfaces []machine.Interface `json:"interfaces"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if len(payload.Interfaces) != 1 || payload.Interfaces[0].MACAddress != "52:54:00:12:34:56" {
		t.Fatalf("expected interface to be persisted, got %#v", payload.Interfaces)
	}
}

func TestListIPAllocations(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if _, err := svc.CreateImage(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateImageInput{
		Ref:          "ubuntu-24.04",
		Name:         "Ubuntu 24.04",
		Architecture: "x86_64",
		ArtifactRef:  "ubuntu-cache",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initrd",
	}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	if _, err := svc.CreateProfile(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateProfileInput{
		Ref:                 "default",
		Name:                "Default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\n",
	}); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	networkRecord, err := svc.CreateNetwork(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateNetworkInput{
		SiteID:     siteRecord.ID,
		Name:       "provisioning",
		CIDR:       "192.0.2.0/24",
		Gateway:    "192.0.2.1",
		DNS:        []string{"1.1.1.1"},
		RangeStart: "192.0.2.10",
		RangeEnd:   "192.0.2.50",
	})
	if err != nil {
		t.Fatalf("create network: %v", err)
	}
	host, err := svc.CreateMachine(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}
	host.Interfaces = []machine.Interface{{
		ID:         "iface-1",
		Name:       "eth0",
		MACAddress: "52:54:00:12:34:56",
		PXEEnabled: true,
	}}
	if err := memStore.UpdateMachine(ctx, host); err != nil {
		t.Fatalf("update machine: %v", err)
	}
	if _, err := svc.StartWorkflow(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
		NetworkID:  networkRecord.ID,
	}); err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/ip-allocations?machineId="+host.ID, nil)
	req.Header.Set("Authorization", "Bearer operator-token")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Items []struct {
			MachineID string `json:"machineId"`
			NetworkID string `json:"networkId"`
			IPAddress string `json:"ipAddress"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(payload.Items) != 1 || payload.Items[0].MachineID != host.ID || payload.Items[0].NetworkID != networkRecord.ID || payload.Items[0].IPAddress == "" {
		t.Fatalf("unexpected IP allocations payload %#v", payload)
	}
}

func TestAllocateMachines(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.CreateMachine(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
		Labels:       map[string]string{"role": "worker", "memoryMiB": "32768"},
		Interfaces: []machine.Interface{{
			ID:         "iface-1",
			Name:       "eth0",
			MACAddress: "52:54:00:12:34:56",
			PXEEnabled: true,
		}},
		ReplaceInterfaces: true,
	}); err != nil {
		t.Fatalf("create machine: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/machine-allocations", bytes.NewBufferString(`{"siteId":"`+siteRecord.ID+`","count":1,"labels":{"role":"worker"},"architecture":"x86_64","minMemoryMiB":16384}`))
	req.Header.Set("Authorization", "Bearer operator-token")
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Items []struct {
			Hostname string `json:"hostname"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(payload.Items) != 1 || payload.Items[0].Hostname != "node-01" {
		t.Fatalf("unexpected allocation payload %#v", payload)
	}
}

func TestGetWorkflowEvents(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	host, err := svc.CreateMachine(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateDiscovered,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	if _, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}

	run, err := svc.StartWorkflow(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.TypeCommission,
		Reason:    "commission for adoption",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	if err := svc.HandleWorkflowStatus(context.Background(), messaging.WorkflowStatus{
		WorkflowID:    run.ID,
		MachineID:     host.ID,
		SiteID:        siteRecord.ID,
		AgentID:       "agent-1",
		Type:          workflow.TypeCommission,
		Status:        workflow.StatusSucceeded,
		ResultSummary: "commissioned",
	}); err != nil {
		t.Fatalf("handle workflow status: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/workflows/"+run.ID+"/events", nil)
	req.Header.Set("Authorization", "Bearer operator-token")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode workflow events payload: %v", err)
	}
	if len(payload.Items) != 2 {
		t.Fatalf("expected 2 workflow events, got %d", len(payload.Items))
	}
}

func TestDiscoveriesAcceptAndSiteHealthEndpoints(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	agentRecord, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token")
	if err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if err := svc.HandleDiscoveryReport(context.Background(), messaging.DiscoveryReport{
		SiteID:       siteRecord.ID,
		AgentID:      agentRecord.ID,
		Source:       "redfish",
		Hostname:     "node-01",
		SerialNumber: "serial-1",
		Architecture: "x86_64",
	}); err != nil {
		t.Fatalf("handle discovery report: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	listReq := httptest.NewRequest(http.MethodGet, "/v1/discoveries?siteId="+siteRecord.ID, nil)
	listReq.Header.Set("Authorization", "Bearer operator-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}

	var listPayload struct {
		Items []discovery.Record `json:"items"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&listPayload); err != nil {
		t.Fatalf("decode discoveries payload: %v", err)
	}
	if len(listPayload.Items) != 1 {
		t.Fatalf("expected 1 discovery, got %d", len(listPayload.Items))
	}

	acceptReq := httptest.NewRequest(http.MethodPost, "/v1/discoveries/"+listPayload.Items[0].ID+"/actions/accept", nil)
	acceptReq.Header.Set("Authorization", "Bearer operator-token")
	acceptResp := httptest.NewRecorder()
	handler.ServeHTTP(acceptResp, acceptReq)
	if acceptResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", acceptResp.Code, acceptResp.Body.String())
	}

	healthReq := httptest.NewRequest(http.MethodGet, "/v1/sites/"+siteRecord.ID+"/health", nil)
	healthReq.Header.Set("Authorization", "Bearer operator-token")
	healthResp := httptest.NewRecorder()
	handler.ServeHTTP(healthResp, healthReq)
	if healthResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", healthResp.Code, healthResp.Body.String())
	}
}

func TestProvisioningResourceEndpoints(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})
	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	artifactReq := httptest.NewRequest(http.MethodPost, "/v1/artifacts", bytes.NewBufferString(`{"ref":"ubuntu-cache","name":"Ubuntu Cache","backend":"filesystem","baseUrl":"http://cache.site.example.com/artifacts","prefix":"ubuntu/24.04"}`))
	artifactReq.Header.Set("Authorization", "Bearer operator-token")
	artifactReq.Header.Set("Content-Type", "application/json")
	artifactResp := httptest.NewRecorder()
	handler.ServeHTTP(artifactResp, artifactReq)
	if artifactResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", artifactResp.Code, artifactResp.Body.String())
	}

	imageReq := httptest.NewRequest(http.MethodPost, "/v1/images", bytes.NewBufferString(`{"ref":"ubuntu-24.04","name":"Ubuntu 24.04","architecture":"x86_64","artifactRef":"ubuntu-cache","kernelPath":"vmlinuz","initrdPath":"initrd"}`))
	imageReq.Header.Set("Authorization", "Bearer operator-token")
	imageReq.Header.Set("Content-Type", "application/json")
	imageResp := httptest.NewRecorder()
	handler.ServeHTTP(imageResp, imageReq)
	if imageResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", imageResp.Code, imageResp.Body.String())
	}

	profileReq := httptest.NewRequest(http.MethodPost, "/v1/profiles", bytes.NewBufferString("{\"ref\":\"default\",\"name\":\"Default\",\"cloudConfigTemplate\":\"#cloud-config\\nhostname: {{ hostname }}\\n\"}"))
	profileReq.Header.Set("Authorization", "Bearer operator-token")
	profileReq.Header.Set("Content-Type", "application/json")
	profileResp := httptest.NewRecorder()
	handler.ServeHTTP(profileResp, profileReq)
	if profileResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", profileResp.Code, profileResp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/images", nil)
	listReq.Header.Set("Authorization", "Bearer operator-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}

	var payload struct {
		Items []provisioning.Image `json:"items"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode image payload: %v", err)
	}
	if len(payload.Items) != 1 || payload.Items[0].Ref != "ubuntu-24.04" {
		t.Fatalf("expected created image in list response")
	}
}

func TestMachineImageActionEndpointAcceptsRequest(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"image"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
		BMC: &machine.BMC{
			Address:      "https://bmc.lab-a.example.com",
			Protocol:     "redfish",
			SystemID:     "system-1",
			Capabilities: []string{"virtual-media", "boot-source", "power-control"},
		},
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodPost, "/v1/machines/"+host.ID+"/actions/image", bytes.NewBufferString(`{"reason":"image from virtual media","mediaUrl":"https://cache.example.com/ubuntu.iso","bootSource":"virtual-media"}`))
	req.Header.Set("Authorization", "Bearer operator-token")
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", resp.Code, resp.Body.String())
	}
}

func TestCreateApprovalAndActionExecutionEndpoints(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"release"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateProvisioned,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token":    {Subject: "admin-1", Groups: []string{"sprout-admins"}},
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	approvalReq := httptest.NewRequest(http.MethodPost, "/v1/approvals", bytes.NewBufferString(`{"machineId":"`+host.ID+`","action":"release","decision":"approved","reason":"change approved"}`))
	approvalReq.Header.Set("Authorization", "Bearer admin-token")
	approvalReq.Header.Set("Content-Type", "application/json")
	approvalResp := httptest.NewRecorder()
	handler.ServeHTTP(approvalResp, approvalReq)
	if approvalResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", approvalResp.Code, approvalResp.Body.String())
	}

	var approvalPayload map[string]any
	if err := json.NewDecoder(approvalResp.Body).Decode(&approvalPayload); err != nil {
		t.Fatalf("decode approval payload: %v", err)
	}
	approvalID, _ := approvalPayload["id"].(string)
	if approvalID == "" {
		t.Fatalf("expected approval id in response")
	}

	executionReq := httptest.NewRequest(http.MethodPost, "/v1/action-executions", bytes.NewBufferString(`{"machineId":"`+host.ID+`","action":"release","reason":"release host","approvalId":"`+approvalID+`"}`))
	executionReq.Header.Set("Authorization", "Bearer operator-token")
	executionReq.Header.Set("Content-Type", "application/json")
	executionResp := httptest.NewRecorder()
	handler.ServeHTTP(executionResp, executionReq)
	if executionResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", executionResp.Code, executionResp.Body.String())
	}
}

func TestActionExecutionRejectsUnsafeRemoteTask(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"remote-task"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token":    {Subject: "admin-1", Groups: []string{"sprout-admins"}},
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	approvalReq := httptest.NewRequest(http.MethodPost, "/v1/approvals", bytes.NewBufferString(`{"machineId":"`+host.ID+`","action":"remote-task","decision":"approved","reason":"change approved"}`))
	approvalReq.Header.Set("Authorization", "Bearer admin-token")
	approvalReq.Header.Set("Content-Type", "application/json")
	approvalResp := httptest.NewRecorder()
	handler.ServeHTTP(approvalResp, approvalReq)
	if approvalResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", approvalResp.Code, approvalResp.Body.String())
	}

	var approvalPayload map[string]any
	if err := json.NewDecoder(approvalResp.Body).Decode(&approvalPayload); err != nil {
		t.Fatalf("decode approval payload: %v", err)
	}
	approvalID, _ := approvalPayload["id"].(string)

	executionReq := httptest.NewRequest(http.MethodPost, "/v1/action-executions", bytes.NewBufferString(`{"machineId":"`+host.ID+`","action":"remote-task","reason":"inspect host","approvalId":"`+approvalID+`","command":"echo ok; shutdown -h now"}`))
	executionReq.Header.Set("Authorization", "Bearer operator-token")
	executionReq.Header.Set("Content-Type", "application/json")
	executionResp := httptest.NewRecorder()
	handler.ServeHTTP(executionResp, executionReq)
	if executionResp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", executionResp.Code, executionResp.Body.String())
	}
}

func TestSiteScopedOperatorCannotReadOtherSite(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins": auth.RoleAdmin,
		},
	})

	siteA, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site A: %v", err)
	}
	siteB, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab B",
		Slug: "lab-b",
	})
	if err != nil {
		t.Fatalf("create site B: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"site-a-operator": {Subject: "operator-a", Groups: []string{"sprout-site:" + siteA.ID + ":operator"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	req := httptest.NewRequest(http.MethodGet, "/v1/sites/"+siteB.ID+"/health", nil)
	req.Header.Set("Authorization", "Bearer site-a-operator")
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d: %s", resp.Code, resp.Body.String())
	}
}

func TestPolicyDecisionsEndpointListsDeniedDecision(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"remote-task"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"admin-token":    {Subject: "admin-1", Groups: []string{"sprout-admins"}},
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	approvalReq := httptest.NewRequest(http.MethodPost, "/v1/approvals", bytes.NewBufferString(`{"machineId":"`+host.ID+`","action":"remote-task","decision":"approved","reason":"change approved"}`))
	approvalReq.Header.Set("Authorization", "Bearer admin-token")
	approvalReq.Header.Set("Content-Type", "application/json")
	approvalResp := httptest.NewRecorder()
	handler.ServeHTTP(approvalResp, approvalReq)
	if approvalResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", approvalResp.Code, approvalResp.Body.String())
	}

	var approvalPayload map[string]any
	if err := json.NewDecoder(approvalResp.Body).Decode(&approvalPayload); err != nil {
		t.Fatalf("decode approval payload: %v", err)
	}
	approvalID, _ := approvalPayload["id"].(string)

	executionReq := httptest.NewRequest(http.MethodPost, "/v1/action-executions", bytes.NewBufferString(`{"machineId":"`+host.ID+`","action":"remote-task","reason":"inspect host","approvalId":"`+approvalID+`","command":"echo ok; shutdown -h now"}`))
	executionReq.Header.Set("Authorization", "Bearer operator-token")
	executionReq.Header.Set("Content-Type", "application/json")
	executionResp := httptest.NewRecorder()
	handler.ServeHTTP(executionResp, executionReq)
	if executionResp.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", executionResp.Code, executionResp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/policy-decisions?machineId="+host.ID, nil)
	listReq.Header.Set("Authorization", "Bearer operator-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}
}

func TestSyncJobEndpoints(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(context.Background(), "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"artifact-sync"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/v1/sync-jobs", bytes.NewBufferString(`{"siteId":"`+siteRecord.ID+`","artifactRef":"ubuntu-cache","mode":"preseed"}`))
	createReq.Header.Set("Authorization", "Bearer operator-token")
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createResp.Code, createResp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/sync-jobs?siteId="+siteRecord.ID, nil)
	listReq.Header.Set("Authorization", "Bearer operator-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}
}

func TestIntegrationJobEndpointsExportMetadataAndExposeMetrics(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.CreateMachine(context.Background(), controlplane.Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		SerialNumber: "serial-1",
		Lifecycle:    machine.StateProvisioned,
	}); err != nil {
		t.Fatalf("create machine: %v", err)
	}

	exported := make(chan []byte, 1)
	sink := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		exported <- body
		w.WriteHeader(http.StatusAccepted)
	}))
	defer sink.Close()

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/v1/integration-jobs", bytes.NewBufferString(`{"name":"lab-a-export","siteId":"`+siteRecord.ID+`","kind":"metadata-export","provider":"webhook","endpoint":"`+sink.URL+`"}`))
	createReq.Header.Set("Authorization", "Bearer operator-token")
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createResp.Code, createResp.Body.String())
	}
	if createResp.Header().Get("X-Request-Id") == "" {
		t.Fatalf("expected X-Request-Id header")
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create payload: %v", err)
	}
	if created.ID == "" {
		t.Fatalf("expected integration job id")
	}

	runReq := httptest.NewRequest(http.MethodPost, "/v1/integration-jobs/"+created.ID+"/actions/run", nil)
	runReq.Header.Set("Authorization", "Bearer operator-token")
	runResp := httptest.NewRecorder()
	handler.ServeHTTP(runResp, runReq)
	if runResp.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", runResp.Code, runResp.Body.String())
	}

	payload := <-exported
	if !strings.Contains(string(payload), `"machines"`) {
		t.Fatalf("expected metadata export payload to include machines, got %s", string(payload))
	}

	metricsReq := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	metricsResp := httptest.NewRecorder()
	handler.ServeHTTP(metricsResp, metricsReq)
	if metricsResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", metricsResp.Code, metricsResp.Body.String())
	}
	metricsBody := metricsResp.Body.String()
	if !strings.Contains(metricsBody, `sprout_http_requests_total{method="POST",path="/v1/integration-jobs",status="201"}`) {
		t.Fatalf("expected integration job request metric, got %s", metricsBody)
	}
	if !strings.Contains(metricsBody, `sprout_integration_job_runs_total{kind="metadata-export",provider="webhook",status="succeeded"} 1`) {
		t.Fatalf("expected integration job run metric, got %s", metricsBody)
	}
}

func TestIntegrationJobRunImportsInventory(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(context.Background(), controlplane.Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	source := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[{"hostname":"imported-01","serialNumber":"serial-imported","architecture":"x86_64","assetTag":"asset-1","interfaces":[{"id":"iface-1","name":"eth0","macAddress":"52:54:00:12:34:56","pxeEnabled":true,"networkName":"provisioning"}]}]}`))
	}))
	defer source.Close()

	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
		RegistrationToken: "sprout-registration-token",
	})

	createReq := httptest.NewRequest(http.MethodPost, "/v1/integration-jobs", bytes.NewBufferString(`{"name":"lab-a-import","siteId":"`+siteRecord.ID+`","kind":"inventory-import","provider":"http","endpoint":"`+source.URL+`"}`))
	createReq.Header.Set("Authorization", "Bearer operator-token")
	createReq.Header.Set("Content-Type", "application/json")
	createResp := httptest.NewRecorder()
	handler.ServeHTTP(createResp, createReq)
	if createResp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", createResp.Code, createResp.Body.String())
	}

	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(createResp.Body).Decode(&created); err != nil {
		t.Fatalf("decode create payload: %v", err)
	}

	runReq := httptest.NewRequest(http.MethodPost, "/v1/integration-jobs/"+created.ID+"/actions/run", nil)
	runReq.Header.Set("Authorization", "Bearer operator-token")
	runResp := httptest.NewRecorder()
	handler.ServeHTTP(runResp, runReq)
	if runResp.Code != http.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", runResp.Code, runResp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/v1/machines?siteId="+siteRecord.ID, nil)
	listReq.Header.Set("Authorization", "Bearer operator-token")
	listResp := httptest.NewRecorder()
	handler.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", listResp.Code, listResp.Body.String())
	}

	var payload struct {
		Items []machine.Machine `json:"items"`
	}
	if err := json.NewDecoder(listResp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode machines payload: %v", err)
	}
	if len(payload.Items) != 1 || payload.Items[0].Hostname != "imported-01" {
		t.Fatalf("expected imported machine in site inventory, got %+v", payload.Items)
	}
	if len(payload.Items[0].Interfaces) != 1 || payload.Items[0].Interfaces[0].MACAddress != "52:54:00:12:34:56" {
		t.Fatalf("expected imported interfaces to be preserved, got %+v", payload.Items[0].Interfaces)
	}
}

func TestImagePresetsAndUpstreamArtifactEndpoints(t *testing.T) {
	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})
	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
	})

	presetsReq := httptest.NewRequest(http.MethodGet, "/v1/image-presets?osFamily=ubuntu", nil)
	presetsReq.Header.Set("Authorization", "Bearer operator-token")
	presetsResp := httptest.NewRecorder()
	handler.ServeHTTP(presetsResp, presetsReq)
	if presetsResp.Code != http.StatusOK {
		t.Fatalf("expected 200 for image-presets, got %d: %s", presetsResp.Code, presetsResp.Body.String())
	}
	var presetsPayload struct {
		Items []provisioning.ImagePreset `json:"items"`
	}
	if err := json.NewDecoder(presetsResp.Body).Decode(&presetsPayload); err != nil {
		t.Fatalf("decode presets: %v", err)
	}
	if len(presetsPayload.Items) != 4 {
		t.Fatalf("expected 4 ubuntu presets (24.04 & 26.04 x 2 arches), got %d", len(presetsPayload.Items))
	}

	artReq := httptest.NewRequest(http.MethodPost, "/v1/artifacts", bytes.NewBufferString(`{
		"ref":"ubuntu-26.04-cache",
		"name":"Ubuntu 26.04 Cache",
		"backend":"filesystem",
		"baseUrl":"http://localhost:8081/artifacts",
		"prefix":"ubuntu/26.04/x86_64",
		"upstream":{"osFamily":"ubuntu","version":"26.04","architecture":"x86_64","includeStage2":true}
	}`))
	artReq.Header.Set("Authorization", "Bearer operator-token")
	artReq.Header.Set("Content-Type", "application/json")
	artResp := httptest.NewRecorder()
	handler.ServeHTTP(artResp, artReq)
	if artResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating upstream artifact, got %d: %s", artResp.Code, artResp.Body.String())
	}

	imgReq := httptest.NewRequest(http.MethodPost, "/v1/images", bytes.NewBufferString(`{
		"ref":"ubuntu-26.04-x86_64",
		"name":"Ubuntu 26.04 LTS",
		"architecture":"x86_64",
		"osFamily":"ubuntu",
		"artifactRef":"ubuntu-26.04-cache",
		"kernelPath":"vmlinuz",
		"initrdPath":"initrd",
		"stage2Path":"live-server.iso"
	}`))
	imgReq.Header.Set("Authorization", "Bearer operator-token")
	imgReq.Header.Set("Content-Type", "application/json")
	imgResp := httptest.NewRecorder()
	handler.ServeHTTP(imgResp, imgReq)
	if imgResp.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating os-aware image, got %d: %s", imgResp.Code, imgResp.Body.String())
	}
}

func TestTalosFactoryCatalogEndpoints(t *testing.T) {
	factorySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/versions":
			_, _ = w.Write([]byte(`["v1.13.13","v1.14.8"]`))
		case "/version/v1.14.8/extensions/official":
			_, _ = w.Write([]byte(`[{"name":"siderolabs/btrfs","ref":"ghcr.io/siderolabs/btrfs:v1.14.8","description":"btrfs tools"}]`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer factorySrv.Close()

	memStore := store.NewMemory()
	svc := controlplane.NewService(memStore, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
		TalosFactoryURL: factorySrv.URL,
	})
	handler := NewServer(svc, Config{
		Verifier: fakeVerifier{
			tokens: map[string]auth.Claims{
				"operator-token": {Subject: "operator-1", Groups: []string{"sprout-operators"}},
			},
		},
	})

	verReq := httptest.NewRequest(http.MethodGet, "/v1/talos/versions", nil)
	verReq.Header.Set("Authorization", "Bearer operator-token")
	verResp := httptest.NewRecorder()
	handler.ServeHTTP(verResp, verReq)
	if verResp.Code != http.StatusOK || !bytes.Contains(verResp.Body.Bytes(), []byte("v1.14.8")) {
		t.Fatalf("expected 200 with v1.14.8, got %d: %s", verResp.Code, verResp.Body.String())
	}

	extReq := httptest.NewRequest(http.MethodGet, "/v1/talos/extensions?version=v1.14.8", nil)
	extReq.Header.Set("Authorization", "Bearer operator-token")
	extResp := httptest.NewRecorder()
	handler.ServeHTTP(extResp, extReq)
	if extResp.Code != http.StatusOK || !bytes.Contains(extResp.Body.Bytes(), []byte("siderolabs/btrfs")) {
		t.Fatalf("expected 200 with siderolabs/btrfs, got %d: %s", extResp.Code, extResp.Body.String())
	}
}

type fakeVerifier struct {
	tokens map[string]auth.Claims
}

func (f fakeVerifier) Verify(_ context.Context, token string) (auth.Claims, error) {
	claims, ok := f.tokens[token]
	if !ok {
		return auth.Claims{}, errUnauthorized
	}
	return claims, nil
}
