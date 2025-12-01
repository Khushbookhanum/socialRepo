package web

import (
	"github.com/socialhooksocial/backend/internal/middleware"
	"github.com/socialhooksocial/backend/pkg/log"
	"github.com/socialhooksocial/backend/pkg/server"
	coreService "github.com/socialhooksocial/backend/services/core/service"

	"github.com/gin-gonic/gin"
)

type CoreHandlerRegistryOptions struct {
	Config      *server.Config
	HomeService coreService.HomeService
	Middleware  middleware.Middleware
}

type CoreHandlerRegistry struct {
	Options CoreHandlerRegistryOptions
}

func NewCoreHandlerRegistry(options CoreHandlerRegistryOptions) *CoreHandlerRegistry {
	return &CoreHandlerRegistry{
		Options: options,
	}
}

func (h *CoreHandlerRegistry) StartServer() error {

	router, err := h.registerRoutes()
	if err != nil {
		log.Print(err)
	}

	log.Info("Server Started Successfully", "")
	router.Run(h.Options.Config.Port)
	return nil
}

func (h CoreHandlerRegistry) registerRoutes() (*gin.Engine, error) {

	router := gin.Default()
	router.Use(h.Options.Middleware.Cors())

	coreRouter := router.Group("/socialhook-core")
	coreRouter.POST("/home", h.GetHomeHandler)

	coreRouter.Use(h.Options.Middleware.Access())

	//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

	return router, nil
}
