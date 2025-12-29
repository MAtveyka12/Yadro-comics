package controllers

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	wordspb "yadro.com/course/proto/words"
)

func (h *Handler) Norm(ctx context.Context, req *wordspb.WordsRequest) (*wordspb.WordsReply, error) {
	if err := h.service.WordsService.ValidateRequest(req.Phrase); err != nil {
		return nil, status.Errorf(codes.ResourceExhausted, "invalid request: %s", err.Error())
	}

	words, err := h.service.WordsService.NormalizeWords(req.Phrase)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to normalize words: %s", err.Error())
	}

	return &wordspb.WordsReply{
		Words: words,
	}, nil
}

