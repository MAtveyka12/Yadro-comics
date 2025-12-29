package grpcserver

import (
	"context"
	"fmt"
	"log"
	"net"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	wordspb "yadro.com/course/proto/words"
	"yadro.com/course/words/config"
	"yadro.com/course/words/internal/controllers"
)

type GRPCServer struct {
	grpcServer *grpc.Server
	config     *config.Config
}

func New(cfg *config.Config, handler *controllers.Handler) *GRPCServer {
	grpcServer := grpc.NewServer(
		grpc.MaxRecvMsgSize(cfg.WordsServer.MaxMessageSize),
		grpc.MaxSendMsgSize(cfg.WordsServer.MaxMessageSize),
	)

	wordspb.RegisterWordsServer(grpcServer, handler)

	reflection.Register(grpcServer)

	return &GRPCServer{
		grpcServer: grpcServer,
		config:     cfg,
	}
}

func (s *GRPCServer) Start() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)

	listener, err := net.Listen("tcp", s.config.WordsServer.Address())
	if err != nil {
		return fmt.Errorf("failed to listen: %v", err)
	}

	go func() {
		log.Printf("Starting gRPC server on %s", s.config.WordsServer.Address())
		if err := s.grpcServer.Serve(listener); err != nil {
			log.Printf("Failed to start gRPC server: %s", err.Error())
			stop()
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received, stopping gRPC server...")

	return s.shutdown()
}

func (s *GRPCServer) shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.config.WordsServer.ShutdownTimeout)
	defer cancel()

	time.AfterFunc(s.config.WordsServer.ShutdownTimeout, func() {
		log.Println("Graceful shutdown timed out, forcing stop...")
		s.grpcServer.Stop()
	})

	done := make(chan struct{})
	go func() {
		s.grpcServer.GracefulStop()
		close(done)
	}()

	select {
	case <-ctx.Done():
		log.Println("Server forced to shutdown")
		return fmt.Errorf("server forced to shutdown")
	default:
		log.Println("Server exited gracefully")
		return nil
	}
}
