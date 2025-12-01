//go:build wireinject
// +build wireinject

package main

import (
	"github.com/socialhooksocial/backend/internal/rpc/auth"
	"github.com/socialhooksocial/backend/pkg/casbin"
	"github.com/socialhooksocial/backend/pkg/db/cache"
	"github.com/socialhooksocial/backend/pkg/db/sqlx"
	grpcserver "github.com/socialhooksocial/backend/pkg/grpcServer"
	"github.com/socialhooksocial/backend/services/auth/repo"
	"github.com/socialhooksocial/backend/services/auth/rpc"
	"github.com/socialhooksocial/backend/services/auth/service"

	"github.com/google/wire"
	"google.golang.org/grpc"
)

var AuthModuleSet = wire.NewSet(
	NewGRPCConfig,
	NewClientConn,

	NewCacheConfig,
	cache.NewRedisInstance,

	casbin.InitCasbin,

	NewDBConfig,
	sqlx.NewDBConn,

	repo.NewAuthRepoImpl,
	wire.Bind(new(service.Repo), new(*repo.AuthRepoImpl)),

	service.NewAuthServiceImpl,
	wire.Bind(new(service.Service), new(*service.AuthServiceImpl)),

	rpc.NewRPCServerImpl,
	grpcserver.NewGRPCServerImpl,

	auth.NewAuthClient,
	wire.Bind(new(grpc.ClientConnInterface), new(*grpc.ClientConn)),

	wire.Bind(new(grpcserver.GRPCServer), new(*grpcserver.GRPCServerImpl)),
)

func initGRPCServer() (grpcserver.GRPCServer, error) {
	panic(wire.Build(AuthModuleSet))
}
