package controllers

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (h *Handler) Ping(ctx context.Context, req *emptypb.Empty) (*emptypb.Empty, error) {
	return &emptypb.Empty{}, nil
}

