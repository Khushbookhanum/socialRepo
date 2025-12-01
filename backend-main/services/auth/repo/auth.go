package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/socialhooksocial/backend/entity"
	authConstants "github.com/socialhooksocial/backend/entity/authconstants"
	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/errors"
	"github.com/socialhooksocial/backend/pkg/log"

	"github.com/go-redis/redis/v8"
)

const (
	TOKEN_PREFIX = `SOCIALHOOKS:`
)

type AuthRepoImpl struct {
	rdb *redis.Client
}

func NewAuthRepoImpl(rdb *redis.Client) (*AuthRepoImpl, error) {
	return &AuthRepoImpl{
		rdb: rdb,
	}, nil
}

func (r *AuthRepoImpl) CreateSession(ctx context.Context, token string, session *entity.Session) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>repo>auth: CreateSession started", reqID)

	encodedSession, err := json.Marshal(*session)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError("server down")
	}

	_, err = r.rdb.Set(ctx, TOKEN_PREFIX+token, encodedSession, time.Minute*time.Duration(session.TTL)).Result()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.COULD_NOT_CREATE_SESSION)
	}

	log.Info("auth>repo>auth: CreateSession completed", reqID)
	return nil
}

func (r *AuthRepoImpl) GetSession(ctx context.Context, token string) (*entity.Session, errors.Response) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>repo>auth: GetSession started", reqID)

	sessionByte, err := r.rdb.Get(ctx, TOKEN_PREFIX+token).Bytes()
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.COULD_NOT_GET_SESSION)
	}

	r.rdb.Expire(ctx, TOKEN_PREFIX+token, time.Minute*time.Duration(authConstants.SESSION_TTL))

	session := entity.Session{}

	err = json.Unmarshal(sessionByte, &session)
	if err != nil {
		log.Error(err.Error(), reqID)
		return nil, errors.ResponseInternalServerError(errors.COULD_NOT_GET_SESSION)
	}

	log.Info("auth>repo>auth: GetSession completed", reqID)
	return &session, nil
}

func (r *AuthRepoImpl) UpdateSession(ctx context.Context, token string, session *entity.Session) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>repo>auth: UpdateSession started", reqID)

	encodedSession, err := json.Marshal(*session)
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.COULD_NOT_GET_SESSION)
	}

	// store the session in top level key value
	_, err = r.rdb.Set(ctx, TOKEN_PREFIX+token, encodedSession, time.Minute*time.Duration(session.TTL)).Result()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.COULD_NOT_CREATE_SESSION)
	}

	log.Info("auth>repo>auth: UpdateSession completed", reqID)
	return nil
}

func (r *AuthRepoImpl) DeleteSession(ctx context.Context, token string) errors.Response {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>repo>auth: DeleteSession started", reqID)

	err := r.rdb.Del(ctx, TOKEN_PREFIX+token).Err()
	if err != nil {
		log.Error(err.Error(), reqID)
		return errors.ResponseInternalServerError(errors.DELETE_SESSION_ERR)
	}

	log.Info("auth>repo>auth: DeleteSession completed", reqID)
	return nil
}
