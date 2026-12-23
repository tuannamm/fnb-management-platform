// Package sample is the pattern for every business module. It exists only for tests.
// This file is all that other packages may use. The layers are closed in internal.
package sample

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/actionid"
	"fnb/server/internal/core/audit"
	"fnb/server/internal/core/crypto"
	"fnb/server/internal/core/db"
	"fnb/server/tests/sample/internal/http"
	"fnb/server/tests/sample/internal/service"
)

// Register adds the routes of the module.
func Register(routes gin.IRoutes, database *db.DB, keys *crypto.Keyring) {
	http.Register(routes, service.New(database, keys))
}

// AddNote lets another module save a note in its own transaction. Tests pass an unknown event to make the log entry fail.
func AddNote(ctx context.Context, tx pgx.Tx, keys *crypto.Keyring, actor access.Actor, title, phone string, unit access.Unit, event audit.Event) (actionid.Result, error) {
	return service.SaveNote(ctx, tx, keys, actor, service.NewNote{Title: title, Phone: phone, Unit: unit}, event)
}
