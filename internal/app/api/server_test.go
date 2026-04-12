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
		_, _ = w.Write([]byte(`{"items":[{"hostname":"imported-01","serialNumber":"serial-imported","architecture":"x86_64","assetTag":"asset-1"}]}`))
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
