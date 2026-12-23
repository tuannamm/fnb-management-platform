// Package actionid answers a repeated submission with its first result (T1-Q02.5, BR-462, BR-676).
package actionid

import (
	"bytes"
	"context"
	"crypto/sha256"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/store"
)

// Action is one press of a button. The client keeps ID when it sends the action again.
type Action struct {
	ID             uuid.UUID
	OrganizationID uuid.UUID
	AccountID      uuid.UUID
	Operation      string // method and full path, such as "POST /api/v1/notes/<id>/approve"
	Content        []byte
}

// Result names the record of the first answer. It holds no content, so a repeat is read again with the current rights
// and no personal value is stored here (BR-427).
type Result struct {
	Status   int
	RecordID uuid.UUID
}

// Run calls fn once for each identifier in the organization. A repeat returns the first result.
// The same identifier from another person, for another operation or with other content gives apierror.RepeatedID.
// When fn fails, nothing is stored. The caller checks the permission before Run, also for a repeat.
func Run(ctx context.Context, tx pgx.Tx, a Action, fn func() (Result, error)) (Result, error) {
	// shortcut: a plain hash lets somebody with a copy of the database guess short contents such as a phone number,
	// use a keyed hash before part 1a sends personal values
	hash := sha256.Sum256(slices.Concat(a.AccountID[:], []byte(a.Operation+"\x00"), a.Content))
	q := store.New(tx)
	// A second transaction with the same identifier waits here until the first one ends.
	claimed, err := q.ClaimAction(ctx, store.ClaimActionParams{ScopeID: a.OrganizationID, ActionID: a.ID, ContentHash: hash[:]})
	if err != nil {
		return Result{}, err
	}
	if claimed == 0 {
		first, err := q.GetAction(ctx, store.GetActionParams{ScopeID: a.OrganizationID, ActionID: a.ID})
		if err != nil {
			return Result{}, err
		}
		if !bytes.Equal(first.ContentHash, hash[:]) {
			return Result{}, apierror.RepeatedID
		}
		return Result{Status: int(first.Status.Int16), RecordID: first.RecordID.UUID}, nil
	}
	result, err := fn()
	if err != nil {
		return Result{}, err
	}
	return result, q.FinishAction(ctx, store.FinishActionParams{
		ScopeID: a.OrganizationID, ActionID: a.ID, Status: pgtype.Int2{Int16: int16(result.Status), Valid: true}, RecordID: uuid.NullUUID{UUID: result.RecordID, Valid: true},
	})
}
