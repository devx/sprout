package network

import (
	"context"

	corenetwork "github.com/opencenter/openCenter-sprout/internal/core/network"
)

type builtinStore interface {
	CreateNetwork(ctx context.Context, item corenetwork.Network) error
	GetNetwork(ctx context.Context, id string) (corenetwork.Network, error)
	ListNetworks(ctx context.Context, siteID string) ([]corenetwork.Network, error)
}

type Builtin struct {
	store builtinStore
}

func NewBuiltin(store builtinStore) *Builtin {
	return &Builtin{store: store}
}

func (b *Builtin) CreateNetwork(ctx context.Context, item corenetwork.Network) error {
	return b.store.CreateNetwork(ctx, item)
}

func (b *Builtin) GetNetwork(ctx context.Context, id string) (corenetwork.Network, error) {
	return b.store.GetNetwork(ctx, id)
}

func (b *Builtin) ListNetworks(ctx context.Context, siteID string) ([]corenetwork.Network, error) {
	return b.store.ListNetworks(ctx, siteID)
}
