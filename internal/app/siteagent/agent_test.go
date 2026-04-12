package siteagent

import (
	"context"
	"net/http"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/outbox"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

func TestCommissionAssignmentUpdatesWorkflowAndMachineFacts(t *testing.T) {
	ctx := context.Background()
	repo := store.NewMemory()
	bus := messaging.NewInMemoryBus()
	svc := controlplane.NewService(repo, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, controlplane.Actor{Subject: "admin-1", Role: auth.RoleAdmin}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	agentRecord, err := svc.RegisterAgent(ctx, "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission", "provision", "power-cycle"},
	}, "sprout-registration-token")
	if err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateDiscovered,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	if err := svc.Subscribe(bus); err != nil {
		t.Fatalf("subscribe control plane: %v", err)
	}
	agent := New(AgentConfig{
		AgentID:      agentRecord.ID,
		AgentName:    agentRecord.AgentName,
		SiteID:       agentRecord.SiteID,
		SiteSlug:     siteRecord.Slug,
		Subject:      agentRecord.Subject,
		HTTPAddr:     ":0",
		Registration: "sprout-registration-token",
	}, bus, Handlers{
		PowerCycler: stubPowerCycler{},
		BMCExecutor: stubBMCExecutor{},
		NetbootURL:  "http://boot.site.example.com",
		MetadataURL: "http://metadata.site.example.com",
		HTTPClient:  http.DefaultClient,
	})
	if err := agent.Start(ctx); err != nil {
		t.Fatalf("start agent: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.TypeCommission,
		Reason:    "commission",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	dispatcher := outbox.NewDispatcher(repo, bus)
	if err := dispatcher.FlushOnce(ctx); err != nil {
		t.Fatalf("flush outbox: %v", err)
	}

	updatedWorkflow, err := svc.GetWorkflow(ctx, run.ID)
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if updatedWorkflow.Status != workflow.StatusSucceeded {
		t.Fatalf("expected workflow succeeded, got %q", updatedWorkflow.Status)
	}

	updatedMachine, err := repo.GetMachine(ctx, host.ID)
	if err != nil {
		t.Fatalf("get machine: %v", err)
	}
	if updatedMachine.LifecycleState != machine.StateReady {
		t.Fatalf("expected machine ready, got %q", updatedMachine.LifecycleState)
	}
	if len(updatedMachine.Interfaces) == 0 || len(updatedMachine.Disks) == 0 {
		t.Fatalf("expected machine facts to be populated")
	}
}

func TestProvisionAssignmentPublishesProgressEventsAndSucceeds(t *testing.T) {
	ctx := context.Background()
	repo := store.NewMemory()
	bus := messaging.NewInMemoryBus()
	svc := controlplane.NewService(repo, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, controlplane.Actor{Subject: "admin-1", Role: auth.RoleAdmin}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	agentRecord, err := svc.RegisterAgent(ctx, "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token")
	if err != nil {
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
	host, err := svc.CreateMachine(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	if err := svc.Subscribe(bus); err != nil {
		t.Fatalf("subscribe control plane: %v", err)
	}
	agent := New(AgentConfig{
		AgentID:      agentRecord.ID,
		AgentName:    agentRecord.AgentName,
		SiteID:       agentRecord.SiteID,
		SiteSlug:     siteRecord.Slug,
		Subject:      agentRecord.Subject,
		HTTPAddr:     ":0",
		Registration: "sprout-registration-token",
	}, bus, Handlers{
		PowerCycler: stubPowerCycler{},
		BMCExecutor: stubBMCExecutor{},
		NetbootURL:  "http://boot.site.example.com",
		MetadataURL: "http://metadata.site.example.com",
		HTTPClient:  http.DefaultClient,
	})
	if err := agent.Start(ctx); err != nil {
		t.Fatalf("start agent: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	dispatcher := outbox.NewDispatcher(repo, bus)
	if err := dispatcher.FlushOnce(ctx); err != nil {
		t.Fatalf("flush outbox: %v", err)
	}

	events, err := svc.ListWorkflowEvents(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, run.ID)
	if err != nil {
		t.Fatalf("list workflow events: %v", err)
	}
	if len(events) < 4 {
		t.Fatalf("expected provisioning progress events, got %d", len(events))
	}
	if events[len(events)-1].Status != workflow.StatusSucceeded {
		t.Fatalf("expected final event succeeded, got %q", events[len(events)-1].Status)
	}
}

func TestImageAssignmentSucceedsViaBMCActions(t *testing.T) {
	ctx := context.Background()
	repo := store.NewMemory()
	bus := messaging.NewInMemoryBus()
	svc := controlplane.NewService(repo, controlplane.Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, controlplane.Actor{Subject: "admin-1", Role: auth.RoleAdmin}, controlplane.CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	agentRecord, err := svc.RegisterAgent(ctx, "sprout-registration-token", controlplane.RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"image"},
	}, "sprout-registration-token")
	if err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateMachineInput{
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

	if err := svc.Subscribe(bus); err != nil {
		t.Fatalf("subscribe control plane: %v", err)
	}
	agent := New(AgentConfig{
		AgentID:      agentRecord.ID,
		AgentName:    agentRecord.AgentName,
		SiteID:       agentRecord.SiteID,
		SiteSlug:     siteRecord.Slug,
		Subject:      agentRecord.Subject,
		HTTPAddr:     ":0",
		Registration: "sprout-registration-token",
	}, bus, Handlers{
		PowerCycler: stubPowerCycler{},
		BMCExecutor: stubBMCExecutor{},
		NetbootURL:  "http://boot.site.example.com",
		MetadataURL: "http://metadata.site.example.com",
		HTTPClient:  http.DefaultClient,
	})
	if err := agent.Start(ctx); err != nil {
		t.Fatalf("start agent: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.Type("image"),
		Reason:     "mount installer media",
		BootSource: machine.BootSourceVirtualMedia,
		MediaURL:   "https://cache.example.com/ubuntu.iso",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	dispatcher := outbox.NewDispatcher(repo, bus)
	if err := dispatcher.FlushOnce(ctx); err != nil {
		t.Fatalf("flush outbox: %v", err)
	}

	updatedWorkflow, err := svc.GetWorkflow(ctx, run.ID)
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if updatedWorkflow.Status != workflow.StatusSucceeded {
		t.Fatalf("expected workflow succeeded, got %q", updatedWorkflow.Status)
	}
}

func TestDay2MaintenanceEnterAssignmentPublishesSucceededStatus(t *testing.T) {
	bus := &recordingBus{}
	agent := New(AgentConfig{
		AgentID:   "agent-1",
		AgentName: "agent-a",
		SiteID:    "site-1",
		SiteSlug:  "lab-a",
	}, bus, Handlers{
		PowerCycler: stubPowerCycler{},
		BMCExecutor: stubBMCExecutor{},
		HTTPClient:  http.DefaultClient,
	})

	err := agent.handleAssignment(context.Background(), messaging.Assignment{
		WorkflowID: "workflow-1",
		MachineID:  "machine-1",
		SiteID:     "site-1",
		Type:       workflow.TypeDay2,
		Machine: machine.Machine{
			ID:             "machine-1",
			SiteID:         "site-1",
			LifecycleState: machine.StateReady,
		},
		Input: map[string]string{
			"action": "maintenance-enter",
		},
	})
	if err != nil {
		t.Fatalf("handle assignment: %v", err)
	}
	if len(bus.messages) == 0 {
		t.Fatalf("expected published status messages")
	}

	envelope, err := messaging.DecodeEnvelope[messaging.WorkflowStatus](bus.messages[len(bus.messages)-1].payload)
	if err != nil {
		t.Fatalf("decode workflow status: %v", err)
	}
	if envelope.Payload.Status != workflow.StatusSucceeded {
		t.Fatalf("expected succeeded status, got %q", envelope.Payload.Status)
	}
	if envelope.Payload.LifecycleState != machine.StateMaintenance {
		t.Fatalf("expected lifecycle state maintenance, got %q", envelope.Payload.LifecycleState)
	}
}

type stubPowerCycler struct{}

func (stubPowerCycler) PowerCycle(context.Context, machine.BMC) error {
	return nil
}

type stubBMCExecutor struct{}

func (stubBMCExecutor) PowerOn(context.Context, machine.BMC) error {
	return nil
}

func (stubBMCExecutor) PowerOff(context.Context, machine.BMC) error {
	return nil
}

func (stubBMCExecutor) PowerCycle(context.Context, machine.BMC) error {
	return nil
}

func (stubBMCExecutor) SetBootSource(context.Context, machine.BMC, machine.BootSource) error {
	return nil
}

func (stubBMCExecutor) AttachVirtualMedia(context.Context, machine.BMC, string) error {
	return nil
}

type recordingBus struct {
	messages []recordedMessage
}

type recordedMessage struct {
	subject string
	payload []byte
}

func (b *recordingBus) Publish(_ context.Context, subject string, payload []byte) error {
	b.messages = append(b.messages, recordedMessage{
		subject: subject,
		payload: append([]byte(nil), payload...),
	})
	return nil
}

func (b *recordingBus) Subscribe(string, messaging.Handler) error {
	return nil
}
