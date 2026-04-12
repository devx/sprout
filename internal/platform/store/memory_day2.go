package store

import (
	"context"
	"sort"

	"github.com/opencenter/openCenter-sprout/internal/core/approval"
	"github.com/opencenter/openCenter-sprout/internal/core/day2"
	"github.com/opencenter/openCenter-sprout/internal/core/evidence"
	"github.com/opencenter/openCenter-sprout/internal/core/policy"
	"github.com/opencenter/openCenter-sprout/internal/core/syncjob"
)

func (m *Memory) CreateApproval(_ context.Context, item approval.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.approvals[item.ID] = item
	return nil
}

func (m *Memory) GetApproval(_ context.Context, id string) (approval.Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.approvals[id]
	if !ok {
		return approval.Record{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) ListApprovals(_ context.Context, machineID string) ([]approval.Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []approval.Record{}
	for _, item := range m.approvals {
		if machineID == "" || item.MachineID == machineID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) CreateActionExecution(_ context.Context, item day2.Execution) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.executions[item.ID] = item
	return nil
}

func (m *Memory) GetActionExecution(_ context.Context, id string) (day2.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.executions[id]
	if !ok {
		return day2.Execution{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) GetActionExecutionByWorkflowID(_ context.Context, workflowID string) (day2.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, item := range m.executions {
		if item.WorkflowID == workflowID {
			return item, nil
		}
	}
	return day2.Execution{}, ErrNotFound
}

func (m *Memory) UpdateActionExecution(_ context.Context, item day2.Execution) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.executions[item.ID]; !ok {
		return ErrNotFound
	}
	m.executions[item.ID] = item
	return nil
}

func (m *Memory) ListActionExecutions(_ context.Context, machineID string) ([]day2.Execution, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []day2.Execution{}
	for _, item := range m.executions {
		if machineID == "" || item.MachineID == machineID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) CreateEvidence(_ context.Context, item evidence.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.evidence = append(m.evidence, item)
	return nil
}

func (m *Memory) ListEvidence(_ context.Context, executionID string) ([]evidence.Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []evidence.Record{}
	for _, item := range m.evidence {
		if executionID == "" || item.ExecutionID == executionID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) CreatePolicyDecision(_ context.Context, item policy.Decision) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.policies = append(m.policies, item)
	return nil
}

func (m *Memory) ListPolicyDecisions(_ context.Context, machineID string) ([]policy.Decision, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []policy.Decision{}
	for _, item := range m.policies {
		if machineID == "" || item.MachineID == machineID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}

func (m *Memory) CreateSyncJob(_ context.Context, item syncjob.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.syncJobs[item.ID] = item
	return nil
}

func (m *Memory) GetSyncJob(_ context.Context, id string) (syncjob.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.syncJobs[id]
	if !ok {
		return syncjob.Job{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) UpdateSyncJob(_ context.Context, item syncjob.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.syncJobs[item.ID]; !ok {
		return ErrNotFound
	}
	m.syncJobs[item.ID] = item
	return nil
}

func (m *Memory) ListSyncJobs(_ context.Context, siteID string) ([]syncjob.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []syncjob.Job{}
	for _, item := range m.syncJobs {
		if siteID == "" || item.SiteID == siteID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}
