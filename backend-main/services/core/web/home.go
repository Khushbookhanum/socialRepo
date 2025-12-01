package web

import (
	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/log"

	"github.com/gin-gonic/gin"
)

func (h CoreHandlerRegistry) GetHomeHandler(c *gin.Context) {
	reqID, _ := socialhookContext.GetRequestIDFromContext(c.Request.Context())
	log.Info("core>web>home: home handler started", reqID)

	errResp := h.Options.HomeService.GetHome(c.Request.Context())
	if errResp != nil {
		log.Print(errResp)
	}

	log.Info("core>web>home: home handler completed", reqID)
}
