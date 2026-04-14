package ipam

import (
	"context"
	"fmt"
	"net/netip"
	"time"

	"github.com/google/uuid"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

type builtinStore interface {
	GetNetwork(ctx context.Context, id string) (corenetwork.Network, error)
	CreateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error
	UpdateIPAllocation(ctx context.Context, item corenetwork.IPAllocation) error
	FindActiveIPAllocation(ctx context.Context, networkID, machineID string) (corenetwork.IPAllocation, error)
	ListIPAllocations(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error)
}

type Builtin struct {
	store builtinStore
}

func NewBuiltin(store builtinStore) *Builtin {
	return &Builtin{store: store}
}

func (b *Builtin) Allocate(ctx context.Context, req AllocationRequest) (corenetwork.IPAllocation, error) {
	if existing, err := b.store.FindActiveIPAllocation(ctx, req.NetworkID, req.MachineID); err == nil {
		return existing, nil
	}

	network, err := b.store.GetNetwork(ctx, req.NetworkID)
	if err != nil {
		return corenetwork.IPAllocation{}, err
	}
	used, err := b.List(ctx, req.NetworkID, "")
	if err != nil {
		return corenetwork.IPAllocation{}, err
	}

	start, err := netip.ParseAddr(network.RangeStart)
	if err != nil {
		return corenetwork.IPAllocation{}, fmt.Errorf("parse range start: %w", err)
	}
	end, err := netip.ParseAddr(network.RangeEnd)
	if err != nil {
		return corenetwork.IPAllocation{}, fmt.Errorf("parse range end: %w", err)
	}
	if start.Compare(end) > 0 {
		return corenetwork.IPAllocation{}, fmt.Errorf("invalid allocation range %s-%s", network.RangeStart, network.RangeEnd)
	}

	usedIPs := map[string]struct{}{}
	for _, item := range used {
		if item.ReleasedAt == nil {
			usedIPs[item.IPAddress] = struct{}{}
		}
	}

	for current := start; current.Compare(end) <= 0; current = current.Next() {
		if !current.Is4() {
			continue
		}
		if _, exists := usedIPs[current.String()]; exists {
			continue
		}
		item := corenetwork.IPAllocation{
			ID:          uuid.NewString(),
			NetworkID:   req.NetworkID,
			MachineID:   req.MachineID,
			IPAddress:   current.String(),
			MACAddress:  req.MACAddress,
			Hostname:    req.Hostname,
			AllocatedAt: time.Now().UTC(),
		}
		if err := b.store.CreateIPAllocation(ctx, item); err != nil {
			return corenetwork.IPAllocation{}, err
		}
		return item, nil
	}

	return corenetwork.IPAllocation{}, fmt.Errorf("no free IP addresses in network %s", req.NetworkID)
}

func (b *Builtin) Release(ctx context.Context, networkID, machineID string) error {
	item, err := b.store.FindActiveIPAllocation(ctx, networkID, machineID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	item.ReleasedAt = &now
	return b.store.UpdateIPAllocation(ctx, item)
}

func (b *Builtin) Get(ctx context.Context, machineID, networkID string) (corenetwork.IPAllocation, error) {
	return b.store.FindActiveIPAllocation(ctx, networkID, machineID)
}

func (b *Builtin) List(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error) {
	return b.store.ListIPAllocations(ctx, networkID, machineID)
}
