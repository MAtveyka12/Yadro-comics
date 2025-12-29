package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	updatepb "yadro.com/course/proto/update"
	"yadro.com/course/update/adapters/db"
	updategrpc "yadro.com/course/update/adapters/grpc"
	"yadro.com/course/update/adapters/nats"
	"yadro.com/course/update/adapters/words"
	"yadro.com/course/update/adapters/xkcd"
	"yadro.com/course/update/config"
	"yadro.com/course/update/core"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		_, _ = os.Stderr.WriteString("config load error: " + err.Error() + "\n")
		os.Exit(1)
		return
	}

	log := mustMakeLogger(cfg.UpdateServer.LogLevel)

	if err := run(cfg, log); err != nil {
		log.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func run(cfg *config.Config, log *slog.Logger) error {
	log.Info("starting update server", "addr", cfg.UpdateServer.Address)
	log.Debug("debug messages are enabled")

	storage, err := db.New(log, cfg.UpdateServer.DBAddress)
	if err != nil {
		return fmt.Errorf("failed to connect to db: %s", err.Error())
	}

	if err := storage.Migrate(); err != nil {
		return fmt.Errorf("failed to migrate db: %s", err.Error())
	}

	xkcd, err := xkcd.NewClient(cfg.UpdateServer.XKCD.URL, cfg.UpdateServer.XKCD.Timeout, log)
	if err != nil {
		return fmt.Errorf("failed create XKCD client: %s", err.Error())
	}

	words, err := words.NewClient(cfg.UpdateServer.WordsAddress, log)
	if err != nil {
		return fmt.Errorf("failed create Words client: %s", err.Error())
	}

	updater, err := core.NewService(log, storage, xkcd, words, cfg.UpdateServer.XKCD.Concurrency)
	if err != nil {
		return fmt.Errorf("failed create Update service: %s", err.Error())
	}

	var publisher *nats.Publisher
	if cfg.UpdateServer.BrokerAddress != "" {
		publisher, err = nats.NewPublisher(cfg.UpdateServer.BrokerAddress, log)
		if err != nil {
			return fmt.Errorf("failed to create NATS publisher: %s", err.Error())
		}

		defer func() {
			if err := publisher.Close(); err != nil {
				log.Warn("failed to close NATS publisher", "error", err)
			}
		}()
	}

	listener, err := net.Listen("tcp", cfg.UpdateServer.Address)
	if err != nil {
		return fmt.Errorf("failed to listen: %s", err.Error())
	}

	s := grpc.NewServer()

	updatepb.RegisterUpdateServer(s, updategrpc.NewServer(updater, publisher, log))
	reflection.Register(s)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Debug("shutting down server")
		s.GracefulStop()
	}()

	if err := s.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve: %s", err.Error())
	}

	return nil
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var level slog.Level

	switch logLevel {
	case "DEBUG", "debug":
		level = slog.LevelDebug
	case "INFO", "info":
		level = slog.LevelInfo
	case "WARN", "WARNING", "warn", "warning":
		level = slog.LevelWarn
	case "ERROR", "error":
		level = slog.LevelError
	default:
		level = slog.LevelInfo
	}

	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})

	return slog.New(handler)
}
