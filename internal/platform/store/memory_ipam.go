package store

import (
	"context"
	"sort"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

func (m *Memory) CreateIPAllocation(_ context.Context, item corenetwork.IPAllocation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ipAllocations[item.ID] = item
	return nil
}

func (m *Memory) UpdateIPAllocation(_ context.Context, item corenetwork.IPAllocation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.ipAllocations[item.ID]; !ok {
		return ErrNotFound
	}
	m.ipAllocations[item.ID] = item
	return nil
}

func (m *Memory) FindActiveIPAllocation(_ context.Context, networkID, machineID string) (corenetwork.IPAllocation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, item := range m.ipAllocations {
		if item.NetworkID == networkID && item.MachineID == machineID && item.ReleasedAt == nil {
			return item, nil
		}
	}
	return corenetwork.IPAllocation{}, ErrNotFound
}

func (m *Memory) ListIPAllocations(_ context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	items := []corenetwork.IPAllocation{}
	for _, item := range m.ipAllocations {
		if networkID != "" && item.NetworkID != networkID {
			continue
		}
		if machineID != "" && item.MachineID != machineID {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].AllocatedAt.Before(items[j].AllocatedAt) })
	return items, nil
}
