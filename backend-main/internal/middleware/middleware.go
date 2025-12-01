package middleware

import (
	"context"
	"net/http"
	"strings"

	authApimodel "github.com/socialhooksocial/backend/apimodel/auth"
	pb "github.com/socialhooksocial/backend/internal/rpc/auth"
	socialhookContext "github.com/socialhooksocial/backend/pkg/context"
	"github.com/socialhooksocial/backend/pkg/errors"
	"github.com/socialhooksocial/backend/pkg/log"
	httpUtils "github.com/socialhooksocial/backend/pkg/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type Middleware interface {
	Cors() gin.HandlerFunc
	Access() gin.HandlerFunc
}

type MiddlewareImpl struct {
	ac pb.AuthClient
}

func NewMiddlewareImpl(ac pb.AuthClient) (*MiddlewareImpl, error) {
	return &MiddlewareImpl{
		ac: ac,
	}, nil
}

func (m *MiddlewareImpl) Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, token")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	}
}

func (m *MiddlewareImpl) Access() gin.HandlerFunc {
	return func(c *gin.Context) {
		log.Info("internal>middleware: access middleware started", EMPTY_STRING)

		var reqID string

		c.Writer.Header().Set("Content-Type", "application/json")
		ctx := c.Request.Context()

		reqID = c.Request.Header.Get(socialhookContext.REQUEST_ID)

		if reqID == EMPTY_STRING {
			// generate request ID
			reqID = uuid.New().String()
			ctx = context.WithValue(ctx, socialhookContext.ContextKey(socialhookContext.REQUEST_ID), reqID)
			c.Writer.Header().Add(socialhookContext.REQUEST_ID, reqID)
			// send the request ID in response header
		} else {
			ctx = context.WithValue(c, socialhookContext.ContextKey(socialhookContext.REQUEST_ID), reqID)
			c.Writer.Header().Add(socialhookContext.REQUEST_ID, reqID)
		}

		token := c.Request.Header.Get(socialhookContext.TOKEN)
		if len(token) == 0 {
			log.Error("token not found in request", reqID)
			httpUtils.ErrorResponse(c, errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_USER), nil)
			c.Abort()
			return
		}

		var header metadata.MD
		c.Request.URL.Path = strings.TrimSuffix(c.Request.URL.Path, "/") //this is to remove '/' at URL end

		respGRPC, err := m.ac.GetSession(c, &pb.AuthGetSessionRequest{Token: token, URI: c.Request.URL.Path, Method: c.Request.Method}, grpc.Header(&header))
		if err != nil {
			log.Error(err.Error(), reqID)
		}

		if respGRPC.StatusCode != http.StatusOK {
			log.Error("response code is not 200 for get session api response", reqID)

			err := errors.ResponseUnauthorizedError(errors.UNAUTHORIZED_USER)
			httpUtils.ErrorResponse(c, err, nil)
			c.Abort()
			return
		}

		// if !respGRPC.Access {
		// 	log.Error("autherization failed while "+respGRPC.Roles+" trying to access:"+c.Request.URL.Path+" with method: "+c.Request.Method, reqId)
		// 	log.Error("unauthorized user", reqID)
		// 	err := errors.ResponseUnauthorizedError(errors.MSG_ACCESS_DENIED)
		// 	httpUtils.ErrorResponse(c, err, nil)
		// 	c.Abort()
		// 	return
		// }

		session := authApimodel.Session{
			UserID: int(respGRPC.UserId),
			Name:   respGRPC.Name,
			Roles:  respGRPC.Role,
			TTL:    respGRPC.Ttl,
		}

		ctxWithAuthData := context.WithValue(ctx, socialhookContext.ContextKey(socialhookContext.TOKEN), token)
		ctxWithAuthData = context.WithValue(ctxWithAuthData, socialhookContext.ContextKey(socialhookContext.SESSION_DATA), session)

		c.Request = c.Request.WithContext(ctxWithAuthData)
		// serve the request to the next handler
		c.Next()
	}
}
