package siteagent

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/opencenter/openCenter-sprout/internal/app/controlplane"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/modules/artifacts"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/outbox"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
	dhcpprovider "github.com/opencenter/openCenter-sprout/internal/providers/dhcp"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	providerhealth "github.com/opencenter/openCenter-sprout/internal/providers/health"
	hwtestprovider "github.com/opencenter/openCenter-sprout/internal/providers/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/providers/reservation"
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
		HWTest:      hwtestprovider.NewBuiltin(stubTaskRunner{outputs: defaultHardwareInventoryOutputs()}),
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
	events, err := svc.ListWorkflowEvents(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, run.ID)
	if err != nil {
		t.Fatalf("list workflow events: %v", err)
	}
	if len(events) == 0 || events[len(events)-1].Status != workflow.StatusSucceeded {
		t.Fatalf("expected commissioning workflow succeeded, got %#v", events)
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
	if _, err := svc.CreateNetwork(ctx, controlplane.Actor{Subject: "operator-1", Role: auth.RoleOperator}, controlplane.CreateNetworkInput{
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
	if err := repo.UpdateMachine(ctx, host); err != nil {
		t.Fatalf("update machine interfaces: %v", err)
	}

	if err := svc.Subscribe(bus); err != nil {
		t.Fatalf("subscribe control plane: %v", err)
	}
	registry := reservation.NewRegistry()
	dhcp := dhcpprovider.NewBuiltin("eth0", ":67", registry)
	dns := dnsprovider.NewBuiltin(":53", registry)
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
		DHCP:        dhcp,
		DNS:         dns,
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
	if lease, ok := dhcp.Lease(siteRecord.ID, host.ID); !ok || lease.Address == "" {
		t.Fatalf("expected DHCP lease to exist, got %#v %v", lease, ok)
	}
	if record, ok := dns.LookupName("provisioning.sprout.local", host.Hostname); !ok || record.Address == "" {
		t.Fatalf("expected DNS record to exist, got %#v %v", record, ok)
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

func TestReleaseAssignmentRemovesBuiltinDHCPAndDNSReservations(t *testing.T) {
	registry := reservation.NewRegistry()
	dhcp := dhcpprovider.NewBuiltin("eth0", ":67", registry)
	dns := dnsprovider.NewBuiltin(":53", registry)
	if err := dhcp.EnsureLease(context.Background(), dhcpprovider.Lease{
		SiteID:     "site-1",
		MachineID:  "machine-1",
		NetworkID:  "network-1",
		Hostname:   "node-01",
		IPAddress:  "192.0.2.10",
		MACAddress: "52:54:00:12:34:56",
	}); err != nil {
		t.Fatalf("seed dhcp lease: %v", err)
	}
	if err := dns.EnsureRecord(context.Background(), dnsprovider.Record{
		SiteID:    "site-1",
		MachineID: "machine-1",
		Zone:      "provisioning.sprout.local",
		Hostname:  "node-01",
		Address:   "192.0.2.10",
	}); err != nil {
		t.Fatalf("seed dns record: %v", err)
	}

	bus := &recordingBus{}
	agent := New(AgentConfig{
		AgentID:   "agent-1",
		AgentName: "agent-a",
		SiteID:    "site-1",
		SiteSlug:  "lab-a",
	}, bus, Handlers{
		DHCP: dhcp,
		DNS:  dns,
	})

	if err := agent.handleAssignment(context.Background(), messaging.Assignment{
		WorkflowID: "workflow-1",
		MachineID:  "machine-1",
		SiteID:     "site-1",
		Type:       workflow.TypeRelease,
		Machine: machine.Machine{
			ID:       "machine-1",
			SiteID:   "site-1",
			Hostname: "node-01",
		},
		Provisioning: &messaging.ProvisioningContext{
			ProvisioningDomain: "provisioning.sprout.local",
		},
	}); err != nil {
		t.Fatalf("handle release assignment: %v", err)
	}
	if _, ok := dhcp.Lease("site-1", "machine-1"); ok {
		t.Fatalf("expected DHCP lease to be released")
	}
	if _, ok := dns.LookupName("provisioning.sprout.local", "node-01"); ok {
		t.Fatalf("expected DNS record to be removed")
	}
}

func TestHealthHandlerReportsProviderReadiness(t *testing.T) {
	agent := New(AgentConfig{AgentID: "agent-1", SiteID: "site-1", SiteSlug: "lab-a"}, &recordingBus{}, Handlers{
		ProviderHealth: []providerhealth.Report{
			{Name: "dhcp", Mode: "builtin", Status: providerhealth.StatusNotConfigured},
			{Name: "dns", Mode: "builtin", Status: providerhealth.StatusHealthy},
		},
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	resp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.Code)
	}
	var payload struct {
		Status    string                  `json:"status"`
		Providers []providerhealth.Report `json:"providers"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		t.Fatalf("decode health payload: %v", err)
	}
	if payload.Status != "ok" || len(payload.Providers) != 2 {
		t.Fatalf("unexpected health payload %#v", payload)
	}
}

type stubTaskRunner struct {
	outputs map[string]string
}

func (s stubTaskRunner) Run(_ context.Context, command string) (string, error) {
	if output, ok := s.outputs[command]; ok {
		return output, nil
	}
	return "", nil
}

func defaultHardwareInventoryOutputs() map[string]string {
	return map[string]string{
		"uname -m":            "x86_64\n",
		"free -m":             "Mem:           32000\n",
		"lsblk -J -b":         `{"blockdevices":[{"name":"nvme0n1","size":"512110190592","model":"Generic NVMe","serial":"disk-serial-1","type":"disk"}]}`,
		"ip -j link":          `[{"ifname":"lo","address":"00:00:00:00:00:00","operstate":"UNKNOWN"},{"ifname":"eth0","address":"52:54:00:12:34:56","operstate":"UP"}]`,
		"stress-ng --version": "stress-ng 0.17.0\n",
		"smartctl --version":  "smartctl 7.4\n",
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

func TestBootHandlersSupportMACLookupAndArtifacts(t *testing.T) {
	dir := t.TempDir()
	kernelPath := filepath.Join(dir, "ubuntu", "vmlinuz")
	if err := os.MkdirAll(filepath.Dir(kernelPath), 0o755); err != nil {
		t.Fatalf("mkdir artifact dir: %v", err)
	}
	if err := os.WriteFile(kernelPath, []byte("kernel-bytes"), 0o644); err != nil {
		t.Fatalf("write artifact: %v", err)
	}

	agent := New(AgentConfig{
		AgentID:     "agent-1",
		SiteID:      "site-1",
		SiteSlug:    "lab-a",
		ArtifactDir: dir,
	}, &recordingBus{}, Handlers{
		DHCP:        dhcpprovider.NewBuiltin("br0.200", "10.16.20.10:67", nil),
		DNS:         dnsprovider.NewBuiltin("10.16.20.10:53", nil),
		TaskRunner:  stubTaskRunner{},
		NetbootURL:  "http://10.16.20.10:8081",
		MetadataURL: "http://10.16.20.10:8081",
	})
	agent.cache["machine-uuid-1"] = messaging.Assignment{
		WorkflowID: "wf-1",
		MachineID:  "machine-uuid-1",
		SiteID:     "site-1",
		Type:       workflow.TypeProvision,
		Machine: machine.Machine{
			ID:       "machine-uuid-1",
			Hostname: "node-01",
			Interfaces: []machine.Interface{
				{Name: "eth0", MACAddress: "52:54:00:12:34:56", PXEEnabled: true},
			},
		},
		Input: map[string]string{"imageRef": "ubuntu-24.04"},
	}

	req := httptest.NewRequest(http.MethodGet, "/machines/52-54-00-12-34-56/ipxe", nil)
	resp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200 for MAC ipxe lookup, got %d (%s)", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), "http://10.16.20.10:8081/machines/machine-uuid-1/autoinstall/") {
		t.Fatalf("expected autoinstall metadata URL in response, got %s", resp.Body.String())
	}

	artReq := httptest.NewRequest(http.MethodGet, "/artifacts/ubuntu/vmlinuz", nil)
	artResp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(artResp, artReq)
	if artResp.Code != http.StatusOK || artResp.Body.String() != "kernel-bytes" {
		t.Fatalf("expected 200 kernel-bytes, got %d %q", artResp.Code, artResp.Body.String())
	}
}

func TestHandleArtifactSyncDownloadsArtifactsAndPopulatesNixOSBootCmdline(t *testing.T) {
	kernel := []byte("nixos-bzimage-bytes")
	initrd := []byte("nixos-initrd-bytes")
	ipxe := []byte("#!ipxe\nkernel bzImage init=/nix/store/xyz987-nixos-system/init initrd=initrd loglevel=4\ninitrd initrd\nboot\n")

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/nixos-unstable/bzImage-x86_64-linux":
			_, _ = w.Write(kernel)
		case "/nixos-unstable/initrd-x86_64-linux":
			_, _ = w.Write(initrd)
		case "/nixos-unstable/netboot-x86_64-linux.ipxe":
			_, _ = w.Write(ipxe)
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	dir := t.TempDir()
	bus := &recordingBus{}
	agent := New(AgentConfig{
		AgentID:     "agent-1",
		SiteID:      "site-1",
		SiteSlug:    "lab-a",
		ArtifactDir: dir,
	}, bus, Handlers{
		DHCP:        dhcpprovider.NewBuiltin("br0.200", "10.16.20.10:67", nil),
		DNS:         dnsprovider.NewBuiltin("10.16.20.10:53", nil),
		TaskRunner:  stubTaskRunner{},
		NetbootURL:  "http://10.16.20.10:8081",
		MetadataURL: "http://10.16.20.10:8081",
		SyncerConfig: &artifacts.SyncerConfig{
			NixOSReleasesBaseURL: upstream.URL,
		},
	})

	artifact := provisioning.Artifact{
		ID:      "art-1",
		Ref:     "nixos-cache",
		Name:    "NixOS Cache",
		Backend: provisioning.ArtifactBackendFilesystem,
		BaseURL: "http://10.16.20.10:8081/artifacts",
		Prefix:  "nixos/nixos-unstable/x86_64",
		Upstream: &provisioning.UpstreamSpec{
			OSFamily:     provisioning.OSFamilyNixOS,
			Version:      "nixos-unstable",
			Architecture: "x86_64",
		},
	}

	if err := agent.handleArtifactSync(context.Background(), messaging.ArtifactSyncRequest{
		JobID:       "job-1",
		SiteID:      "site-1",
		AgentID:     "agent-1",
		ArtifactRef: artifact.Ref,
		Mode:        syncjob.ModePreseed,
		Artifact:    &artifact,
	}); err != nil {
		t.Fatalf("handle artifact sync: %v", err)
	}

	lastMsg := bus.messages[len(bus.messages)-1]
	env, err := messaging.DecodeEnvelope[messaging.ArtifactSyncStatus](lastMsg.payload)
	if err != nil {
		t.Fatalf("decode sync status: %v", err)
	}
	if env.Payload.Status != syncjob.StatusSucceeded {
		t.Fatalf("expected succeeded status, got %+v", env.Payload)
	}

	// Verify file server serves synced kernel.
	artReq := httptest.NewRequest(http.MethodGet, "/artifacts/nixos/nixos-unstable/x86_64/bzImage", nil)
	artResp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(artResp, artReq)
	if artResp.Code != http.StatusOK || artResp.Body.String() != string(kernel) {
		t.Fatalf("expected synced bzImage served over HTTP, got %d %q", artResp.Code, artResp.Body.String())
	}

	// Verify iPXE rendering pulls init=/nix/store/.../init from manifest.json.
	agent.cache["machine-nix"] = messaging.Assignment{
		MachineID: "machine-nix",
		Machine:   machine.Machine{ID: "machine-nix", Hostname: "nix-01"},
		Artifact:  &artifact,
		Image: &provisioning.Image{
			Ref:        "nixos-unstable",
			OSFamily:   provisioning.OSFamilyNixOS,
			KernelPath: "bzImage",
			InitrdPath: "initrd",
		},
	}
	ipxeReq := httptest.NewRequest(http.MethodGet, "/machines/machine-nix/ipxe", nil)
	ipxeResp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(ipxeResp, ipxeReq)
	if ipxeResp.Code != http.StatusOK || !strings.Contains(ipxeResp.Body.String(), "init=/nix/store/xyz987-nixos-system/init") {
		t.Fatalf("expected nixos init arg from manifest in ipxe response, got %d %s", ipxeResp.Code, ipxeResp.Body.String())
	}

	// Verify failure status is emitted when upstream fails.
	badArtifact := artifact
	badArtifact.Prefix = "talos/missing"
	badArtifact.Upstream = &provisioning.UpstreamSpec{
		OSFamily: provisioning.OSFamilyTalos,
		Version:  "v0.0.0",
		BaseURL:  upstream.URL,
	}
	if err := agent.handleArtifactSync(context.Background(), messaging.ArtifactSyncRequest{
		JobID:       "job-2",
		SiteID:      "site-1",
		AgentID:     "agent-1",
		ArtifactRef: badArtifact.Ref,
		Mode:        syncjob.ModePreseed,
		Artifact:    &badArtifact,
	}); err != nil {
		t.Fatalf("handle failed artifact sync: %v", err)
	}
	failMsg := bus.messages[len(bus.messages)-1]
	failEnv, err := messaging.DecodeEnvelope[messaging.ArtifactSyncStatus](failMsg.payload)
	if err != nil {
		t.Fatalf("decode failed sync status: %v", err)
	}
	if failEnv.Payload.Status != syncjob.StatusFailed {
		t.Fatalf("expected failed status, got %+v", failEnv.Payload)
	}
}

func TestNoCloudAndOSBootMetadataRoutes(t *testing.T) {
	agent := New(AgentConfig{
		AgentID:  "agent-1",
		SiteID:   "site-1",
		SiteSlug: "lab-a",
	}, &recordingBus{}, Handlers{
		DHCP:        dhcpprovider.NewBuiltin("br0.200", "10.16.20.10:67", nil),
		DNS:         dnsprovider.NewBuiltin("10.16.20.10:53", nil),
		TaskRunner:  stubTaskRunner{},
		NetbootURL:  "http://10.16.20.10:8081",
		MetadataURL: "http://10.16.20.10:8081",
	})
	agent.cache["m-ub"] = messaging.Assignment{
		MachineID: "m-ub",
		Machine: machine.Machine{
			ID:       "m-ub",
			Hostname: "ub-01",
			Interfaces: []machine.Interface{
				{Name: "eth0", MACAddress: "52:54:00:aa:bb:cc", PXEEnabled: true},
			},
		},
		Image: &provisioning.Image{Ref: "ubuntu-24.04", OSFamily: provisioning.OSFamilyUbuntu},
	}

	userReq := httptest.NewRequest(http.MethodGet, "/machines/52-54-00-aa-bb-cc/autoinstall/user-data", nil)
	userResp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(userResp, userReq)
	if userResp.Code != http.StatusOK || !strings.Contains(userResp.Body.String(), "hostname: ub-01") {
		t.Fatalf("expected 200 user-data, got %d %s", userResp.Code, userResp.Body.String())
	}

	metaReq := httptest.NewRequest(http.MethodGet, "/machines/m-ub/autoinstall/meta-data", nil)
	metaResp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(metaResp, metaReq)
	if metaResp.Code != http.StatusOK || !strings.Contains(metaResp.Body.String(), "instance-id: m-ub") {
		t.Fatalf("expected 200 meta-data, got %d %s", metaResp.Code, metaResp.Body.String())
	}

	vendorReq := httptest.NewRequest(http.MethodGet, "/machines/m-ub/autoinstall/vendor-data", nil)
	vendorResp := httptest.NewRecorder()
	agent.Handler().ServeHTTP(vendorResp, vendorReq)
	if vendorResp.Code != http.StatusOK || !strings.Contains(vendorResp.Body.String(), "#cloud-config") {
		t.Fatalf("expected 200 vendor-data, got %d %s", vendorResp.Code, vendorResp.Body.String())
	}
}
