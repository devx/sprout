package store

import (
	"context"
	"sort"

	"github.com/opencenter/openCenter-sprout/internal/core/integrationjob"
)

func (m *Memory) CreateIntegrationJob(_ context.Context, item integrationjob.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.integrationJobs[item.ID] = item
	return nil
}

func (m *Memory) GetIntegrationJob(_ context.Context, id string) (integrationjob.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.integrationJobs[id]
	if !ok {
		return integrationjob.Job{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) UpdateIntegrationJob(_ context.Context, item integrationjob.Job) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.integrationJobs[item.ID]; !ok {
		return ErrNotFound
	}
	m.integrationJobs[item.ID] = item
	return nil
}

func (m *Memory) ListIntegrationJobs(_ context.Context, siteID string) ([]integrationjob.Job, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []integrationjob.Job{}
	for _, item := range m.integrationJobs {
		if siteID == "" || item.SiteID == siteID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].CreatedAt.Before(items[j].CreatedAt) })
	return items, nil
}
