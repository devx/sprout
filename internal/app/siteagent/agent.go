package siteagent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	corehwtest "github.com/opencenter/openCenter-sprout/internal/core/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/modules/artifacts"
	"github.com/opencenter/openCenter-sprout/internal/modules/netboot"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	dhcpprovider "github.com/opencenter/openCenter-sprout/internal/providers/dhcp"
	dnsprovider "github.com/opencenter/openCenter-sprout/internal/providers/dns"
	providerhealth "github.com/opencenter/openCenter-sprout/internal/providers/health"
	hwtestprovider "github.com/opencenter/openCenter-sprout/internal/providers/hwtest"
)

type bus interface {
	Publish(ctx context.Context, subject string, payload []byte) error
	Subscribe(subject string, handler messaging.Handler) error
}

type PowerCycler interface {
	PowerCycle(ctx context.Context, endpoint machine.BMC) error
}

type BMCExecutor interface {
	PowerOn(ctx context.Context, endpoint machine.BMC) error
	PowerOff(ctx context.Context, endpoint machine.BMC) error
	PowerCycle(ctx context.Context, endpoint machine.BMC) error
	SetBootSource(ctx context.Context, endpoint machine.BMC, source machine.BootSource) error
	AttachVirtualMedia(ctx context.Context, endpoint machine.BMC, mediaURL string) error
}

type TaskRunner interface {
	Run(ctx context.Context, command string) (string, error)
}

type AgentConfig struct {
	AgentID      string
	AgentName    string
	SiteID       string
	SiteSlug     string
	Subject      string
	HTTPAddr     string
	ArtifactDir  string
	Registration string
}

type Handlers struct {
	PowerCycler    PowerCycler
	BMCExecutor    BMCExecutor
	TaskRunner     TaskRunner
	DHCP           dhcpprovider.Provider
	DNS            dnsprovider.Provider
	HWTest         hwtestprovider.Provider
	ProviderHealth []providerhealth.Report
	NetbootURL     string
	MetadataURL    string
	HTTPClient     *http.Client
	SyncerConfig   *artifacts.SyncerConfig
}

type Agent struct {
	cfg            AgentConfig
	bus            bus
	netboot        netboot.Service
	syncer         *artifacts.Syncer
	handlers       Handlers
	providerHealth []providerhealth.Report
	mu             sync.RWMutex
	cache          map[string]messaging.Assignment
}

func New(cfg AgentConfig, bus bus, handlers Handlers) *Agent {
	reports := handlers.ProviderHealth
	if len(reports) == 0 {
		reports = collectProviderHealth(handlers)
	}
	syncerCfg := artifacts.SyncerConfig{
		ArtifactDir: cfg.ArtifactDir,
		HTTPClient:  handlers.HTTPClient,
	}
	if handlers.SyncerConfig != nil {
		syncerCfg = *handlers.SyncerConfig
		if syncerCfg.ArtifactDir == "" {
			syncerCfg.ArtifactDir = cfg.ArtifactDir
		}
		if syncerCfg.HTTPClient == nil {
			syncerCfg.HTTPClient = handlers.HTTPClient
		}
	}
	return &Agent{
		cfg: cfg,
		bus: bus,
		netboot: netboot.NewService(netboot.Config{
			BootBaseURL:     handlers.NetbootURL,
			MetadataBaseURL: handlers.MetadataURL,
		}),
		syncer:         artifacts.NewSyncer(syncerCfg),
		handlers:       handlers,
		providerHealth: reports,
		cache:          map[string]messaging.Assignment{},
	}
}

func (a *Agent) Start(ctx context.Context) error {
	if err := a.bus.Subscribe(a.cfg.Subject, func(ctx context.Context, payload []byte) error {
		assignment, err := decodeAssignment(payload)
		if err != nil {
			return err
		}
		return a.handleAssignment(ctx, assignment)
	}); err != nil {
		return err
	}
	return a.bus.Subscribe(messaging.SiteArtifactSyncSubject(a.cfg.SiteSlug, a.cfg.AgentID), func(ctx context.Context, payload []byte) error {
		request, err := decodeArtifactSyncRequest(payload)
		if err != nil {
			return err
		}
		return a.handleArtifactSync(ctx, request)
	})
}

func (a *Agent) handleAssignment(ctx context.Context, assignment messaging.Assignment) error {
	a.mu.Lock()
	a.cache[assignment.MachineID] = assignment
	a.mu.Unlock()

	if err := a.publishStatus(ctx, messaging.WorkflowStatus{
		WorkflowID: assignment.WorkflowID,
		MachineID:  assignment.MachineID,
		SiteID:     assignment.SiteID,
		AgentID:    a.cfg.AgentID,
		Type:       assignment.Type,
		Status:     workflow.StatusRunning,
	}); err != nil {
		return err
	}

	switch assignment.Type {
	case workflow.TypeCommission:
		if a.handlers.HWTest == nil {
			return a.fail(ctx, assignment, fmt.Errorf("agent has no hardware test provider"))
		}
		results, err := a.handlers.HWTest.RunSuite(ctx, hwtestprovider.Request{Machine: assignment.Machine})
		if err != nil {
			return a.fail(ctx, assignment, err)
		}
		status := workflow.StatusSucceeded
		lifecycle := machine.StateReady
		if results.Status == corehwtest.StatusFailed {
			status = workflow.StatusFailed
			lifecycle = machine.StateFailed
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         status,
			ResultSummary:  results.Summary,
			LifecycleState: lifecycle,
			Interfaces:     append([]machine.Interface(nil), results.Interfaces...),
			Disks:          append([]machine.Disk(nil), results.Disks...),
			HardwareTests:  &results,
		})
	case workflow.TypeProvision:
		if assignment.Provisioning == nil {
			return a.fail(ctx, assignment, fmt.Errorf("assignment has no provisioning context"))
		}
		lease := dhcpprovider.Lease{
			SiteID:     assignment.SiteID,
			MachineID:  assignment.MachineID,
			NetworkID:  assignment.Provisioning.NetworkID,
			Hostname:   provisioningHostname(assignment.Machine),
			IPAddress:  assignment.Provisioning.IPAddress,
			MACAddress: assignment.Provisioning.MACAddress,
		}
		if a.handlers.DHCP == nil {
			return a.fail(ctx, assignment, fmt.Errorf("agent has no dhcp provider"))
		}
		if err := a.handlers.DHCP.EnsureLease(ctx, lease); err != nil {
			return a.fail(ctx, assignment, err)
		}
		dnsManaged := false
		if a.handlers.DNS != nil {
			zone := assignment.Provisioning.ProvisioningDomain
			if zone == "" {
				zone = "provisioning.sprout.local"
			}
			if err := a.handlers.DNS.EnsureRecord(ctx, dnsprovider.Record{
				SiteID:    assignment.SiteID,
				MachineID: assignment.MachineID,
				Zone:      zone,
				Hostname:  provisioningHostname(assignment.Machine),
				Address:   assignment.Provisioning.IPAddress,
			}); err != nil {
				_ = a.handlers.DHCP.ReleaseLease(ctx, assignment.SiteID, assignment.MachineID)
				return a.fail(ctx, assignment, err)
			}
			dnsManaged = true
		}
		cleanupProvisioning := func() {
			_ = a.handlers.DHCP.ReleaseLease(ctx, assignment.SiteID, assignment.MachineID)
			if dnsManaged && a.handlers.DNS != nil {
				zone := assignment.Provisioning.ProvisioningDomain
				if zone == "" {
					zone = "provisioning.sprout.local"
				}
				_ = a.handlers.DNS.DeleteRecord(ctx, zone, provisioningHostname(assignment.Machine))
			}
		}
		if err := a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusRunning,
			ResultSummary: "resolving provisioning artifacts",
		}); err != nil {
			return err
		}
		if _, err := a.renderIPXE(assignment); err != nil {
			cleanupProvisioning()
			return a.fail(ctx, assignment, err)
		}
		if err := a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusRunning,
			ResultSummary: "rendering autoinstall profile",
		}); err != nil {
			return err
		}
		if _, err := a.renderAutoinstall(assignment); err != nil {
			cleanupProvisioning()
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         workflow.StatusSucceeded,
			ResultSummary:  "provisioning completed",
			LifecycleState: machine.StateProvisioned,
			PowerState:     machine.PowerStateOn,
		})
	case workflow.TypeImage:
		if assignment.Machine.BMC == nil {
			return a.fail(ctx, assignment, fmt.Errorf("machine has no bmc endpoint"))
		}
		if a.handlers.BMCExecutor == nil {
			return a.fail(ctx, assignment, fmt.Errorf("agent has no bmc executor"))
		}
		if err := a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusRunning,
			ResultSummary: "attaching virtual media",
		}); err != nil {
			return err
		}
		if err := a.handlers.BMCExecutor.AttachVirtualMedia(ctx, *assignment.Machine.BMC, assignment.Input["mediaUrl"]); err != nil {
			return a.fail(ctx, assignment, err)
		}
		bootSource := bootSourceFromInput(assignment.Input["bootSource"])
		if err := a.handlers.BMCExecutor.SetBootSource(ctx, *assignment.Machine.BMC, bootSource); err != nil {
			return a.fail(ctx, assignment, err)
		}
		if err := a.handlers.BMCExecutor.PowerCycle(ctx, *assignment.Machine.BMC); err != nil {
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         workflow.StatusSucceeded,
			ResultSummary:  "imaging boot media attached",
			LifecycleState: machine.StateProvisioning,
			PowerState:     machine.PowerStateOn,
		})
	case workflow.TypePowerOn:
		if assignment.Machine.BMC == nil {
			return a.fail(ctx, assignment, fmt.Errorf("machine has no bmc endpoint"))
		}
		if a.handlers.BMCExecutor == nil {
			return a.fail(ctx, assignment, fmt.Errorf("agent has no bmc executor"))
		}
		if err := a.handlers.BMCExecutor.PowerOn(ctx, *assignment.Machine.BMC); err != nil {
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusSucceeded,
			ResultSummary: "power on completed",
			PowerState:    machine.PowerStateOn,
		})
	case workflow.TypePowerOff:
		if assignment.Machine.BMC == nil {
			return a.fail(ctx, assignment, fmt.Errorf("machine has no bmc endpoint"))
		}
		if a.handlers.BMCExecutor == nil {
			return a.fail(ctx, assignment, fmt.Errorf("agent has no bmc executor"))
		}
		if err := a.handlers.BMCExecutor.PowerOff(ctx, *assignment.Machine.BMC); err != nil {
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusSucceeded,
			ResultSummary: "power off completed",
			PowerState:    machine.PowerStateOff,
		})
	case workflow.TypePowerCycle:
		if assignment.Machine.BMC == nil {
			return a.fail(ctx, assignment, fmt.Errorf("machine has no bmc endpoint"))
		}
		if err := a.powerCycle(ctx, *assignment.Machine.BMC); err != nil {
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusSucceeded,
			ResultSummary: "power cycle completed",
			PowerState:    machine.PowerStateOn,
		})
	case workflow.TypeDay2:
		return a.handleDay2Assignment(ctx, assignment)
	case workflow.TypeRelease:
		if a.handlers.DNS != nil {
			zone := "provisioning.sprout.local"
			if assignment.Provisioning != nil && assignment.Provisioning.ProvisioningDomain != "" {
				zone = assignment.Provisioning.ProvisioningDomain
			}
			if err := a.handlers.DNS.DeleteRecord(ctx, zone, provisioningHostname(assignment.Machine)); err != nil {
				return a.fail(ctx, assignment, err)
			}
		}
		if a.handlers.DHCP != nil {
			if err := a.handlers.DHCP.ReleaseLease(ctx, assignment.SiteID, assignment.MachineID); err != nil {
				return a.fail(ctx, assignment, err)
			}
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         workflow.StatusSucceeded,
			ResultSummary:  "release completed",
			LifecycleState: machine.StateReady,
		})
	default:
		return a.fail(ctx, assignment, fmt.Errorf("unsupported assignment type %s", assignment.Type))
	}
}

func (a *Agent) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		status := "ok"
		code := http.StatusOK
		if providerhealth.AnyUnhealthy(a.providerHealth) {
			status = "degraded"
			code = http.StatusServiceUnavailable
		}
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"status":    status,
			"providers": a.providerHealth,
		})
	})
	mux.HandleFunc("GET /machines/{machineID}/ipxe", func(w http.ResponseWriter, r *http.Request) {
		assignment, ok := a.assignment(r.PathValue("machineID"))
		if !ok {
			http.Error(w, "machine not cached", http.StatusNotFound)
			return
		}
		script, err := a.renderIPXE(assignment)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = w.Write([]byte(script))
	})
	serveBootDoc := func(w http.ResponseWriter, r *http.Request) {
		assignment, ok := a.assignment(r.PathValue("machineID"))
		if !ok {
			http.Error(w, "machine not cached", http.StatusNotFound)
			return
		}
		document, err := a.renderAutoinstall(assignment)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if assignment.Image != nil && assignment.Image.OSFamily == "fedora" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		} else {
			w.Header().Set("Content-Type", "text/yaml")
		}
		_, _ = w.Write([]byte(document))
	}
	mux.HandleFunc("GET /machines/{machineID}/autoinstall", serveBootDoc)
	mux.HandleFunc("GET /machines/{machineID}/autoinstall/user-data", serveBootDoc)
	mux.HandleFunc("GET /machines/{machineID}/autoinstall/meta-data", func(w http.ResponseWriter, r *http.Request) {
		assignment, ok := a.assignment(r.PathValue("machineID"))
		if !ok {
			http.Error(w, "machine not cached", http.StatusNotFound)
			return
		}
		doc, err := a.netboot.RenderMetaData(assignment.Machine)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/yaml")
		_, _ = w.Write([]byte(doc))
	})
	mux.HandleFunc("GET /machines/{machineID}/autoinstall/vendor-data", func(w http.ResponseWriter, r *http.Request) {
		if _, ok := a.assignment(r.PathValue("machineID")); !ok {
			http.Error(w, "machine not cached", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/yaml")
		_, _ = w.Write([]byte("#cloud-config\n{}\n"))
	})
	if dir := strings.TrimSpace(a.cfg.ArtifactDir); dir != "" {
		mux.Handle("GET /artifacts/", http.StripPrefix("/artifacts/", http.FileServer(http.Dir(dir))))
	}
	return mux
}

func (a *Agent) PublishHeartbeat(ctx context.Context) error {
	payload, err := messaging.EncodeEnvelope(messaging.NewEnvelope("site.heartbeat", messaging.EnvelopeMetadata{
		CorrelationID:  a.cfg.AgentID,
		IdempotencyKey: fmt.Sprintf("%s-%d", a.cfg.AgentID, time.Now().UTC().UnixNano()),
		SiteID:         a.cfg.SiteID,
		AgentID:        a.cfg.AgentID,
	}, messaging.Heartbeat{
		AgentID:   a.cfg.AgentID,
		SiteID:    a.cfg.SiteID,
		SiteSlug:  a.cfg.SiteSlug,
		AgentName: a.cfg.AgentName,
		Timestamp: time.Now().UTC(),
	}))
	if err != nil {
		return err
	}
	return a.bus.Publish(ctx, messaging.SiteHeartbeatSubject(a.cfg.SiteSlug), payload)
}

func (a *Agent) publishStatus(ctx context.Context, status messaging.WorkflowStatus) error {
	payload, err := messaging.EncodeEnvelope(messaging.NewEnvelope("workflow.status", messaging.EnvelopeMetadata{
		CorrelationID:  status.WorkflowID,
		IdempotencyKey: fmt.Sprintf("%s-%s-%s", status.WorkflowID, status.AgentID, status.Status),
		SiteID:         status.SiteID,
		AgentID:        status.AgentID,
	}, status))
	if err != nil {
		return err
	}
	return a.bus.Publish(ctx, messaging.WorkflowStatusSubject(), payload)
}

func (a *Agent) fail(ctx context.Context, assignment messaging.Assignment, err error) error {
	return a.publishStatus(ctx, messaging.WorkflowStatus{
		WorkflowID:    assignment.WorkflowID,
		MachineID:     assignment.MachineID,
		SiteID:        assignment.SiteID,
		AgentID:       a.cfg.AgentID,
		Type:          assignment.Type,
		Status:        workflow.StatusFailed,
		ResultSummary: err.Error(),
		Error:         err.Error(),
	})
}

func normalizeMAC(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func (a *Agent) assignment(machineID string) (messaging.Assignment, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if item, ok := a.cache[machineID]; ok {
		return item, true
	}
	targetMAC := normalizeMAC(machineID)
	if len(targetMAC) != 12 {
		return messaging.Assignment{}, false
	}
	for _, item := range a.cache {
		if item.Provisioning != nil && normalizeMAC(item.Provisioning.MACAddress) == targetMAC {
			return item, true
		}
		for _, iface := range item.Machine.Interfaces {
			if normalizeMAC(iface.MACAddress) == targetMAC {
				return item, true
			}
		}
	}
	return messaging.Assignment{}, false
}

func decodeAssignment(payload []byte) (messaging.Assignment, error) {
	envelope, err := messaging.DecodeEnvelope[messaging.Assignment](payload)
	if err == nil && envelope.Metadata.SchemaVersion != "" {
		return envelope.Payload, nil
	}
	var assignment messaging.Assignment
	if err := json.Unmarshal(payload, &assignment); err != nil {
		return messaging.Assignment{}, err
	}
	return assignment, nil
}

func decodeArtifactSyncRequest(payload []byte) (messaging.ArtifactSyncRequest, error) {
	envelope, err := messaging.DecodeEnvelope[messaging.ArtifactSyncRequest](payload)
	if err == nil && envelope.Metadata.SchemaVersion != "" {
		return envelope.Payload, nil
	}
	var request messaging.ArtifactSyncRequest
	if err := json.Unmarshal(payload, &request); err != nil {
		return messaging.ArtifactSyncRequest{}, err
	}
	return request, nil
}

func (a *Agent) renderIPXE(assignment messaging.Assignment) (string, error) {
	if assignment.Image != nil && assignment.Artifact != nil {
		img := *assignment.Image
		if a.syncer != nil && strings.TrimSpace(a.cfg.ArtifactDir) != "" {
			if manifest, err := a.syncer.ReadManifest(*assignment.Artifact); err == nil {
				if img.OSFamily == "" {
					img.OSFamily = manifest.OSFamily
				}
				if img.KernelArgs == "" {
					img.KernelArgs = manifest.RecommendedCmdline
				}
				if img.Stage2Path == "" {
					img.Stage2Path = manifest.Stage2Path
				}
			}
		}
		return a.netboot.RenderIPXEForProvisioning(assignment.Machine, img, *assignment.Artifact)
	}
	return a.netboot.RenderIPXE(assignment.Machine, assignment.Input["imageRef"])
}

func (a *Agent) renderAutoinstall(assignment messaging.Assignment) (string, error) {
	if assignment.Image != nil && assignment.Profile != nil {
		return a.netboot.RenderAutoinstallForProvisioning(assignment.Machine, *assignment.Image, *assignment.Profile)
	}
	return a.netboot.RenderAutoinstall(assignment.Machine, assignment.Input["imageRef"])
}

func (a *Agent) powerCycle(ctx context.Context, endpoint machine.BMC) error {
	if a.handlers.BMCExecutor != nil {
		return a.handlers.BMCExecutor.PowerCycle(ctx, endpoint)
	}
	if a.handlers.PowerCycler != nil {
		return a.handlers.PowerCycler.PowerCycle(ctx, endpoint)
	}
	return fmt.Errorf("agent has no power cycle handler")
}

func bootSourceFromInput(value string) machine.BootSource {
	switch machine.BootSource(value) {
	case machine.BootSourceDisk, machine.BootSourcePXE, machine.BootSourceVirtualMedia:
		return machine.BootSource(value)
	default:
		return machine.BootSourceVirtualMedia
	}
}

type providerHealthReporter interface {
	Health() providerhealth.Report
}

func collectProviderHealth(handlers Handlers) []providerhealth.Report {
	reports := make([]providerhealth.Report, 0, 3)
	if reporter, ok := handlers.DHCP.(providerHealthReporter); ok {
		reports = append(reports, reporter.Health())
	}
	if reporter, ok := handlers.DNS.(providerHealthReporter); ok {
		reports = append(reports, reporter.Health())
	}
	if reporter, ok := handlers.HWTest.(providerHealthReporter); ok {
		reports = append(reports, reporter.Health())
	}
	return reports
}

func provisioningHostname(host machine.Machine) string {
	if strings.TrimSpace(host.Hostname) != "" {
		return host.Hostname
	}
	return host.ID
}

func (a *Agent) handleArtifactSync(ctx context.Context, request messaging.ArtifactSyncRequest) error {
	if err := a.publishArtifactSyncStatus(ctx, messaging.ArtifactSyncStatus{
		JobID:         request.JobID,
		SiteID:        request.SiteID,
		AgentID:       a.cfg.AgentID,
		Status:        syncjob.StatusRunning,
		ResultSummary: "sync in progress",
	}); err != nil {
		return err
	}

	if request.Artifact == nil || request.Artifact.Upstream == nil {
		return a.publishArtifactSyncStatus(ctx, messaging.ArtifactSyncStatus{
			JobID:         request.JobID,
			SiteID:        request.SiteID,
			AgentID:       a.cfg.AgentID,
			Status:        syncjob.StatusSucceeded,
			ResultSummary: "artifact sync completed",
		})
	}

	manifest, err := a.syncer.Sync(ctx, *request.Artifact, request.Mode, func(summary string) {
		_ = a.publishArtifactSyncStatus(ctx, messaging.ArtifactSyncStatus{
			JobID:         request.JobID,
			SiteID:        request.SiteID,
			AgentID:       a.cfg.AgentID,
			Status:        syncjob.StatusRunning,
			ResultSummary: summary,
		})
	})
	if err != nil {
		return a.publishArtifactSyncStatus(ctx, messaging.ArtifactSyncStatus{
			JobID:         request.JobID,
			SiteID:        request.SiteID,
			AgentID:       a.cfg.AgentID,
			Status:        syncjob.StatusFailed,
			ResultSummary: err.Error(),
		})
	}

	summary := fmt.Sprintf("synced %s %s (%s): %s, %s", manifest.OSFamily, manifest.Version, manifest.Architecture, manifest.KernelPath, manifest.InitrdPath)
	if manifest.Stage2Path != "" {
		summary += ", " + manifest.Stage2Path
	}
	return a.publishArtifactSyncStatus(ctx, messaging.ArtifactSyncStatus{
		JobID:         request.JobID,
		SiteID:        request.SiteID,
		AgentID:       a.cfg.AgentID,
		Status:        syncjob.StatusSucceeded,
		ResultSummary: summary,
	})
}

func (a *Agent) publishArtifactSyncStatus(ctx context.Context, status messaging.ArtifactSyncStatus) error {
	payload, err := messaging.EncodeEnvelope(messaging.NewEnvelope("artifact.sync.status", messaging.EnvelopeMetadata{
		CorrelationID:  status.JobID,
		IdempotencyKey: fmt.Sprintf("%s-%s-%s", status.JobID, status.AgentID, status.Status),
		SiteID:         status.SiteID,
		AgentID:        status.AgentID,
	}, status))
	if err != nil {
		return err
	}
	return a.bus.Publish(ctx, messaging.ArtifactSyncStatusSubject(), payload)
}

func (a *Agent) handleDay2Assignment(ctx context.Context, assignment messaging.Assignment) error {
	action := assignment.Input["action"]
	switch action {
	case "reboot":
		if assignment.Machine.BMC == nil {
			return a.fail(ctx, assignment, fmt.Errorf("machine has no bmc endpoint"))
		}
		if err := a.powerCycle(ctx, *assignment.Machine.BMC); err != nil {
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusSucceeded,
			ResultSummary: "reboot completed",
			PowerState:    machine.PowerStateOn,
			EvidenceRefs:  []string{"bmc://power-cycle"},
		})
	case "maintenance-enter":
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         workflow.StatusSucceeded,
			ResultSummary:  "machine entered maintenance mode",
			LifecycleState: machine.StateMaintenance,
			EvidenceRefs:   []string{"state://maintenance"},
		})
	case "maintenance-exit":
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         workflow.StatusSucceeded,
			ResultSummary:  "machine exited maintenance mode",
			LifecycleState: machine.StateReady,
			EvidenceRefs:   []string{"state://ready"},
		})
	case "remote-task":
		if a.handlers.TaskRunner == nil {
			return a.fail(ctx, assignment, fmt.Errorf("agent has no task runner"))
		}
		output, err := a.handlers.TaskRunner.Run(ctx, assignment.Input["command"])
		if err != nil {
			return a.fail(ctx, assignment, err)
		}
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:    assignment.WorkflowID,
			MachineID:     assignment.MachineID,
			SiteID:        assignment.SiteID,
			AgentID:       a.cfg.AgentID,
			Type:          assignment.Type,
			Status:        workflow.StatusSucceeded,
			ResultSummary: strings.TrimSpace(output),
			EvidenceRefs:  []string{"task://stdout"},
		})
	default:
		return a.fail(ctx, assignment, fmt.Errorf("unsupported day2 action %s", action))
	}
}
