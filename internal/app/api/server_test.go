package api

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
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
