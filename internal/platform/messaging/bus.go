package messaging

import (
	"context"
	"strings"
	"sync"
)

type Handler func(context.Context, []byte) error

type Bus interface {
	Publish(ctx context.Context, subject string, payload []byte) error
	Subscribe(subject string, handler Handler) error
}

type InMemoryBus struct {
	mu            sync.RWMutex
	subscriptions map[string][]Handler
}

func NewInMemoryBus() *InMemoryBus {
	return &InMemoryBus{
		subscriptions: map[string][]Handler{},
	}
}

func (b *InMemoryBus) Publish(ctx context.Context, subject string, payload []byte) error {
	b.mu.RLock()
	defer b.mu.RUnlock()
	for pattern, handlers := range b.subscriptions {
		if !matchSubject(pattern, subject) {
			continue
		}
		for _, handler := range handlers {
			if err := handler(ctx, payload); err != nil {
				return err
			}
		}
	}
	return nil
}

func (b *InMemoryBus) Subscribe(subject string, handler Handler) error {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscriptions[subject] = append(b.subscriptions[subject], handler)
	return nil
}

func matchSubject(pattern, subject string) bool {
	pp := strings.Split(pattern, ".")
	sp := strings.Split(subject, ".")

	for idx := 0; idx < len(pp); idx++ {
		if idx >= len(sp) {
			return false
		}
		switch pp[idx] {
		case ">":
			return true
		case "*":
			continue
		default:
			if pp[idx] != sp[idx] {
				return false
			}
		}
	}
	return len(pp) == len(sp)
}
