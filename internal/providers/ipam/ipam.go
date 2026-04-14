package ipam

import (
	"context"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

type AllocationRequest struct {
	NetworkID  string
	MachineID  string
	MACAddress string
	Hostname   string
}

type Provider interface {
	Allocate(ctx context.Context, req AllocationRequest) (corenetwork.IPAllocation, error)
	Release(ctx context.Context, networkID, machineID string) error
	Get(ctx context.Context, machineID, networkID string) (corenetwork.IPAllocation, error)
	List(ctx context.Context, networkID, machineID string) ([]corenetwork.IPAllocation, error)
}
