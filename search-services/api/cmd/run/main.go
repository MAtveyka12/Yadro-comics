package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"yadro.com/course/api/adapters/aaa"
	"yadro.com/course/api/adapters/rest"
	"yadro.com/course/api/adapters/rest/middleware"
	"yadro.com/course/api/adapters/search"
	"yadro.com/course/api/adapters/update"
	"yadro.com/course/api/adapters/words"
	"yadro.com/course/api/config"
	"yadro.com/course/api/core"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		slog.Error("config load error", "error", err)
		os.Exit(1)
	}

	log := mustMakeLogger(cfg.LogLevel)

	log.Info("starting api gateway", "addr", cfg.HTTPConfig.Address)
	log.Debug("debug messages are enabled")

	updateClient, err := update.NewClient(cfg.UpdateAddress, log)
	if err != nil {
		log.Error("cannot init update adapter", "error", err)
		os.Exit(1)
	}

	defer func() {
		if err := updateClient.Close(); err != nil {
			log.Error("failed to close update client", "error", err)
		}
	}()

	wordsClient, err := words.NewClient(cfg.WordsAddress, log)
	if err != nil {
		log.Error("cannot init words adapter", "error", err)
		return
	}

	defer func() {
		if err := wordsClient.Close(); err != nil {
			log.Error("failed to close words client", "error", err)
		}
	}()

	searchClient, err := search.NewClient(cfg.SearchAddress, log)
	if err != nil {
		log.Error("cannot init search adapter", "error", err)
		return
	}

	defer func() {
		if err := searchClient.Close(); err != nil {
			log.Error("failed to close search client", "error", err)
		}
	}()

	authService, err := aaa.New(cfg.TokenTTL, log)
	if err != nil {
		log.Error("cannot init auth service", "error", err)
		return
	}

	mux := http.NewServeMux()

	pingers := map[string]core.Pinger{
		"words":  wordsClient,
		"update": updateClient,
		"search": searchClient,
	}

	mux.Handle("GET /api/ping", rest.NewPingHandler(log, pingers))
	mux.Handle("POST /api/login", rest.NewLoginHandler(log, authService))

	updateHandler := rest.NewUpdateHandler(log, updateClient)
	dropHandler := rest.NewDropHandler(log, updateClient)

	mux.Handle("POST /api/db/update", middleware.Auth(updateHandler, authService))
	mux.Handle("GET /api/db/stats", rest.NewUpdateStatsHandler(log, updateClient))
	mux.Handle("GET /api/db/status", rest.NewUpdateStatusHandler(log, updateClient))
	mux.Handle("DELETE /api/db", middleware.Auth(dropHandler, authService))

	searchHandler := rest.NewSearchHandler(log, searchClient)
	indexSearchHandler := rest.NewIndexSearchHandler(log, searchClient)

	mux.Handle("GET /api/search", middleware.Concurrency(searchHandler, cfg.SearchConcurrency))
	mux.Handle("GET /api/isearch", middleware.Rate(indexSearchHandler, cfg.SearchRate))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Error("panic recovered", "error", err, "path", r.URL.Path)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		mux.ServeHTTP(w, r)
	})

	server := http.Server{
		Addr:              cfg.HTTPConfig.Address,
		ReadTimeout:       cfg.HTTPConfig.Timeout,
		ReadHeaderTimeout: cfg.HTTPConfig.Timeout,
		WriteTimeout:      cfg.HTTPConfig.Timeout,
		IdleTimeout:       90 * time.Second,
		Handler:           handler,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Debug("shutting down server")
		if err := server.Shutdown(context.Background()); err != nil {
			log.Error("erroneous shutdown", "error", err)
		}
	}()

	log.Info("server listening", "address", cfg.HTTPConfig.Address)
	if err := server.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			log.Error("server closed unexpectedly", "error", err)
			return
		}
	}
	log.Info("server stopped")
}

func mustMakeLogger(logLevel string) *slog.Logger {
	var lvl slog.Level

	switch logLevel {
	case "DEBUG", "debug":
		lvl = slog.LevelDebug
	case "INFO", "info":
		lvl = slog.LevelInfo
	case "WARN", "WARNING", "warn", "warning":
		lvl = slog.LevelWarn
	case "ERROR", "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: lvl})

	return slog.New(handler)
}
