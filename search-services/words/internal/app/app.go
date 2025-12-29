package app

import (
	"fmt"

	"yadro.com/course/words/config"
	"yadro.com/course/words/internal/controllers"
	"yadro.com/course/words/internal/service"
	grpcserver "yadro.com/course/words/pkg/grpc_server"
)

type App struct {
	grpcServer *grpcserver.GRPCServer
}

func New() (*App, error) {
	cfg, err := config.LoadConfig()
	if err != nil {
		return nil, err
	}

	words := service.NewWordsService(cfg.WordsServer.MaxMessageSize)
	service := service.NewService(words)
	handler := controllers.NewHandler(*service)
	grpcServer := grpcserver.New(cfg, handler)

	return &App{
		grpcServer: grpcServer,
	}, nil
}

func (a *App) Run() error {
	if err := a.grpcServer.Start(); err != nil {
		return fmt.Errorf("app run failed: %s", err.Error())
	}

	return nil
}

