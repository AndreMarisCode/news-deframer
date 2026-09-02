package service

import (
	"context"

	infra "github.com/AndreMarisCode/news-deframer/gen/infra"
	"goa.design/clue/log"
)

type infrasrvc struct {
}

// NewInfra returns the infra service implementation.
func NewInfra() infra.Service {
	return &infrasrvc{}
}

func (s *infrasrvc) Ping(ctx context.Context) (res string, err error) {
	log.Printf(ctx, "infra.ping")
	return "pong", nil
}

func (s *infrasrvc) BuildInfo(ctx context.Context) (res string, err error) {
	log.Printf(ctx, "infra.build-info")
	return "github.com/AndreMarisCode/news-deframer", nil
}
