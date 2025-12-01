package service

import (
	"context"

	"github.com/socialhooksocial/backend/entity"
	"github.com/socialhooksocial/backend/pkg/errors"
)

type Service interface {
	CreateSession(ctx context.Context, session *entity.Session) (string, errors.Response)
	GetSession(ctx context.Context, token string) (*entity.Session, errors.Response)
	UpdateSession(ctx context.Context, token string, session *entity.Session) errors.Response
	DeleteSession(ctx context.Context, token string) errors.Response
}
