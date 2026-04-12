package controlplane

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/opencenter/openCenter-sprout/internal/core/audit"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
	"github.com/opencenter/openCenter-sprout/internal/platform/auth"
	"github.com/opencenter/openCenter-sprout/internal/platform/messaging"
	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

var ErrForbidden = errors.New("forbidden")

type repository interface {
	CreateSite(ctx context.Context, item site.Site) error
	GetSite(ctx context.Context, id string) (site.Site, error)
	GetSiteBySlug(ctx context.Context, slug string) (site.Site, error)
	ListSites(ctx context.Context) ([]site.Site, error)
	UpdateSite(ctx context.Context, item site.Site) error
	CreateAgent(ctx context.Context, item site.Agent) error
	GetAgent(ctx context.Context, id string) (site.Agent, error)
	ListAgents(ctx context.Context, siteID string) ([]site.Agent, error)
	UpdateAgent(ctx context.Context, item site.Agent) error
	CreateMachine(ctx context.Context, item machine.Machine) error
	GetMachine(ctx context.Context, id string) (machine.Machine, error)
	UpdateMachine(ctx context.Context, item machine.Machine) error
	ListMachines(ctx context.Context, siteID string) ([]machine.Machine, error)
	CreateWorkflow(ctx context.Context, item workflow.Run) error
	GetWorkflow(ctx context.Context, id string) (workflow.Run, error)
	UpdateWorkflow(ctx context.Context, item workflow.Run) error
	ListWorkflows(ctx context.Context, machineID string) ([]workflow.Run, error)
	AddWorkflowEvent(ctx context.Context, item workflow.Event) error
	CreateAuditEvent(ctx context.Context, item audit.Event) error
	ListAuditEvents(ctx context.Context) ([]audit.Event, error)
	AddOutbox(ctx context.Context, item store.OutboxMessage) error
	PendingOutbox(ctx context.Context) ([]store.OutboxMessage, error)
}

type Config struct {
	RoleMappings map[string]auth.Role
}

type Service struct {
	repo repository
	cfg  Config
}

type Actor struct {
	Subject string
	Role    auth.Role
}

type CreateSiteInput struct {
	Name   string
	Slug   string
	Labels map[string]string
}

type CreateMachineInput struct {
	SiteID       string
	Hostname     string
	SerialNumber string
	AssetTag     string
	Architecture string
	Labels       map[string]string
	Lifecycle    machine.State
	BMC          *machine.BMC
}

type StartWorkflowInput struct {
	MachineID   string
	Type        workflow.Type
	Reason      string
	ImageRef    string
	ProfileRef  string
	RequestedBy string
}

type RegisterAgentInput struct {
	SiteID       string
	AgentName    string
	Version      string
	Capabilities []string
}

func NewService(repo repository, cfg Config) *Service {
	return &Service{repo: repo, cfg: cfg}
}

func (s *Service) ResolveActor(claims auth.Claims) Actor {
	return Actor{
		Subject: claims.Subject,
		Role:    auth.ResolveRole(claims, s.cfg.RoleMappings),
	}
}

func (s *Service) ListSites(ctx context.Context, actor Actor) ([]site.Site, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListSites(ctx)
}

func (s *Service) GetSite(ctx context.Context, actor Actor, siteID string) (site.Site, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return site.Site{}, ErrForbidden
	}
	return s.repo.GetSite(ctx, siteID)
}

func (s *Service) CreateSite(ctx context.Context, actor Actor, input CreateSiteInput) (site.Site, error) {
	if !auth.Allowed(actor.Role, auth.PermissionAdmin) {
		return site.Site{}, ErrForbidden
	}

	now := time.Now().UTC()
	item := site.Site{
		ID:         uuid.NewString(),
		Name:       input.Name,
		Slug:       input.Slug,
		Status:     site.StatusActive,
		Labels:     cloneMap(input.Labels),
		AgentCount: 0,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if item.Labels == nil {
		item.Labels = map[string]string{}
	}
	if err := s.repo.CreateSite(ctx, item); err != nil {
		return site.Site{}, err
	}
	s.writeAudit(ctx, actor, "site", item.ID, "site.created", "succeeded", map[string]string{"slug": item.Slug})
	return item, nil
}

func (s *Service) CreateMachine(ctx context.Context, actor Actor, input CreateMachineInput) (machine.Machine, error) {
	if !auth.Allowed(actor.Role, auth.PermissionWrite) {
		return machine.Machine{}, ErrForbidden
	}
	if _, err := s.repo.GetSite(ctx, input.SiteID); err != nil {
		return machine.Machine{}, fmt.Errorf("get site: %w", err)
	}
	now := time.Now().UTC()
	state := input.Lifecycle
	if state == "" {
		state = machine.StateDiscovered
	}
	item := machine.Machine{
		ID:             uuid.NewString(),
		SiteID:         input.SiteID,
		Hostname:       input.Hostname,
		SerialNumber:   input.SerialNumber,
		AssetTag:       input.AssetTag,
		Architecture:   input.Architecture,
		LifecycleState: state,
		PowerState:     machine.PowerStateUnknown,
		Labels:         cloneMap(input.Labels),
		BMC:            input.BMC,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if item.Labels == nil {
		item.Labels = map[string]string{}
	}
	if err := s.repo.CreateMachine(ctx, item); err != nil {
		return machine.Machine{}, err
	}
	s.writeAudit(ctx, actor, "machine", item.ID, "machine.created", "succeeded", map[string]string{"siteId": item.SiteID})
	return item, nil
}

func (s *Service) ListMachines(ctx context.Context, actor Actor, siteID string) ([]machine.Machine, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListMachines(ctx, siteID)
}

func (s *Service) GetMachine(ctx context.Context, actor Actor, machineID string) (machine.Machine, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return machine.Machine{}, ErrForbidden
	}
	return s.repo.GetMachine(ctx, machineID)
}

func (s *Service) UpdateMachine(ctx context.Context, actor Actor, machineID string, input CreateMachineInput) (machine.Machine, error) {
	if !auth.Allowed(actor.Role, auth.PermissionWrite) {
		return machine.Machine{}, ErrForbidden
	}
	item, err := s.repo.GetMachine(ctx, machineID)
	if err != nil {
		return machine.Machine{}, err
	}
	if input.Hostname != "" {
		item.Hostname = input.Hostname
	}
	if input.AssetTag != "" {
		item.AssetTag = input.AssetTag
	}
	if len(input.Labels) > 0 {
		item.Labels = cloneMap(input.Labels)
	}
	if input.BMC != nil {
		item.BMC = input.BMC
	}
	item.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateMachine(ctx, item); err != nil {
		return machine.Machine{}, err
	}
	s.writeAudit(ctx, actor, "machine", item.ID, "machine.updated", "succeeded", nil)
	return item, nil
}

func (s *Service) RegisterAgent(ctx context.Context, token string, input RegisterAgentInput, expectedToken string) (site.Agent, error) {
	if token != expectedToken {
		return site.Agent{}, fmt.Errorf("registration token rejected")
	}
	siteRecord, err := s.repo.GetSite(ctx, input.SiteID)
	if err != nil {
		return site.Agent{}, fmt.Errorf("get site: %w", err)
	}
	now := time.Now().UTC()
	item := site.Agent{
		ID:           uuid.NewString(),
		SiteID:       siteRecord.ID,
		SiteSlug:     siteRecord.Slug,
		AgentName:    input.AgentName,
		Version:      input.Version,
		Subject:      messaging.SiteAssignmentSubject(siteRecord.Slug),
		Status:       site.AgentStatusRegistered,
		Capabilities: append([]string(nil), input.Capabilities...),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.repo.CreateAgent(ctx, item); err != nil {
		return site.Agent{}, err
	}
	siteRecord.AgentCount++
	siteRecord.UpdatedAt = now
	if err := s.repo.UpdateSite(ctx, siteRecord); err != nil {
		return site.Agent{}, err
	}
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "agent",
		ActorID:      item.ID,
		ResourceType: "site",
		ResourceID:   siteRecord.ID,
		Action:       "agent.registered",
		Timestamp:    now,
		Outcome:      "succeeded",
		Metadata:     map[string]string{"agentName": item.AgentName},
	})
	return item, nil
}

func (s *Service) ListAgents(ctx context.Context, actor Actor, siteID string) ([]site.Agent, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListAgents(ctx, siteID)
}

func (s *Service) GetAgent(ctx context.Context, actor Actor, agentID string) (site.Agent, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return site.Agent{}, ErrForbidden
	}
	return s.repo.GetAgent(ctx, agentID)
}

func (s *Service) StartWorkflow(ctx context.Context, actor Actor, input StartWorkflowInput) (workflow.Run, error) {
	if !auth.Allowed(actor.Role, auth.PermissionOperate) {
		return workflow.Run{}, ErrForbidden
	}
	host, err := s.repo.GetMachine(ctx, input.MachineID)
	if err != nil {
		return workflow.Run{}, fmt.Errorf("get machine: %w", err)
	}
	siteRecord, err := s.repo.GetSite(ctx, host.SiteID)
	if err != nil {
		return workflow.Run{}, fmt.Errorf("get site: %w", err)
	}

	nextState, err := desiredStateForWorkflow(host.LifecycleState, input.Type)
	if err != nil {
		return workflow.Run{}, err
	}
	host.LifecycleState = nextState
	host.UpdatedAt = time.Now().UTC()
	if err := s.repo.UpdateMachine(ctx, host); err != nil {
		return workflow.Run{}, fmt.Errorf("update machine: %w", err)
	}

	now := time.Now().UTC()
	run := workflow.Run{
		ID:          uuid.NewString(),
		MachineID:   host.ID,
		SiteID:      host.SiteID,
		Type:        input.Type,
		Status:      workflow.StatusPending,
		RequestedBy: actor.Subject,
		Input: map[string]string{
			"reason":     input.Reason,
			"imageRef":   input.ImageRef,
			"profileRef": input.ProfileRef,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := s.repo.CreateWorkflow(ctx, run); err != nil {
		return workflow.Run{}, fmt.Errorf("create workflow: %w", err)
	}
	if err := s.repo.AddWorkflowEvent(ctx, workflow.Event{
		ID:         uuid.NewString(),
		WorkflowID: run.ID,
		Status:     workflow.StatusPending,
		Message:    "workflow accepted",
		CreatedAt:  now,
	}); err != nil {
		return workflow.Run{}, fmt.Errorf("add workflow event: %w", err)
	}

	assignment := map[string]any{
		"workflowId":  run.ID,
		"machineId":   run.MachineID,
		"siteId":      run.SiteID,
		"type":        run.Type,
		"requestedBy": actor.Subject,
		"machine":     host,
		"input":       run.Input,
	}
	payload, err := json.Marshal(assignment)
	if err != nil {
		return workflow.Run{}, fmt.Errorf("marshal assignment: %w", err)
	}
	if err := s.repo.AddOutbox(ctx, store.OutboxMessage{
		ID:        uuid.NewString(),
		Subject:   messaging.SiteAssignmentSubject(siteRecord.Slug),
		Payload:   payload,
		CreatedAt: now,
	}); err != nil {
		return workflow.Run{}, fmt.Errorf("create outbox: %w", err)
	}

	s.writeAudit(ctx, actor, "workflow", run.ID, "workflow.requested", "succeeded", map[string]string{
		"machineId": host.ID,
		"type":      string(run.Type),
	})

	return run, nil
}

func (s *Service) ListWorkflows(ctx context.Context, actor Actor, machineID string) ([]workflow.Run, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListWorkflows(ctx, machineID)
}

func (s *Service) GetWorkflow(ctx context.Context, workflowID string) (workflow.Run, error) {
	return s.repo.GetWorkflow(ctx, workflowID)
}

func (s *Service) ListAuditEvents(ctx context.Context, actor Actor) ([]audit.Event, error) {
	if !auth.Allowed(actor.Role, auth.PermissionRead) {
		return nil, ErrForbidden
	}
	return s.repo.ListAuditEvents(ctx)
}

func (s *Service) Subscribe(bus messaging.Bus) error {
	if err := bus.Subscribe(messaging.WorkflowStatusSubject(), func(ctx context.Context, payload []byte) error {
		var update messaging.WorkflowStatus
		if err := json.Unmarshal(payload, &update); err != nil {
			return err
		}
		return s.HandleWorkflowStatus(ctx, update)
	}); err != nil {
		return err
	}
	return bus.Subscribe("sprout.v1.site.*.heartbeats", func(ctx context.Context, payload []byte) error {
		var heartbeat messaging.Heartbeat
		if err := json.Unmarshal(payload, &heartbeat); err != nil {
			return err
		}
		return s.HandleHeartbeat(ctx, heartbeat)
	})
}

func (s *Service) HandleHeartbeat(ctx context.Context, heartbeat messaging.Heartbeat) error {
	agentRecord, err := s.repo.GetAgent(ctx, heartbeat.AgentID)
	if err != nil {
		return err
	}
	agentRecord.Status = site.AgentStatusActive
	agentRecord.LastHeartbeatAt = heartbeat.Timestamp
	agentRecord.UpdatedAt = heartbeat.Timestamp
	return s.repo.UpdateAgent(ctx, agentRecord)
}

func (s *Service) HandleWorkflowStatus(ctx context.Context, update messaging.WorkflowStatus) error {
	run, err := s.repo.GetWorkflow(ctx, update.WorkflowID)
	if err != nil {
		return err
	}
	host, err := s.repo.GetMachine(ctx, update.MachineID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	run.Status = update.Status
	run.AssignedAgentID = update.AgentID
	run.ResultSummary = update.ResultSummary
	run.UpdatedAt = now
	if update.Status == workflow.StatusRunning && run.StartedAt == nil {
		run.StartedAt = &now
	}
	if update.Status == workflow.StatusSucceeded || update.Status == workflow.StatusFailed {
		run.CompletedAt = &now
		if run.StartedAt == nil {
			run.StartedAt = &now
		}
	}
	if err := s.repo.UpdateWorkflow(ctx, run); err != nil {
		return err
	}
	if err := s.repo.AddWorkflowEvent(ctx, workflow.Event{
		ID:         uuid.NewString(),
		WorkflowID: run.ID,
		Status:     update.Status,
		Message:    update.ResultSummary,
		Details:    map[string]string{"agentId": update.AgentID},
		CreatedAt:  now,
	}); err != nil {
		return err
	}

	if update.LifecycleState != "" {
		host.LifecycleState = update.LifecycleState
	}
	if update.PowerState != "" {
		host.PowerState = update.PowerState
	}
	if len(update.Interfaces) > 0 {
		host.Interfaces = append([]machine.Interface(nil), update.Interfaces...)
	}
	if len(update.Disks) > 0 {
		host.Disks = append([]machine.Disk(nil), update.Disks...)
	}
	host.UpdatedAt = now
	if err := s.repo.UpdateMachine(ctx, host); err != nil {
		return err
	}

	outcome := "succeeded"
	if update.Status == workflow.StatusFailed {
		outcome = "failed"
	}
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "agent",
		ActorID:      update.AgentID,
		ResourceType: "workflow",
		ResourceID:   run.ID,
		Action:       "workflow.status.updated",
		Timestamp:    now,
		Outcome:      outcome,
		Metadata: map[string]string{
			"status": string(update.Status),
			"type":   string(update.Type),
		},
	})
	return nil
}

func desiredStateForWorkflow(current machine.State, kind workflow.Type) (machine.State, error) {
	switch kind {
	case workflow.TypeCommission:
		if err := machine.Transition(current, machine.StateCommissioning); err != nil {
			return "", err
		}
		return machine.StateCommissioning, nil
	case workflow.TypeProvision:
		if err := machine.Transition(current, machine.StateProvisioning); err != nil {
			return "", err
		}
		return machine.StateProvisioning, nil
	case workflow.TypePowerCycle:
		return current, nil
	case workflow.TypeRelease:
		if err := machine.Transition(current, machine.StateReleasing); err != nil {
			return "", err
		}
		return machine.StateReleasing, nil
	default:
		return "", fmt.Errorf("unsupported workflow type %s", kind)
	}
}

func (s *Service) writeAudit(ctx context.Context, actor Actor, resourceType, resourceID, action, outcome string, metadata map[string]string) {
	_ = s.repo.CreateAuditEvent(ctx, audit.Event{
		ID:           uuid.NewString(),
		ActorType:    "human",
		ActorID:      actor.Subject,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		Action:       action,
		Timestamp:    time.Now().UTC(),
		Outcome:      outcome,
		Metadata:     metadata,
	})
}

func cloneMap(input map[string]string) map[string]string {
	if len(input) == 0 {
		return nil
	}
	out := make(map[string]string, len(input))
	for key, value := range input {
		out[key] = value
	}
	return out
}
