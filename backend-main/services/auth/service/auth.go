package service

import (
	"context"

	"github.com/socialhooksocial/backend/entity"
	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/errors"
	"github.com/socialhooksocial/backend/pkg/log"

	"github.com/google/uuid"
)

type AuthServiceImpl struct {
	Repo Repo
}

func NewAuthServiceImpl(repo Repo) (*AuthServiceImpl, error) {
	return &AuthServiceImpl{
		Repo: repo,
	}, nil
}

func (s *AuthServiceImpl) CreateSession(ctx context.Context, session *entity.Session) (string, errors.Response) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>service>auth: CreateSession started", reqID)

	token := uuid.New().String() + uuid.New().String()

	errResp := s.Repo.CreateSession(ctx, token, session)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return "", errResp
	}

	log.Info("auth>service>auth: CreateSession completed", reqID)
	return token, nil
}

func (s *AuthServiceImpl) GetSession(ctx context.Context, token string) (*entity.Session, errors.Response) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>service>auth: GetSessionstarted", reqID)

	session, errResp := s.Repo.GetSession(ctx, token)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return nil, errResp
	}

	log.Info("auth>service>auth: GetSessioncompleted", reqID)
	return session, nil
}

func (s *AuthServiceImpl) UpdateSession(ctx context.Context, token string, session *entity.Session) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>service>auth: UpdateSession started", reqID)

	errResp := s.Repo.UpdateSession(ctx, token, session)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("auth>service>auth: UpdateSession completed", reqID)
	return nil
}

func (s *AuthServiceImpl) DeleteSession(ctx context.Context, token string) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>service>auth: DeleteSession started", reqID)

	errResp := s.Repo.DeleteSession(ctx, token)
	if errResp != nil {
		log.Error(errResp.Error(), reqID)
		return errResp
	}

	log.Info("auth>service>auth: DeleteSession completed", reqID)
	return nil
}
