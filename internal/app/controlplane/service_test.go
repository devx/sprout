package controlplane

import (
	"context"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

func TestCommissionRequestCreatesPendingWorkflowAuditAndOutbox(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	site, err := svc.CreateSite(ctx, Actor{
		Subject: "user-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "user-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       site.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateDiscovered,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{
		Subject: "user-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.TypeCommission,
		Reason:    "commission for adoption",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	if run.Status != workflow.StatusPending {
		t.Fatalf("expected pending workflow, got %q", run.Status)
	}

	updated, err := memStore.GetMachine(ctx, host.ID)
	if err != nil {
		t.Fatalf("get machine: %v", err)
	}
	if updated.LifecycleState != machine.StateCommissioning {
		t.Fatalf("expected machine lifecycle commissioning, got %q", updated.LifecycleState)
	}

	events, err := memStore.ListAuditEvents(ctx)
	if err != nil {
		t.Fatalf("list audit events: %v", err)
	}
	if len(events) == 0 {
		t.Fatalf("expected audit events to be written")
	}

	messages, err := memStore.PendingOutbox(ctx)
	if err != nil {
		t.Fatalf("pending outbox: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("expected 1 pending outbox message, got %d", len(messages))
	}
	expectedSubject := messaging.SiteAssignmentSubject("lab-a")
	if messages[0].Subject != expectedSubject {
		t.Fatalf("expected subject %q, got %q", expectedSubject, messages[0].Subject)
	}
}
