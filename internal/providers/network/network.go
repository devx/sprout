package network

import (
	"context"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

type Provider interface {
	CreateNetwork(ctx context.Context, item corenetwork.Network) error
	GetNetwork(ctx context.Context, id string) (corenetwork.Network, error)
	ListNetworks(ctx context.Context, siteID string) ([]corenetwork.Network, error)
}
