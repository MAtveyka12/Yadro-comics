package grpc

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	grpcstatus "google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	searchpb "yadro.com/course/proto/search"
	"yadro.com/course/search/core"
)

type Server struct {
	searchpb.UnimplementedSearchServer
	service core.Searcher
}

func NewServer(service core.Searcher) *Server {
	return &Server{service: service}
}

func (s *Server) Ping(context.Context, *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

func (s *Server) Find(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	comics, err := s.service.Search(ctx, req.GetPhrase(), int(req.GetLimit()))
	if err != nil {
		switch {
		case errors.Is(err, core.ErrEmptyPhrase),
			errors.Is(err, core.ErrNoSearchTerms),
			errors.Is(err, core.ErrTooManyRequests):
			return nil, grpcstatus.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, grpcstatus.Error(codes.Internal, err.Error())
		}
	}

	reply := &searchpb.SearchReply{
		Comics: make([]*searchpb.Comic, 0, len(comics)),
		Total:  int64(len(comics)),
	}

	for _, comic := range comics {
		reply.Comics = append(reply.Comics, &searchpb.Comic{
			Id:  int64(comic.ID),
			Url: comic.URL,
		})
	}

	return reply, nil
}

func (s *Server) FindIndex(ctx context.Context, req *searchpb.SearchRequest) (*searchpb.SearchReply, error) {
	comics, err := s.service.SearchIndex(ctx, req.GetPhrase(), int(req.GetLimit()))
	if err != nil {
		switch {
		case errors.Is(err, core.ErrEmptyPhrase),
			errors.Is(err, core.ErrNoSearchTerms),
			errors.Is(err, core.ErrTooManyRequests):
			return nil, grpcstatus.Error(codes.InvalidArgument, err.Error())
		default:
			return nil, grpcstatus.Error(codes.Internal, err.Error())
		}
	}

	reply := &searchpb.SearchReply{
		Comics: make([]*searchpb.Comic, 0, len(comics)),
		Total:  int64(len(comics)),
	}

	for _, comic := range comics {
		reply.Comics = append(reply.Comics, &searchpb.Comic{
			Id:  int64(comic.ID),
			Url: comic.URL,
		})
	}

	return reply, nil
}

