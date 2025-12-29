package nats

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

const (
	TopicDBUpdated = "xkcd.db.updated"
	TopicDBDropped = "xkcd.db.dropped"
)

type Subscriber struct {
	conn     *nats.Conn
	log      *slog.Logger
	onUpdate func(ctx context.Context) error
	onDrop   func(ctx context.Context) error
}

func NewSubscriber(address string, log *slog.Logger, onUpdate, onDrop func(ctx context.Context) error) (*Subscriber, error) {
	if address == "" {
		return nil, fmt.Errorf("broker address must be set")
	}

	conn, err := nats.Connect(address)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	log.Info("connected to NATS broker", "address", address)

	sub := &Subscriber{
		conn:     conn,
		log:      log,
		onUpdate: onUpdate,
		onDrop:   onDrop,
	}

	_, err = conn.Subscribe(TopicDBUpdated, func(msg *nats.Msg) {
		log.Info("received DB updated event", "topic", TopicDBUpdated)
		if sub.onUpdate != nil {
			if err := sub.onUpdate(context.Background()); err != nil {
				log.Error("failed to handle DB updated event", "error", err)
			}
		}
	})

	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to subscribe to %s: %w", TopicDBUpdated, err)
	}

	_, err = conn.Subscribe(TopicDBDropped, func(msg *nats.Msg) {
		log.Info("received DB dropped event", "topic", TopicDBDropped)
		if sub.onDrop != nil {
			if err := sub.onDrop(context.Background()); err != nil {
				log.Error("failed to handle DB dropped event", "error", err)
			}
		}
	})

	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("failed to subscribe to %s: %w", TopicDBDropped, err)
	}

	log.Info("subscribed to NATS topics", "topics", []string{TopicDBUpdated, TopicDBDropped})

	return sub, nil
}

func (s *Subscriber) Close() error {
	if s.conn != nil {
		s.conn.Close()
	}

	return nil
}
