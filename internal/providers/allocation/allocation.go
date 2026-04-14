package allocation

import (
	"context"

	coreallocation "github.com/opencenter/openCenter-sprout/internal/core/allocation"
)

type Provider interface {
	Allocate(ctx context.Context, req coreallocation.Request) ([]coreallocation.Match, error)
}
