package repo

import (
	"context"

	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/errors"
	"github.com/socialhooksocial/backend/pkg/log"
)

type HomeRepoImp struct {
}

func NewHomeRepoImpl() (*HomeRepoImp, error) {
	return &HomeRepoImp{}, nil
}

func (r *HomeRepoImp) GetHome(ctx context.Context) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("core>repo>home: get home started", reqID)

	log.Info("core>repo>home: get home completed", reqID)
	return nil
}
