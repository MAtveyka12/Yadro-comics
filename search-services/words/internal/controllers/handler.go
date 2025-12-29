package controllers

import (
	wordspb "yadro.com/course/proto/words"
	"yadro.com/course/words/internal/service"
)

type Handler struct {
	wordspb.UnimplementedWordsServer
	service service.Service
}

func NewHandler(service service.Service) *Handler {
	return &Handler{
		service: service,
	}
}

