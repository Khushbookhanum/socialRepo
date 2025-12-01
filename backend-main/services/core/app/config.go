package main

import (
	"github.com/socialhooksocial/backend/internal/middleware"
	"github.com/socialhooksocial/backend/pkg/db/sqlx"
	grpcserver "github.com/socialhooksocial/backend/pkg/grpcServer"
	"github.com/socialhooksocial/backend/pkg/server"

	"github.com/spf13/viper"
)

type CoreConfig struct {
	Server     *server.Config
	Middleware middleware.Middleware
	DB         *sqlx.DbConfig
	Grpcclient *grpcserver.GRPCClientConfig
}

var config CoreConfig

func initConfig() error {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.SetEnvPrefix("core")

	err := viper.ReadInConfig()
	if err != nil {
		return err
	}

	viper.Unmarshal(&config)
	return nil
}
