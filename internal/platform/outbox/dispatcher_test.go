package outbox

import (
	"context"
	"testing"
	"time"

	"github.com/opencenter/openCenter-sprout/internal/platform/store"
)

func TestDispatcherFlushesPendingMessages(t *testing.T) {
	ctx := context.Background()
	repo := store.NewMemory()
	if err := repo.AddOutbox(ctx, store.OutboxMessage{
		ID:        "msg-1",
		Subject:   "sprout.v1.site.lab-a.assignments",
		Payload:   []byte(`{"workflowId":"wf-1"}`),
		CreatedAt: time.Now().UTC(),
	}); err != nil {
		t.Fatalf("add outbox: %v", err)
	}

	bus := &fakePublisher{}
	dispatcher := NewDispatcher(repo, bus)

	if err := dispatcher.FlushOnce(ctx); err != nil {
		t.Fatalf("flush once: %v", err)
	}

	if len(bus.subjects) != 1 {
		t.Fatalf("expected 1 published message, got %d", len(bus.subjects))
	}
	if bus.subjects[0] != "sprout.v1.site.lab-a.assignments" {
		t.Fatalf("unexpected subject %q", bus.subjects[0])
	}

	pending, err := repo.PendingOutbox(ctx)
	if err != nil {
		t.Fatalf("pending outbox: %v", err)
	}
	if len(pending) != 0 {
		t.Fatalf("expected outbox to be empty after publish")
	}
}

type fakePublisher struct {
	subjects []string
	payloads [][]byte
}

func (f *fakePublisher) Publish(_ context.Context, subject string, payload []byte) error {
	f.subjects = append(f.subjects, subject)
	f.payloads = append(f.payloads, payload)
	return nil
}
