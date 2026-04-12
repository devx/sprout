package messaging

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go"
)

type NATSBus struct {
	conn *nats.Conn
}

func NewNATS(url string) (*NATSBus, error) {
	conn, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("connect to nats: %w", err)
	}
	return &NATSBus{conn: conn}, nil
}

func (b *NATSBus) Close() {
	b.conn.Close()
}

func (b *NATSBus) Publish(_ context.Context, subject string, payload []byte) error {
	if err := b.conn.Publish(subject, payload); err != nil {
		return err
	}
	return b.conn.Flush()
}

func (b *NATSBus) Subscribe(subject string, handler Handler) error {
	_, err := b.conn.Subscribe(subject, func(msg *nats.Msg) {
		_ = handler(context.Background(), msg.Data)
	})
	return err
}
