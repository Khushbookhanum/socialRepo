package service

import (
	"context"

	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/errors"
	"github.com/socialhooksocial/backend/pkg/log"
)

type HomeServiceImpl struct {
	HomeRepo HomeRepo
}

func NewHomeServiceImpl(HomeRepo HomeRepo) (*HomeServiceImpl, error) {
	return &HomeServiceImpl{
		HomeRepo: HomeRepo,
	}, nil
}

func (s *HomeServiceImpl) GetHome(ctx context.Context) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("core>service>home: get home started", reqID)

	errResp := s.HomeRepo.GetHome(ctx)
	if errResp != nil {
		log.Print(errResp)
	}

	log.Info("core>service>home: get home completed", reqID)
	return nil
}
