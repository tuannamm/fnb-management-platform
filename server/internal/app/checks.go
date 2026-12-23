package app

import (
	"context"
	"log/slog"
	"runtime/debug"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/audit"
	"fnb/server/internal/core/db"
)

// The checks that run around every request, in the order of NewEngine. The permission check itself is access.Guard.

func logRefusal(database *db.DB) func(context.Context, access.Refusal) {
	return func(ctx context.Context, refusal access.Refusal) {
		var roles, scopes []string
		for _, g := range refusal.Actor.Grants {
			roles, scopes = append(roles, g.Role), append(scopes, g.Scope.String())
		}
		// The entry is written even when the client has gone, but a busy database must not hold the answer for long.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		err := database.InOrganization(ctx, refusal.Actor.OrganizationID, func(tx pgx.Tx) error {
			return audit.Write(ctx, tx, audit.Entry{
				OrganizationID: refusal.Actor.OrganizationID, ActorID: refusal.Actor.AccountID, ActorRole: strings.Join(roles, ","), Scope: strings.Join(scopes, ","),
				ObjectID: refusal.ObjectID, Permission: string(refusal.Permission), Event: audit.RequestRefused, Result: audit.Refused, Reason: refusal.Reason, RequestID: refusal.RequestID,
			})
		})
		if err != nil {
			slog.ErrorContext(ctx, "refusal not logged", "request_id", refusal.RequestID, apierror.Cause(err))
		}
	}
}

func requestID(c *gin.Context) {
	id := uuid.Must(uuid.NewV7()).String()
	c.Set(apierror.RequestIDKey, id)
	c.Header("X-Request-Id", id)
}

// recovery answers system_error after a panic. gin's own version prints request headers.
func recovery(c *gin.Context) {
	defer func() {
		if cause := recover(); cause != nil {
			slog.ErrorContext(c.Request.Context(), "panic", "request_id", c.GetString(apierror.RequestIDKey), apierror.Cause(cause), "stack", string(debug.Stack()))
			if c.Writer.Written() {
				c.Abort()
				return
			}
			apierror.Write(c, apierror.System)
		}
	}()
	c.Next()
}
