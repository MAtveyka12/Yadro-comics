package initiator

import (
	"context"
	"log/slog"
	"time"

	"yadro.com/course/search/core"
)

type Initiator struct {
	log      *slog.Logger
	service  core.IndexBuilder
	interval time.Duration
}

func New(log *slog.Logger, service core.IndexBuilder, interval time.Duration) *Initiator {
	return &Initiator{
		log:      log,
		service:  service,
		interval: interval,
	}
}

func (i *Initiator) Start(ctx context.Context) {
	i.log.Info("building index on startup")
	if err := i.service.BuildIndex(ctx); err != nil {
		i.log.Error("failed to build index on startup", slog.Any("err", err))
	} else {
		i.log.Info("index built successfully on startup")
	}

	ticker := time.NewTicker(i.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			i.log.Info("stopping index initiator")
			return
		case <-ticker.C:
			i.log.Info("building index on timer", slog.Duration("interval", i.interval))
			if err := i.service.BuildIndex(ctx); err != nil {
				i.log.Error("failed to build index", slog.Any("err", err))
			} else {
				i.log.Info("index built successfully")
			}
		}
	}
}
