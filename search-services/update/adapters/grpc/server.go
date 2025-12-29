package grpc

import (
	"context"
	"log/slog"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	updatepb "yadro.com/course/proto/update"
	"yadro.com/course/update/adapters/nats"
	"yadro.com/course/update/core"
)

func NewServer(service core.Updater, publisher *nats.Publisher, log *slog.Logger) *Server {
	return &Server{
		service:   service,
		publisher: publisher,
		log:       log,
	}
}

type Server struct {
	updatepb.UnimplementedUpdateServer
	service   core.Updater
	publisher *nats.Publisher
	log       *slog.Logger
}

func (s *Server) Ping(_ context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Status(ctx context.Context, _ *emptypb.Empty) (*updatepb.StatusReply, error) {
	statusValue := s.service.Status(ctx)

	var pbStatus updatepb.Status
	switch statusValue {
	case core.StatusRunning:
		pbStatus = updatepb.Status_STATUS_RUNNING
	case core.StatusIdle:
		pbStatus = updatepb.Status_STATUS_IDLE
	default:
		pbStatus = updatepb.Status_STATUS_UNSPECIFIED
	}

	return &updatepb.StatusReply{Status: pbStatus}, nil
}

func (s *Server) Update(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := s.service.Update(ctx); err != nil {
		if err == core.ErrUpdateInProgress {
			return nil, status.Error(codes.AlreadyExists, err.Error())
		}

		return nil, status.Error(codes.Internal, err.Error())
	}

	if s.publisher != nil {
		if err := s.publisher.PublishDBUpdated(); err != nil {
			if s.log != nil {
				s.log.Warn("failed to publish DB updated event", "error", err)
			}
		}
	}

	return &emptypb.Empty{}, nil
}

func (s *Server) Stats(ctx context.Context, _ *emptypb.Empty) (*updatepb.StatsReply, error) {
	stats, err := s.service.Stats(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &updatepb.StatsReply{
		WordsTotal:    int64(stats.WordsTotal),
		WordsUnique:   int64(stats.WordsUnique),
		ComicsFetched: int64(stats.ComicsFetched),
		ComicsTotal:   int64(stats.ComicsTotal),
	}, nil
}

func (s *Server) Drop(ctx context.Context, _ *emptypb.Empty) (*emptypb.Empty, error) {
	if err := s.service.Drop(ctx); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	if s.publisher != nil {
		if err := s.publisher.PublishDBDropped(); err != nil {
			if s.log != nil {
				s.log.Warn("failed to publish DB dropped event", "error", err)
			}
		}
	}

	return &emptypb.Empty{}, nil
}
