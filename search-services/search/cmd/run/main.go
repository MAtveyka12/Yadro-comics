package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/adapters/db"
	searchgrpc "yadro.com/course/search/adapters/grpc"
	"yadro.com/course/search/adapters/initiator"
	natsadapter "yadro.com/course/search/adapters/nats"
	"yadro.com/course/search/adapters/words"
	"yadro.com/course/search/config"
	"yadro.com/course/search/core"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		_, _ = os.Stderr.WriteString("config load error: " + err.Error() + "\n")
		os.Exit(1)
	}

	log := mustMakeLogger(cfg.LogLevel)

	if err := run(cfg, log); err != nil {
		log.Error("search service failed", slog.Any("err", err))
		os.Exit(1)
	}
}

func run(cfg config.Config, log *slog.Logger) error {
	log.Info("starting search service", slog.String("addr", cfg.Address))

	storage, err := db.New(log, cfg.DBAddress)
	if err != nil {
		return err
	}
	defer storage.Close()

	wordsClient, err := words.NewClient(cfg.WordsAddress)
	if err != nil {
		return err
	}
	defer func() {
		if err := wordsClient.Close(); err != nil {
			log.Warn("failed to close words client", slog.Any("err", err))
		}
	}()

	service, err := core.NewService(log, storage, wordsClient, cfg.DefaultLimit, cfg.MaxLimit)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	indexInitiator := initiator.New(log, service, cfg.IndexTTL)
	go indexInitiator.Start(ctx)

	if cfg.BrokerAddress != "" {
		subscriber, err := natsadapter.NewSubscriber(
			cfg.BrokerAddress,
			log,
			func(ctx context.Context) error {
				log.Info("rebuilding index due to DB update event")
				return service.BuildIndex(ctx)
			},
			func(ctx context.Context) error {
				log.Info("resetting index due to DB drop event")
				return service.BuildIndex(ctx)
			},
		)

		if err != nil {
			return err
		}

		defer func() {
			if err := subscriber.Close(); err != nil {
				log.Warn("failed to close NATS subscriber", slog.Any("err", err))
			}
		}()
	}

	listener, err := net.Listen("tcp", cfg.Address)
	if err != nil {
		return err
	}

	server := grpc.NewServer()

	searchpb.RegisterSearchServer(server, searchgrpc.NewServer(service))
	reflection.Register(server)

	go func() {
		<-ctx.Done()
		log.Info("shutting down search service")
		server.GracefulStop()
	}()

	if err := server.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return err
	}

	return nil
}

func mustMakeLogger(level string) *slog.Logger {
	var lvl slog.Level

	switch level {
	case "DEBUG", "debug":
		lvl = slog.LevelDebug
	case "INFO", "info":
		lvl = slog.LevelInfo
	case "WARN", "warning", "WARNing":
		lvl = slog.LevelWarn
	case "ERROR", "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl}))
}
