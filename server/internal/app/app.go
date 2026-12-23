// Package app connects modules, routes and settings.
package app

import (
	"context"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"

	"fnb/server/internal/app/api"
	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/db"
)

const Prefix = "/api/v1"

// New builds the server with every module.
func New(database *db.DB, actors access.ActorReader) (http.Handler, error) {
	spec, err := api.GetSwagger()
	if err != nil {
		return nil, err
	}
	return NewEngine(spec, database, actors, func(r *gin.Engine) {
		api.RegisterHandlersWithOptions(r, handlers{database}, api.GinServerOptions{BaseURL: Prefix})
	})
}

// NewEngine puts the shared checks in front of the routes that register adds.
func NewEngine(spec *openapi3.T, database *db.DB, actors access.ActorReader, register func(*gin.Engine)) (*gin.Engine, error) {
	table, err := access.FromSpec(spec, Prefix)
	if err != nil {
		return nil, err
	}
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.ContextWithFallback = true // a gin context ends when its request ends
	r.Use(requestID, recovery, access.Guard(table, actors, logRefusal(database)))
	r.NoRoute(func(c *gin.Context) { apierror.Write(c, apierror.NotFound) })
	register(r)
	return r, access.CheckRoutes(r.Routes(), table)
}

// NobodySignedIn refuses every route that is not public. Part 1a replaces it with sessions.
type NobodySignedIn struct{}

func (NobodySignedIn) Actor(context.Context, *gin.Context) (access.Actor, error) {
	return access.Actor{}, apierror.SignedOut
}
