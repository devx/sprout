package store

import (
	"context"
	"sort"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

func (m *Memory) CreateNetwork(_ context.Context, item corenetwork.Network) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.networks[item.ID] = item
	return nil
}

func (m *Memory) GetNetwork(_ context.Context, id string) (corenetwork.Network, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	item, ok := m.networks[id]
	if !ok {
		return corenetwork.Network{}, ErrNotFound
	}
	return item, nil
}

func (m *Memory) ListNetworks(_ context.Context, siteID string) ([]corenetwork.Network, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []corenetwork.Network{}
	for _, item := range m.networks {
		if siteID == "" || item.SiteID == siteID {
			items = append(items, item)
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Name < items[j].Name })
	return items, nil
}
