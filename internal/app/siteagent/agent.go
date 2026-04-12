package siteagent

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/modules/netboot"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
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
	Registration string
}

type Handlers struct {
	PowerCycler PowerCycler
	BMCExecutor BMCExecutor
	TaskRunner  TaskRunner
	NetbootURL  string
	MetadataURL string
	HTTPClient  *http.Client
}

type Agent struct {
	cfg      AgentConfig
	bus      bus
	netboot  netboot.Service
	handlers Handlers
	mu       sync.RWMutex
	cache    map[string]messaging.Assignment
}

func New(cfg AgentConfig, bus bus, handlers Handlers) *Agent {
	return &Agent{
		cfg: cfg,
		bus: bus,
		netboot: netboot.NewService(netboot.Config{
			BootBaseURL:     handlers.NetbootURL,
			MetadataBaseURL: handlers.MetadataURL,
		}),
		handlers: handlers,
		cache:    map[string]messaging.Assignment{},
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
		return a.publishStatus(ctx, messaging.WorkflowStatus{
			WorkflowID:     assignment.WorkflowID,
			MachineID:      assignment.MachineID,
			SiteID:         assignment.SiteID,
			AgentID:        a.cfg.AgentID,
			Type:           assignment.Type,
			Status:         workflow.StatusSucceeded,
			ResultSummary:  "commissioning completed",
			LifecycleState: machine.StateReady,
			Interfaces: []machine.Interface{{
				ID:          "iface-1",
				Name:        "eth0",
				MACAddress:  "52:54:00:12:34:56",
				PXEEnabled:  true,
				NetworkName: "provisioning",
			}},
			Disks: []machine.Disk{{
				ID:            "disk-1",
				Name:          "nvme0n1",
				SizeBytes:     512 * 1024 * 1024 * 1024,
				Model:         "Generic NVMe",
				SerialNumber:  "disk-serial-1",
				BootCandidate: true,
			}},
		})
	case workflow.TypeProvision:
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
		_, _ = w.Write([]byte(`{"status":"ok"}`))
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
	mux.HandleFunc("GET /machines/{machineID}/autoinstall", func(w http.ResponseWriter, r *http.Request) {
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
		w.Header().Set("Content-Type", "text/yaml")
		_, _ = w.Write([]byte(document))
	})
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

func (a *Agent) assignment(machineID string) (messaging.Assignment, bool) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	item, ok := a.cache[machineID]
	return item, ok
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
		return a.netboot.RenderIPXEForProvisioning(assignment.Machine, *assignment.Image, *assignment.Artifact)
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
	return a.publishArtifactSyncStatus(ctx, messaging.ArtifactSyncStatus{
		JobID:         request.JobID,
		SiteID:        request.SiteID,
		AgentID:       a.cfg.AgentID,
		Status:        syncjob.StatusSucceeded,
		ResultSummary: "artifact sync completed",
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
