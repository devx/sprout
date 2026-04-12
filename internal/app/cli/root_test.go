package cli

import (
	"bytes"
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
