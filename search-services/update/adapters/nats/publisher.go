package nats

import (
	"fmt"
	"log/slog"

	"github.com/nats-io/nats.go"
)

const (
	TopicDBUpdated = "xkcd.db.updated"
	TopicDBDropped = "xkcd.db.dropped"
)

type Publisher struct {
	conn *nats.Conn
	log  *slog.Logger
}

func NewPublisher(address string, log *slog.Logger) (*Publisher, error) {
	if address == "" {
		return nil, fmt.Errorf("broker address must be set")
	}

	conn, err := nats.Connect(address)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to NATS: %w", err)
	}

	log.Info("connected to NATS broker", "address", address)

	return &Publisher{
		conn: conn,
		log:  log,
	}, nil
}

func (p *Publisher) PublishDBUpdated() error {
	if err := p.conn.Publish(TopicDBUpdated, []byte("XKCD DB has been updated")); err != nil {
		return fmt.Errorf("failed to publish DB updated event: %w", err)
	}

	err := p.conn.Flush()
	if err != nil {
		return fmt.Errorf("failed to flush NATS connection: %w", err)
	}

	p.log.Info("published DB updated event", "topic", TopicDBUpdated)

	return nil
}

func (p *Publisher) PublishDBDropped() error {
	if err := p.conn.Publish(TopicDBDropped, []byte("XKCD DB has been dropped")); err != nil {
		return fmt.Errorf("failed to publish DB dropped event: %w", err)
	}

	err := p.conn.Flush()
	if err != nil {
		return fmt.Errorf("failed to flush NATS connection: %w", err)
	}

	p.log.Info("published DB dropped event", "topic", TopicDBDropped)

	return nil
}

func (p *Publisher) Close() error {
	if p.conn != nil {
		p.conn.Close()
	}

	return nil
}
