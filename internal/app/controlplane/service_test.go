package controlplane

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	ipamprovider "github.com/opencenter/openCenter-sprout/internal/providers/ipam"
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

	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       site.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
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
	expectedSubject := messaging.SiteAgentAssignmentSubject("lab-a", run.AssignedAgentID)
	if messages[0].Subject != expectedSubject {
		t.Fatalf("expected subject %q, got %q", expectedSubject, messages[0].Subject)
	}

	envelope, err := messaging.DecodeEnvelope[messaging.Assignment](messages[0].Payload)
	if err != nil {
		t.Fatalf("decode assignment envelope: %v", err)
	}
	if envelope.Metadata.SchemaVersion != messaging.CurrentSchemaVersion {
		t.Fatalf("expected schema version %q, got %q", messaging.CurrentSchemaVersion, envelope.Metadata.SchemaVersion)
	}
	if envelope.Metadata.CorrelationID != run.ID {
		t.Fatalf("expected correlation id %q, got %q", run.ID, envelope.Metadata.CorrelationID)
	}
	if envelope.Metadata.IdempotencyKey != messages[0].ID {
		t.Fatalf("expected idempotency key %q, got %q", messages[0].ID, envelope.Metadata.IdempotencyKey)
	}
	if envelope.Metadata.SiteID != site.ID {
		t.Fatalf("expected site id %q, got %q", site.ID, envelope.Metadata.SiteID)
	}
	if envelope.Payload.WorkflowID != run.ID {
		t.Fatalf("expected workflow id %q, got %q", run.ID, envelope.Payload.WorkflowID)
	}
}

func TestListWorkflowEventsReturnsAcceptedAndStatusEvents(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	site, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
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

	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       site.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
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

	err = svc.HandleWorkflowStatus(ctx, messaging.WorkflowStatus{
		WorkflowID:    run.ID,
		MachineID:     host.ID,
		SiteID:        site.ID,
		AgentID:       "agent-1",
		Type:          workflow.TypeCommission,
		Status:        workflow.StatusSucceeded,
		ResultSummary: "commissioned",
	})
	if err != nil {
		t.Fatalf("handle workflow status: %v", err)
	}

	events, err := svc.ListWorkflowEvents(ctx, Actor{
		Subject: "user-1",
		Role:    auth.RoleOperator,
	}, run.ID)
	if err != nil {
		t.Fatalf("list workflow events: %v", err)
	}

	if len(events) != 2 {
		t.Fatalf("expected 2 workflow events, got %d", len(events))
	}
	if events[0].Status != workflow.StatusPending {
		t.Fatalf("expected first event pending, got %q", events[0].Status)
	}
	if events[1].Status != workflow.StatusSucceeded {
		t.Fatalf("expected second event succeeded, got %q", events[1].Status)
	}
}

func TestStartWorkflowRejectsWhenNoAgentSupportsWorkflowType(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	_, err = svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
	})
	if err == nil {
		t.Fatalf("expected workflow to be rejected when no agent supports provision")
	}
	if !strings.Contains(err.Error(), "no capable agent") {
		t.Fatalf("expected no capable agent error, got %v", err)
	}
}

func TestStartProvisionWorkflowRejectsMachineWithoutPXEInterface(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if _, err := svc.CreateImage(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateImageInput{
		Ref:          "ubuntu-24.04",
		Name:         "Ubuntu 24.04",
		Architecture: "x86_64",
		ArtifactRef:  "ubuntu-cache",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initrd",
	}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	if _, err := svc.CreateProfile(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateProfileInput{
		Ref:                 "default",
		Name:                "Default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\n",
	}); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	if _, err := svc.CreateNetwork(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateNetworkInput{
		SiteID:     siteRecord.ID,
		Name:       "provisioning",
		CIDR:       "192.0.2.0/24",
		Gateway:    "192.0.2.1",
		DNS:        []string{"1.1.1.1"},
		RangeStart: "192.0.2.10",
		RangeEnd:   "192.0.2.50",
	}); err != nil {
		t.Fatalf("create network: %v", err)
	}

	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	_, err = svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
	})
	if err == nil || !strings.Contains(err.Error(), "pxe-enabled interface") {
		t.Fatalf("expected PXE interface validation error, got %v", err)
	}
}

func TestStartProvisionWorkflowAllocatesProvisioningContext(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if _, err := svc.CreateImage(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateImageInput{
		Ref:          "ubuntu-24.04",
		Name:         "Ubuntu 24.04",
		Architecture: "x86_64",
		ArtifactRef:  "ubuntu-cache",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initrd",
	}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	if _, err := svc.CreateProfile(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateProfileInput{
		Ref:                 "default",
		Name:                "Default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\n",
	}); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	createdNetwork, err := svc.CreateNetwork(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateNetworkInput{
		SiteID:     siteRecord.ID,
		Name:       "provisioning",
		CIDR:       "192.0.2.0/24",
		Gateway:    "192.0.2.1",
		DNS:        []string{"1.1.1.1", "8.8.8.8"},
		RangeStart: "192.0.2.10",
		RangeEnd:   "192.0.2.50",
		Purpose:    corenetwork.PurposeProvisioning,
	})
	if err != nil {
		t.Fatalf("create network: %v", err)
	}

	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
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
		t.Fatalf("update machine with interfaces: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	if run.Input["networkId"] != createdNetwork.ID {
		t.Fatalf("expected workflow input network id %q, got %q", createdNetwork.ID, run.Input["networkId"])
	}
	if run.Input["ipAddress"] == "" || run.Input["macAddress"] != "52:54:00:12:34:56" {
		t.Fatalf("expected allocated network input, got %#v", run.Input)
	}

	messages, err := memStore.PendingOutbox(ctx)
	if err != nil {
		t.Fatalf("pending outbox: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("expected 1 pending outbox message, got %d", len(messages))
	}
	envelope, err := messaging.DecodeEnvelope[messaging.Assignment](messages[0].Payload)
	if err != nil {
		t.Fatalf("decode assignment: %v", err)
	}
	if envelope.Payload.Provisioning == nil {
		t.Fatalf("expected provisioning context on assignment")
	}
	if envelope.Payload.Provisioning.NetworkID != createdNetwork.ID || envelope.Payload.Provisioning.Gateway != "192.0.2.1" {
		t.Fatalf("unexpected provisioning context %#v", envelope.Payload.Provisioning)
	}
	if envelope.Payload.Provisioning.IPAddress != run.Input["ipAddress"] {
		t.Fatalf("expected assignment IP %q, got %q", run.Input["ipAddress"], envelope.Payload.Provisioning.IPAddress)
	}
	if len(envelope.Payload.Provisioning.DNS) != 2 {
		t.Fatalf("expected DNS resolvers in provisioning context, got %#v", envelope.Payload.Provisioning.DNS)
	}
}

func TestReleaseWorkflowReleasesActiveIPAllocation(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision", "release"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if _, err := svc.CreateImage(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateImageInput{
		Ref:          "ubuntu-24.04",
		Name:         "Ubuntu 24.04",
		Architecture: "x86_64",
		ArtifactRef:  "ubuntu-cache",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initrd",
	}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	if _, err := svc.CreateProfile(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateProfileInput{
		Ref:                 "default",
		Name:                "Default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\n",
	}); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	networkRecord, err := svc.CreateNetwork(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateNetworkInput{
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
	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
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
		t.Fatalf("update machine with interfaces: %v", err)
	}

	_, err = svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
		NetworkID:  networkRecord.ID,
	})
	if err != nil {
		t.Fatalf("start provision workflow: %v", err)
	}
	allocation, err := memStore.FindActiveIPAllocation(ctx, networkRecord.ID, host.ID)
	if err != nil {
		t.Fatalf("find active allocation: %v", err)
	}
	host.LifecycleState = machine.StateProvisioned
	if err := memStore.UpdateMachine(ctx, host); err != nil {
		t.Fatalf("update machine to provisioned: %v", err)
	}

	releaseRun, err := svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.TypeRelease,
		Reason:    "release",
	})
	if err != nil {
		t.Fatalf("start release workflow: %v", err)
	}
	if err := svc.HandleWorkflowStatus(ctx, messaging.WorkflowStatus{
		WorkflowID:     releaseRun.ID,
		MachineID:      host.ID,
		SiteID:         siteRecord.ID,
		AgentID:        "agent-a",
		Type:           workflow.TypeRelease,
		Status:         workflow.StatusSucceeded,
		ResultSummary:  "released",
		LifecycleState: machine.StateReady,
	}); err != nil {
		t.Fatalf("handle release workflow status: %v", err)
	}

	allocations, err := memStore.ListIPAllocations(ctx, networkRecord.ID, host.ID)
	if err != nil {
		t.Fatalf("list allocations: %v", err)
	}
	if len(allocations) != 1 || allocations[0].IPAddress != allocation.IPAddress || allocations[0].ReleasedAt == nil {
		t.Fatalf("expected released allocation, got %#v", allocations)
	}
}

func TestDiscoveryReportCreatesPendingDiscoveryAndAcceptCreatesMachine(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}

	agentRecord, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission", "provision"},
	}, "sprout-registration-token")
	if err != nil {
		t.Fatalf("register agent: %v", err)
	}

	if err := svc.HandleDiscoveryReport(ctx, messaging.DiscoveryReport{
		SiteID:       siteRecord.ID,
		AgentID:      agentRecord.ID,
		Source:       "redfish",
		Hostname:     "node-01",
		SerialNumber: "serial-1",
		Architecture: "x86_64",
		Interfaces: []machine.Interface{{
			ID:         "iface-1",
			Name:       "eth0",
			MACAddress: "52:54:00:12:34:56",
			PXEEnabled: true,
		}},
		Disks: []machine.Disk{{
			ID:            "disk-1",
			Name:          "nvme0n1",
			SizeBytes:     1024,
			BootCandidate: true,
		}},
	}); err != nil {
		t.Fatalf("handle discovery report: %v", err)
	}

	discoveries, err := svc.ListDiscoveries(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, siteRecord.ID)
	if err != nil {
		t.Fatalf("list discoveries: %v", err)
	}
	if len(discoveries) != 1 {
		t.Fatalf("expected 1 discovery, got %d", len(discoveries))
	}
	if discoveries[0].Status != discovery.StatusPending {
		t.Fatalf("expected pending discovery, got %q", discoveries[0].Status)
	}

	acceptedMachine, err := svc.AcceptDiscovery(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, discoveries[0].ID)
	if err != nil {
		t.Fatalf("accept discovery: %v", err)
	}
	if acceptedMachine.LifecycleState != machine.StateEnlisted {
		t.Fatalf("expected enlisted machine, got %q", acceptedMachine.LifecycleState)
	}
	if len(acceptedMachine.Interfaces) != 1 || len(acceptedMachine.Disks) != 1 {
		t.Fatalf("expected accepted machine facts to be copied")
	}

	updatedDiscovery, err := svc.GetDiscovery(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, discoveries[0].ID)
	if err != nil {
		t.Fatalf("get discovery: %v", err)
	}
	if updatedDiscovery.Status != discovery.StatusAccepted {
		t.Fatalf("expected accepted discovery, got %q", updatedDiscovery.Status)
	}
	if updatedDiscovery.AcceptedMachineID != acceptedMachine.ID {
		t.Fatalf("expected accepted machine id %q, got %q", acceptedMachine.ID, updatedDiscovery.AcceptedMachineID)
	}
}

func TestGetSiteHealthReportsDegradedWhenHeartbeatMissing(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}

	health, err := svc.GetSiteHealth(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, siteRecord.ID)
	if err != nil {
		t.Fatalf("get site health: %v", err)
	}
	if health.Status != site.StatusDegraded {
		t.Fatalf("expected degraded site status, got %q", health.Status)
	}
	if health.RegisteredAgents != 1 {
		t.Fatalf("expected 1 registered agent, got %d", health.RegisteredAgents)
	}
	if health.ActiveAgents != 0 {
		t.Fatalf("expected 0 active agents, got %d", health.ActiveAgents)
	}
}

func TestProvisionWorkflowRequiresKnownImageAndProfileAndPublishesResolvedResources(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.site.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if _, err := svc.CreateImage(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateImageInput{
		Ref:          "ubuntu-24.04",
		Name:         "Ubuntu 24.04",
		Architecture: "x86_64",
		ArtifactRef:  "ubuntu-cache",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initrd",
	}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	if _, err := svc.CreateProfile(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateProfileInput{
		Ref:                 "default",
		Name:                "Default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\nwrite_files:\n  - path: /etc/sprout-image\n    content: {{ imageRef }}\n",
	}); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	if _, err := svc.CreateNetwork(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateNetworkInput{
		SiteID:     siteRecord.ID,
		Name:       "provisioning",
		CIDR:       "192.0.2.0/24",
		Gateway:    "192.0.2.1",
		DNS:        []string{"1.1.1.1"},
		RangeStart: "192.0.2.10",
		RangeEnd:   "192.0.2.50",
	}); err != nil {
		t.Fatalf("create network: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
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
		t.Fatalf("update machine with interfaces: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	messages, err := memStore.PendingOutbox(ctx)
	if err != nil {
		t.Fatalf("pending outbox: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("expected 1 outbox message, got %d", len(messages))
	}

	envelope, err := messaging.DecodeEnvelope[messaging.Assignment](messages[0].Payload)
	if err != nil {
		t.Fatalf("decode assignment envelope: %v", err)
	}
	if envelope.Payload.Image == nil || envelope.Payload.Image.Ref != "ubuntu-24.04" {
		t.Fatalf("expected resolved image on assignment")
	}
	if envelope.Payload.Profile == nil || envelope.Payload.Profile.Ref != "default" {
		t.Fatalf("expected resolved profile on assignment")
	}
	if envelope.Payload.Artifact == nil || envelope.Payload.Artifact.Ref != "ubuntu-cache" {
		t.Fatalf("expected resolved artifact on assignment")
	}
	if run.Type != workflow.TypeProvision {
		t.Fatalf("expected provision workflow, got %q", run.Type)
	}
}

func TestProvisionWorkflowRejectsUnknownImageOrProfile(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	_, err = svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "missing-image",
		ProfileRef: "missing-profile",
	})
	if err == nil {
		t.Fatalf("expected provision workflow to reject missing image/profile")
	}
	if !strings.Contains(err.Error(), "unknown image") {
		t.Fatalf("expected unknown image error, got %v", err)
	}
}

func TestPowerOnWorkflowQueuesBMCAssignment(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"power-on"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
		BMC: &machine.BMC{
			Address:      "https://bmc.lab-a.example.com",
			Protocol:     "redfish",
			SystemID:     "system-1",
			Capabilities: []string{"power-control"},
		},
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.Type("power-on"),
		Reason:    "power on for maintenance",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}

	messages, err := memStore.PendingOutbox(ctx)
	if err != nil {
		t.Fatalf("pending outbox: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("expected 1 pending outbox message, got %d", len(messages))
	}

	envelope, err := messaging.DecodeEnvelope[messaging.Assignment](messages[0].Payload)
	if err != nil {
		t.Fatalf("decode assignment envelope: %v", err)
	}
	if envelope.Payload.WorkflowID != run.ID {
		t.Fatalf("expected workflow id %q, got %q", run.ID, envelope.Payload.WorkflowID)
	}
	if envelope.Payload.Type != workflow.Type("power-on") {
		t.Fatalf("expected assignment type power-on, got %q", envelope.Payload.Type)
	}
}

func TestImageWorkflowRejectsMachineWithoutVirtualMediaCapability(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"image"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
		BMC: &machine.BMC{
			Address:      "https://bmc.lab-a.example.com",
			Protocol:     "redfish",
			SystemID:     "system-1",
			Capabilities: []string{"boot-source"},
		},
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	_, err = svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.Type("image"),
		Reason:    "attach installer media",
	})
	if err == nil {
		t.Fatalf("expected image workflow to be rejected")
	}
	if !strings.Contains(err.Error(), "virtual-media") {
		t.Fatalf("expected virtual-media validation error, got %v", err)
	}
}

func TestWorkflowAssignmentTargetsMostRecentCapableAgent(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{
		Subject: "admin-1",
		Role:    auth.RoleAdmin,
	}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	olderAgent, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-old",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token")
	if err != nil {
		t.Fatalf("register older agent: %v", err)
	}
	newerAgent, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-new",
		Version:      "0.1.0",
		Capabilities: []string{"commission"},
	}, "sprout-registration-token")
	if err != nil {
		t.Fatalf("register newer agent: %v", err)
	}
	olderAgent.LastHeartbeatAt = time.Now().UTC().Add(-2 * time.Minute)
	olderAgent.UpdatedAt = olderAgent.LastHeartbeatAt
	if err := memStore.UpdateAgent(ctx, olderAgent); err != nil {
		t.Fatalf("update older agent: %v", err)
	}
	newerAgent.LastHeartbeatAt = time.Now().UTC()
	newerAgent.UpdatedAt = newerAgent.LastHeartbeatAt
	if err := memStore.UpdateAgent(ctx, newerAgent); err != nil {
		t.Fatalf("update newer agent: %v", err)
	}

	host, err := svc.CreateMachine(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateDiscovered,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{
		Subject: "operator-1",
		Role:    auth.RoleOperator,
	}, StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.TypeCommission,
		Reason:    "commission",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	if run.AssignedAgentID != newerAgent.ID {
		t.Fatalf("expected workflow assigned to %s, got %s", newerAgent.ID, run.AssignedAgentID)
	}

	messages, err := memStore.PendingOutbox(ctx)
	if err != nil {
		t.Fatalf("pending outbox: %v", err)
	}
	if len(messages) != 1 {
		t.Fatalf("expected 1 pending outbox message, got %d", len(messages))
	}
	if !strings.Contains(messages[0].Subject, newerAgent.ID) {
		t.Fatalf("expected targeted assignment subject to include agent id %s, got %s", newerAgent.ID, messages[0].Subject)
	}

	envelope, err := messaging.DecodeEnvelope[messaging.Assignment](messages[0].Payload)
	if err != nil {
		t.Fatalf("decode assignment envelope: %v", err)
	}
	if envelope.Metadata.AgentID != newerAgent.ID {
		t.Fatalf("expected envelope agent id %s, got %s", newerAgent.ID, envelope.Metadata.AgentID)
	}
}

func TestStartProvisionWorkflowCreatesExternalDNSRecordAndPersistsProvisioningDomain(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	dns := &recordingDNSProvider{}
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
		DNS:                dns,
		ProvisioningDomain: "provisioning.sprout.local",
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{Subject: "admin-1", Role: auth.RoleAdmin}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"provision"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateArtifact(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateArtifactInput{
		Ref:     "ubuntu-cache",
		Name:    "Ubuntu Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://cache.example.com/artifacts",
		Prefix:  "ubuntu/24.04",
	}); err != nil {
		t.Fatalf("create artifact: %v", err)
	}
	if _, err := svc.CreateImage(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateImageInput{
		Ref:          "ubuntu-24.04",
		Name:         "Ubuntu 24.04",
		Architecture: "x86_64",
		ArtifactRef:  "ubuntu-cache",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initrd",
	}); err != nil {
		t.Fatalf("create image: %v", err)
	}
	if _, err := svc.CreateProfile(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateProfileInput{
		Ref:                 "default",
		Name:                "Default",
		CloudConfigTemplate: "#cloud-config\nhostname: {{ hostname }}\n",
	}); err != nil {
		t.Fatalf("create profile: %v", err)
	}
	if _, err := svc.CreateNetwork(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateNetworkInput{
		SiteID:     siteRecord.ID,
		Name:       "provisioning",
		CIDR:       "192.0.2.0/24",
		Gateway:    "192.0.2.1",
		DNS:        []string{"1.1.1.1"},
		RangeStart: "192.0.2.10",
		RangeEnd:   "192.0.2.50",
	}); err != nil {
		t.Fatalf("create network: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateReady,
		Interfaces: []machine.Interface{{
			ID:         "iface-1",
			Name:       "eth0",
			MACAddress: "52:54:00:12:34:56",
			PXEEnabled: true,
		}},
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, StartWorkflowInput{
		MachineID:  host.ID,
		Type:       workflow.TypeProvision,
		Reason:     "provision",
		ImageRef:   "ubuntu-24.04",
		ProfileRef: "default",
	})
	if err != nil {
		t.Fatalf("start workflow: %v", err)
	}
	if len(dns.ensureCalls) != 1 {
		t.Fatalf("expected DNS record to be ensured, got %#v", dns.ensureCalls)
	}
	if dns.ensureCalls[0].Zone != "provisioning.sprout.local" || dns.ensureCalls[0].Hostname != "node-01" {
		t.Fatalf("unexpected DNS record %#v", dns.ensureCalls[0])
	}
	stored, err := memStore.GetWorkflow(ctx, run.ID)
	if err != nil {
		t.Fatalf("get workflow: %v", err)
	}
	if stored.Input["provisioningDomain"] != "provisioning.sprout.local" {
		t.Fatalf("expected provisioning domain persisted, got %#v", stored.Input)
	}
}

func TestReleaseWorkflowSuccessRemovesExternalDNSAndIPAllocation(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	dns := &recordingDNSProvider{}
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
		DNS:                dns,
		ProvisioningDomain: "provisioning.sprout.local",
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{Subject: "admin-1", Role: auth.RoleAdmin}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"release"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}
	if _, err := svc.CreateNetwork(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateNetworkInput{
		SiteID:     siteRecord.ID,
		Name:       "provisioning",
		CIDR:       "192.0.2.0/24",
		Gateway:    "192.0.2.1",
		DNS:        []string{"1.1.1.1"},
		RangeStart: "192.0.2.10",
		RangeEnd:   "192.0.2.50",
	}); err != nil {
		t.Fatalf("create network: %v", err)
	}
	host, err := svc.CreateMachine(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateMachineInput{
		SiteID:       siteRecord.ID,
		Architecture: "x86_64",
		Hostname:     "node-01",
		Lifecycle:    machine.StateProvisioned,
	})
	if err != nil {
		t.Fatalf("create machine: %v", err)
	}
	networkItems, err := svc.network.ListNetworks(ctx, siteRecord.ID)
	if err != nil {
		t.Fatalf("list networks: %v", err)
	}
	allocation, err := svc.ipam.Allocate(ctx, ipamRequest(networkItems[0].ID, host.ID))
	if err != nil {
		t.Fatalf("allocate IP: %v", err)
	}
	if err := dns.EnsureRecord(ctx, dnsprovider.Record{
		SiteID:    siteRecord.ID,
		MachineID: host.ID,
		Zone:      "provisioning.sprout.local",
		Hostname:  host.Hostname,
		Address:   allocation.IPAddress,
	}); err != nil {
		t.Fatalf("ensure dns record: %v", err)
	}

	run, err := svc.StartWorkflow(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, StartWorkflowInput{
		MachineID: host.ID,
		Type:      workflow.TypeRelease,
		Reason:    "release",
	})
	if err != nil {
		t.Fatalf("start release workflow: %v", err)
	}
	if err := svc.HandleWorkflowStatus(ctx, messaging.WorkflowStatus{
		WorkflowID:     run.ID,
		MachineID:      host.ID,
		SiteID:         siteRecord.ID,
		AgentID:        "agent-a",
		Type:           workflow.TypeRelease,
		Status:         workflow.StatusSucceeded,
		ResultSummary:  "released",
		LifecycleState: machine.StateReady,
	}); err != nil {
		t.Fatalf("handle workflow status: %v", err)
	}
	if len(dns.deleteCalls) == 0 || dns.deleteCalls[len(dns.deleteCalls)-1] != "provisioning.sprout.local/node-01" {
		t.Fatalf("expected DNS delete, got %#v", dns.deleteCalls)
	}
	items, err := svc.ipam.List(ctx, "", host.ID)
	if err != nil {
		t.Fatalf("list allocations: %v", err)
	}
	if len(items) != 1 || items[0].ReleasedAt == nil {
		t.Fatalf("expected released allocation, got %#v", items)
	}
}

func ipamRequest(networkID, machineID string) ipamprovider.AllocationRequest {
	return ipamprovider.AllocationRequest{
		NetworkID:  networkID,
		MachineID:  machineID,
		MACAddress: "52:54:00:12:34:56",
		Hostname:   "node-01",
	}
}

type recordingDNSProvider struct {
	ensureCalls []dnsprovider.Record
	deleteCalls []string
}

func (r *recordingDNSProvider) EnsureRecord(_ context.Context, record dnsprovider.Record) error {
	r.ensureCalls = append(r.ensureCalls, record)
	return nil
}

func (r *recordingDNSProvider) DeleteRecord(_ context.Context, zone, hostname string) error {
	r.deleteCalls = append(r.deleteCalls, zone+"/"+hostname)
	return nil
}

func TestCreateSyncJobEmbedsUpstreamArtifactSpec(t *testing.T) {
	ctx := context.Background()
	memStore := store.NewMemory()
	svc := NewService(memStore, Config{
		RoleMappings: map[string]auth.Role{
			"sprout-admins":    auth.RoleAdmin,
			"sprout-operators": auth.RoleOperator,
		},
	})

	siteRecord, err := svc.CreateSite(ctx, Actor{Subject: "admin-1", Role: auth.RoleAdmin}, CreateSiteInput{
		Name: "Lab A",
		Slug: "lab-a",
	})
	if err != nil {
		t.Fatalf("create site: %v", err)
	}
	if _, err := svc.RegisterAgent(ctx, "sprout-registration-token", RegisterAgentInput{
		SiteID:       siteRecord.ID,
		AgentName:    "agent-a",
		Version:      "0.1.0",
		Capabilities: []string{"artifact-sync"},
	}, "sprout-registration-token"); err != nil {
		t.Fatalf("register agent: %v", err)
	}

	if _, err := svc.CreateArtifact(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateArtifactInput{
		Ref:     "talos-1.9.5",
		Name:    "Talos 1.9.5",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://localhost:8081/artifacts",
		Prefix:  "talos/v1.9.5/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:     provisioning.OSFamilyTalos,
			Version:      "v1.9.5",
			Architecture: "amd64",
		},
	}); err != nil {
		t.Fatalf("create upstream artifact: %v", err)
	}

	if _, err := svc.CreateImage(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateImageInput{
		Ref:          "talos-v1.9.5-x86_64",
		Name:         "Talos v1.9.5",
		Architecture: "x86_64",
		OSFamily:     provisioning.OSFamilyTalos,
		ArtifactRef:  "talos-1.9.5",
		KernelPath:   "vmlinuz",
		InitrdPath:   "initramfs.xz",
	}); err != nil {
		t.Fatalf("create talos image: %v", err)
	}

	job, err := svc.CreateSyncJob(ctx, Actor{Subject: "operator-1", Role: auth.RoleOperator}, CreateSyncJobInput{
		SiteID:      siteRecord.ID,
		ArtifactRef: "talos-1.9.5",
		Mode:        syncjob.ModePreseed,
	})
	if err != nil {
		t.Fatalf("create sync job: %v", err)
	}
	if job.ArtifactRef != "talos-1.9.5" {
		t.Fatalf("unexpected sync job: %+v", job)
	}

	outboxItems, err := memStore.PendingOutbox(ctx)
	if err != nil || len(outboxItems) != 1 {
		t.Fatalf("expected 1 outbox item, got %d err=%v", len(outboxItems), err)
	}
	env, err := messaging.DecodeEnvelope[messaging.ArtifactSyncRequest](outboxItems[0].Payload)
	if err != nil {
		t.Fatalf("decode sync request: %v", err)
	}
	if env.Payload.Artifact == nil || env.Payload.Artifact.Upstream == nil {
		t.Fatalf("expected embedded upstream artifact in sync request, got %+v", env.Payload)
	}
	if env.Payload.Artifact.Upstream.Architecture != "x86_64" {
		t.Fatalf("expected normalized architecture x86_64, got %q", env.Payload.Artifact.Upstream.Architecture)
	}
}
