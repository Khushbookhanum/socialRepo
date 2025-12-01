package rpc

import (
	"context"
	"net/http"
	"strconv"

	"github.com/socialhooksocial/backend/entity"
	pb "github.com/socialhooksocial/backend/internal/rpc/auth"
	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/log"
	"github.com/socialhooksocial/backend/services/auth/service"

	"github.com/casbin/casbin/v2"
)

const (
	SUCCESS = "Success"
	ERROR   = "Error"
)

type RPCServerImpl struct {
	pb.AuthServer
	service  service.Service
	enforcer *casbin.Enforcer
}

func NewRPCServerImpl(svc *service.AuthServiceImpl, enforcer *casbin.Enforcer) (RPCServerImpl, error) {
	return RPCServerImpl{
		service:  svc,
		enforcer: enforcer,
	}, nil
}

func (rpcServer *RPCServerImpl) CreateSession(ctx context.Context, in *pb.CreateSessionRequest) (*pb.CreateSessionResponse, error) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>rpc>auth: CreateSession started", reqID)

	sessionRequest := entity.Session{
		UserID: int(in.UserId),
		Name:   in.Name,
		Role:   in.Role,
		TTL:    uint64(in.Ttl),
	}

	token, err := rpcServer.service.CreateSession(ctx, &sessionRequest)
	if err != nil {
		return &pb.CreateSessionResponse{
			Status:     "Error",
			StatusCode: http.StatusUnauthorized,
		}, nil
	}

	sessionResponse := pb.CreateSessionResponse{
		StatusCode: http.StatusOK,
		Status:     SUCCESS,
		Token:      token,
	}

	log.Info("auth>rpc>auth: CreateSession completed", reqID)
	return &sessionResponse, nil
}

func (rpcServer *RPCServerImpl) GetSession(ctx context.Context, in *pb.AuthGetSessionRequest) (*pb.AuthGetSessionResponse, error) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>rpc>auth: GetSession started", reqID)

	sessionData, err := rpcServer.service.GetSession(ctx, in.Token)
	if err != nil {
		return &pb.AuthGetSessionResponse{
			StatusCode: int64(err.StatusCode()),
			Status:     ERROR,
		}, nil
	}

	resp, aclErr := rpcServer.enforcer.Enforce(sessionData.Role, in.URI, in.Method)
	if aclErr != nil {
		log.Info("auth>rpc>auth.go: "+"authorization failed while user :"+strconv.Itoa(sessionData.UserID)+" with Role :"+sessionData.Role+" trying to access:"+in.URI+" with method: "+in.Method, reqID)
		return &pb.AuthGetSessionResponse{
			StatusCode: http.StatusOK,
			Status:     SUCCESS,
			Access:     false,
		}, nil
	}

	sessionResponse := pb.AuthGetSessionResponse{}

	if !resp {
		log.Info("auth>rpc>auth.go: "+"authorization failed while user :"+strconv.Itoa(sessionData.UserID)+" with Role :"+sessionData.Role+" trying to access:"+in.URI+" with method: "+in.Method, reqID)
		log.Info("auth>rpc>auth.go: unauthorized user", reqID)

		sessionResponse = pb.AuthGetSessionResponse{
			Name:       sessionData.Name,
			StatusCode: 200,
			Status:     "Success",
			Access:     false,
		}

		return &sessionResponse, nil
	}

	sessionResponse = pb.AuthGetSessionResponse{
		UserId:     int64(sessionData.UserID),
		Name:       sessionData.Name,
		StatusCode: http.StatusOK,
		Status:     SUCCESS,
		Ttl:        sessionData.TTL,
		Access:     true,
	}

	log.Info("auth>rpc>auth: GetSession completed", reqID)
	return &sessionResponse, nil
}

func (rpcServer *RPCServerImpl) UpdateSession(ctx context.Context, in *pb.CreateSessionRequest) (*pb.CreateSessionResponse, error) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>rpc>auth: update session started", reqID)

	sessionRequest := entity.Session{
		UserID: int(in.UserId),
		Name:   in.Name,
		Role:   in.Role,
		TTL:    uint64(in.Ttl),
	}

	token, err := socialhookContext.GetTokenFromContext(ctx)
	if err != nil {
		log.Error(err.Error(), reqID)
		return &pb.CreateSessionResponse{
			Status:     ERROR,
			StatusCode: http.StatusUnauthorized,
		}, nil
	}

	err = rpcServer.service.UpdateSession(ctx, token, &sessionRequest)
	if err != nil {
		log.Error(err.Error(), reqID)
		return &pb.CreateSessionResponse{
			Status:     ERROR,
			StatusCode: http.StatusUnauthorized,
		}, nil
	}

	sessionResponse := pb.CreateSessionResponse{
		Token:      token,
		StatusCode: http.StatusOK,
		Status:     SUCCESS,
	}

	log.Info("auth>rpc>auth: update session started", reqID)
	return &sessionResponse, nil
}

func (rpcServer *RPCServerImpl) DeleteSession(ctx context.Context, in *pb.DeleteSessionRequest) (*pb.DeleteSessionResponse, error) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(ctx)
	log.Info("auth>rpc>auth: delete session started", reqID)

	errResp := rpcServer.service.DeleteSession(ctx, in.Token)
	if errResp != nil {
		return &pb.DeleteSessionResponse{
			Status:     ERROR,
			StatusCode: http.StatusUnauthorized,
		}, nil
	}

	response := pb.DeleteSessionResponse{
		Status:     SUCCESS,
		StatusCode: http.StatusOK,
	}

	log.Info("auth>rpc>auth: delete session completed", reqID)
	return &response, nil
}
