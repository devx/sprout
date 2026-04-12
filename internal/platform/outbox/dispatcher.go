package outbox

import (
	"context"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

type repository interface {
	PendingOutbox(ctx context.Context) ([]store.OutboxMessage, error)
	MarkOutboxPublished(ctx context.Context, id string, at time.Time) error
}

type publisher interface {
	Publish(ctx context.Context, subject string, payload []byte) error
}

type Dispatcher struct {
	repo repository
	bus  publisher
}

func NewDispatcher(repo repository, bus publisher) *Dispatcher {
	return &Dispatcher{repo: repo, bus: bus}
}

func (d *Dispatcher) FlushOnce(ctx context.Context) error {
	items, err := d.repo.PendingOutbox(ctx)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	for _, item := range items {
		if err := d.bus.Publish(ctx, item.Subject, item.Payload); err != nil {
			return err
		}
		if err := d.repo.MarkOutboxPublished(ctx, item.ID, now); err != nil {
			return err
		}
	}
	return nil
}
