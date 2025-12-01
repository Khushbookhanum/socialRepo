package main

import (
	"github.com/socialhooksocial/backend/pkg/casbin"
	"github.com/socialhooksocial/backend/pkg/db/cache"
	"github.com/socialhooksocial/backend/pkg/db/sqlx"
	grpcserver "github.com/socialhooksocial/backend/pkg/grpcServer"

	"github.com/spf13/viper"
	"google.golang.org/grpc"
)

var AuthConfig struct {
	GRPCServer grpcserver.GRPCServerConfig
	ClientConn grpc.ClientConn
	Cache      cache.Config
	DB         sqlx.DbConfig
	CasbinImpl casbin.CasbinImplConfig
}

func initConfig() error {
	viper.AddConfigPath(".")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.SetEnvPrefix("auth")
	err := viper.ReadInConfig()
	if err != nil {
		return err
	}
	viper.Unmarshal(&AuthConfig)
	// TODO: override the vault values
	return nil
}

func NewGRPCConfig() *grpcserver.GRPCServerConfig {
	return &AuthConfig.GRPCServer
}

func NewClientConn() *grpc.ClientConn {
	return &AuthConfig.ClientConn
}

func NewDBConfig() *sqlx.DbConfig {
	return &AuthConfig.DB
}

func NewCacheConfig() *cache.Config {
	return &AuthConfig.Cache
}
