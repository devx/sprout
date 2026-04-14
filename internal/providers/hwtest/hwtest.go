package hwtest

import (
	"context"

	corehwtest "github.com/opencenter/openCenter-sprout/internal/core/hwtest"
	"github.com/opencenter/openCenter-sprout/internal/core/machine"
)

type Request struct {
	Machine machine.Machine `json:"machine"`
}

type Provider interface {
	RunSuite(ctx context.Context, req Request) (corehwtest.Result, error)
}
