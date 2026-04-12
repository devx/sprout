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
