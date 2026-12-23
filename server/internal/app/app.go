// Package app connects modules, routes and settings.
package app

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/app/api"
	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/audit"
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
	r.Use(requestID, gin.CustomRecovery(func(c *gin.Context, cause any) {
		slog.ErrorContext(c.Request.Context(), "panic", "request_id", c.GetString(apierror.RequestIDKey), "cause", cause)
		apierror.Write(c, apierror.System)
	}))
	r.Use(access.Guard(table, actors, logRefusal(database)))
	r.NoRoute(func(c *gin.Context) { apierror.Write(c, apierror.NotFound) })
	register(r)
	return r, access.CheckRoutes(r.Routes(), table)
}

func logRefusal(database *db.DB) func(context.Context, access.Refusal) {
	return func(ctx context.Context, refusal access.Refusal) {
		roles := make([]string, len(refusal.Actor.Grants))
		for i, g := range refusal.Actor.Grants {
			roles[i] = g.Role
		}
		ctx = context.WithoutCancel(ctx) // the entry is written even when the client has gone
		err := database.InOrganization(ctx, refusal.Actor.OrganizationID, func(tx pgx.Tx) error {
			return audit.Write(ctx, tx, audit.Entry{
				OrganizationID: refusal.Actor.OrganizationID, ActorID: refusal.Actor.AccountID, ActorRole: strings.Join(roles, ","),
				Permission: string(refusal.Permission), Event: audit.RequestRefused, Result: audit.Refused, Reason: refusal.Reason, RequestID: refusal.RequestID,
			})
		})
		if err != nil {
			slog.ErrorContext(ctx, "refusal not logged", "request_id", refusal.RequestID, "error", err)
		}
	}
}

func requestID(c *gin.Context) {
	id := uuid.Must(uuid.NewV7()).String()
	c.Set(apierror.RequestIDKey, id)
	c.Header("X-Request-Id", id)
}

// NobodySignedIn refuses every route that is not public. Part 1a replaces it with sessions.
type NobodySignedIn struct{}

func (NobodySignedIn) Actor(context.Context, *gin.Context) (access.Actor, error) {
	return access.Actor{}, apierror.SignedOut
}

type handlers struct{ db *db.DB }

func (h handlers) GetHealth(c *gin.Context) {
	if err := h.db.Ping(c.Request.Context()); err != nil {
		apierror.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, api.Health{Status: "ok", Time: time.Now().UTC()})
}
