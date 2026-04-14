package store

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/core/approval"
	"github.com/opencenter/openCenter-sprout/internal/core/audit"
	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/discovery"
	"github.com/opencenter/openCenter-sprout/internal/core/evidence"
	"github.com/opencenter/openCenter-sprout/internal/core/integrationjob"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
	"github.com/opencenter/openCenter-sprout/internal/core/policy"
	"github.com/opencenter/openCenter-sprout/internal/core/provisioning"
	"github.com/opencenter/openCenter-sprout/internal/core/site"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
	"github.com/opencenter/openCenter-sprout/internal/core/workflow"
)

var ErrNotFound = errors.New("not found")

type OutboxMessage struct {
	ID          string
	Subject     string
	Payload     []byte
	CreatedAt   time.Time
	PublishedAt *time.Time
}

type Memory struct {
	mu              sync.RWMutex
	sites           map[string]site.Site
	agents          map[string]site.Agent
	machines        map[string]machine.Machine
	networks        map[string]corenetwork.Network
	ipAllocations   map[string]corenetwork.IPAllocation
	discoveries     map[string]discovery.Record
	artifacts       map[string]provisioning.Artifact
	images          map[string]provisioning.Image
	profiles        map[string]provisioning.Profile
	approvals       map[string]approval.Record
	executions      map[string]day2.Execution
	evidence        []evidence.Record
	policies        []policy.Decision
	integrationJobs map[string]integrationjob.Job
	syncJobs        map[string]syncjob.Job
	workflows       map[string]workflow.Run
	workflowEvt     []workflow.Event
	audits          []audit.Event
	outbox          []OutboxMessage
}

func NewMemory() *Memory {
	return &Memory{
		sites:           map[string]site.Site{},
		agents:          map[string]site.Agent{},
		machines:        map[string]machine.Machine{},
		networks:        map[string]corenetwork.Network{},
		ipAllocations:   map[string]corenetwork.IPAllocation{},
		discoveries:     map[string]discovery.Record{},
		artifacts:       map[string]provisioning.Artifact{},
		images:          map[string]provisioning.Image{},
		profiles:        map[string]provisioning.Profile{},
		approvals:       map[string]approval.Record{},
		executions:      map[string]day2.Execution{},
		integrationJobs: map[string]integrationjob.Job{},
		syncJobs:        map[string]syncjob.Job{},
		workflows:       map[string]workflow.Run{},
	}
}

func (m *Memory) CreateSite(_ context.Context, item site.Site) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sites[item.ID] = item
	return nil
}

func (m *Memory) GetSite(_ context.Context, id string) (site.Site, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.sites[id]
	if !ok {
		return site.Site{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) GetSiteBySlug(_ context.Context, slug string) (site.Site, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, item := range m.sites {
		if item.Slug == slug {
			return item, nil
		}
	}
	return site.Site{}, ErrNotFound
}

func (m *Memory) ListSites(_ context.Context) ([]site.Site, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := make([]site.Site, 0, len(m.sites))
	for _, item := range m.sites {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}

func (m *Memory) UpdateSite(_ context.Context, item site.Site) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.sites[item.ID]; !ok {
		return ErrNotFound
	}
	m.sites[item.ID] = item
	return nil
}

func (m *Memory) CreateAgent(_ context.Context, item site.Agent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.agents[item.ID] = item
	return nil
}

func (m *Memory) GetAgent(_ context.Context, id string) (site.Agent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.agents[id]
	if !ok {
		return site.Agent{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) ListAgents(_ context.Context, siteID string) ([]site.Agent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []site.Agent{}
	for _, item := range m.agents {
		if siteID == "" || item.SiteID == siteID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].AgentName < items[j].AgentName })
	return items, nil
}

func (m *Memory) UpdateAgent(_ context.Context, item site.Agent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.agents[item.ID]; !ok {
		return ErrNotFound
	}
	m.agents[item.ID] = item
	return nil
}

func (m *Memory) CreateMachine(_ context.Context, item machine.Machine) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.machines[item.ID] = item
	return nil
}

func (m *Memory) GetMachine(_ context.Context, id string) (machine.Machine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.machines[id]
	if !ok {
		return machine.Machine{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) UpdateMachine(_ context.Context, item machine.Machine) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.machines[item.ID]; !ok {
		return ErrNotFound
	}
	m.machines[item.ID] = item
	return nil
}

func (m *Memory) ListMachines(_ context.Context, siteID string) ([]machine.Machine, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []machine.Machine{}
	for _, item := range m.machines {
		if siteID == "" || item.SiteID == siteID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Hostname < items[j].Hostname })
	return items, nil
}

func (m *Memory) CreateDiscovery(_ context.Context, item discovery.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.discoveries[item.ID] = item
	return nil
}

func (m *Memory) GetDiscovery(_ context.Context, id string) (discovery.Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.discoveries[id]
	if !ok {
		return discovery.Record{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) UpdateDiscovery(_ context.Context, item discovery.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.discoveries[item.ID]; !ok {
		return ErrNotFound
	}
	m.discoveries[item.ID] = item
	return nil
}

func (m *Memory) ListDiscoveries(_ context.Context, siteID string) ([]discovery.Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []discovery.Record{}
	for _, item := range m.discoveries {
		if siteID == "" || item.SiteID == siteID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) CreateArtifact(_ context.Context, item provisioning.Artifact) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.artifacts[item.ID] = item
	return nil
}

func (m *Memory) GetArtifactByRef(_ context.Context, ref string) (provisioning.Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, item := range m.artifacts {
		if item.Ref == ref {
			return item, nil
		}
	}
	return provisioning.Artifact{}, ErrNotFound
}

func (m *Memory) GetArtifact(_ context.Context, id string) (provisioning.Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.artifacts[id]
	if !ok {
		return provisioning.Artifact{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) ListArtifacts(_ context.Context) ([]provisioning.Artifact, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []provisioning.Artifact{}
	for _, item := range m.artifacts {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Ref < items[j].Ref })
	return items, nil
}

func (m *Memory) CreateImage(_ context.Context, item provisioning.Image) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.images[item.ID] = item
	return nil
}

func (m *Memory) GetImageByRef(_ context.Context, ref string) (provisioning.Image, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, item := range m.images {
		if item.Ref == ref {
			return item, nil
		}
	}
	return provisioning.Image{}, ErrNotFound
}

func (m *Memory) GetImage(_ context.Context, id string) (provisioning.Image, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.images[id]
	if !ok {
		return provisioning.Image{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) ListImages(_ context.Context) ([]provisioning.Image, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []provisioning.Image{}
	for _, item := range m.images {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Ref < items[j].Ref })
	return items, nil
}

func (m *Memory) CreateProfile(_ context.Context, item provisioning.Profile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[item.ID] = item
	return nil
}

func (m *Memory) GetProfileByRef(_ context.Context, ref string) (provisioning.Profile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, item := range m.profiles {
		if item.Ref == ref {
			return item, nil
		}
	}
	return provisioning.Profile{}, ErrNotFound
}

func (m *Memory) GetProfile(_ context.Context, id string) (provisioning.Profile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.profiles[id]
	if !ok {
		return provisioning.Profile{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) ListProfiles(_ context.Context) ([]provisioning.Profile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []provisioning.Profile{}
	for _, item := range m.profiles {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Ref < items[j].Ref })
	return items, nil
}

func (m *Memory) CreateWorkflow(_ context.Context, item workflow.Run) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.workflows[item.ID] = item
	return nil
}

func (m *Memory) GetWorkflow(_ context.Context, id string) (workflow.Run, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.workflows[id]
	if !ok {
		return workflow.Run{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) UpdateWorkflow(_ context.Context, item workflow.Run) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.workflows[item.ID]; !ok {
		return ErrNotFound
	}
	m.workflows[item.ID] = item
	return nil
}

func (m *Memory) ListWorkflows(_ context.Context, machineID string) ([]workflow.Run, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []workflow.Run{}
	for _, item := range m.workflows {
		if machineID == "" || item.MachineID == machineID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) AddWorkflowEvent(_ context.Context, item workflow.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.workflowEvt = append(m.workflowEvt, item)
	return nil
}

func (m *Memory) ListWorkflowEvents(_ context.Context, workflowID string) ([]workflow.Event, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []workflow.Event{}
	for _, item := range m.workflowEvt {
		if workflowID == "" || item.WorkflowID == workflowID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) CreateAuditEvent(_ context.Context, item audit.Event) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.audits = append(m.audits, item)
	return nil
}

func (m *Memory) ListAuditEvents(_ context.Context) ([]audit.Event, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := append([]audit.Event(nil), m.audits...)
	sort.Slice(items, func(i, j int) bool { return items[i].Timestamp.Before(items[j].Timestamp) })
	return items, nil
}

func (m *Memory) AddOutbox(_ context.Context, item OutboxMessage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.outbox = append(m.outbox, item)
	return nil
}

func (m *Memory) PendingOutbox(_ context.Context) ([]OutboxMessage, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []OutboxMessage{}
	for _, item := range m.outbox {
		if item.PublishedAt == nil {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) MarkOutboxPublished(_ context.Context, id string, at time.Time) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for idx := range m.outbox {
		if m.outbox[idx].ID == id {
			m.outbox[idx].PublishedAt = &at
			return nil
		}
	}
	return ErrNotFound
}
