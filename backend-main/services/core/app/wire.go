//go:build wireinject
// +build wireinject

package main

import (
	"github.com/socialhooksocial/backend/internal/middleware"
	pb "github.com/socialhooksocial/backend/internal/rpc/auth"
	"github.com/socialhooksocial/backend/pkg/db/sqlx"
	grpcserver "github.com/socialhooksocial/backend/pkg/grpcServer"
	"github.com/socialhooksocial/backend/services/core/repo"
	"github.com/socialhooksocial/backend/services/core/service"
	"github.com/socialhooksocial/backend/services/core/web"

	"github.com/google/wire"
)

var CoreModuleSet = wire.NewSet(
	wire.FieldsOf(new(*CoreConfig), "server", "db", "grpcclient"),
	grpcserver.NewRPCImpl,
	grpcserver.NewgRPCClientImpl,

	sqlx.NewDBConn,

	wire.Struct(new(web.CoreHandlerRegistryOptions), "*"),
	web.NewCoreHandlerRegistry,

	middleware.NewMiddlewareImpl,
	wire.Bind(new(middleware.Middleware), new(*middleware.MiddlewareImpl)),

	repo.NewHomeRepoImpl,
	wire.Bind(new(service.HomeRepo), new(*repo.HomeRepoImp)),

	service.NewHomeServiceImpl,
	wire.Bind(new(service.HomeService), new(*service.HomeServiceImpl)),

	//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
)

func initServer(config *CoreConfig) (*web.CoreHandlerRegistry, error) {
	panic(wire.Build(CoreModuleSet))
}

var AuthgRPCClientModuleSet = wire.NewSet(
	wire.FieldsOf(new(*CoreConfig), "server", "db", "grpcclient"),
	grpcserver.NewRPCImpl,
	grpcserver.NewgRPCClientImpl,
)

func initgRPCClient(config *CoreConfig) pb.AuthClient {
	panic(wire.Build(AuthgRPCClientModuleSet))
}
