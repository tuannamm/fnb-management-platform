// Package service holds the business rules: who may do what, in which transaction, with which log entry.
// It knows nothing about requests and answers.
package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/audit"
	"fnb/server/internal/core/crypto"
	"fnb/server/internal/core/db"
)

type Service struct {
	db   *db.DB
	keys *crypto.Keyring
}

func New(database *db.DB, keys *crypto.Keyring) *Service { return &Service{database, keys} }

// writeEntry logs a change of a note in the same transaction.
func writeEntry(ctx context.Context, tx pgx.Tx, actor access.Actor, p access.Permission, unit access.Unit, id uuid.UUID, event audit.Event) error {
	grant, _ := actor.Using(p, unit)
	return audit.Write(ctx, tx, audit.Entry{
		OrganizationID: actor.OrganizationID, ActorID: actor.AccountID, ActorRole: grant.Role, Scope: grant.Scope.String(), Permission: string(p),
		Event: event, ObjectType: "note", ObjectID: id, Result: audit.Allowed,
	})
}
