// Package actionid answers a repeated submission with its first result (T1-Q02.5, BR-462, BR-676).
package actionid

import (
	"bytes"
	"context"
	"crypto/sha256"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/store"
)

// Result is the stored answer of an action.
type Result struct {
	Status int
	Body   []byte // JSON
}

// Run calls fn once for each identifier in the organization of tx. A repeat returns the first result.
// The same identifier with different content gives apierror.RepeatedID. When fn fails, nothing is stored.
func Run(ctx context.Context, tx pgx.Tx, organization, action uuid.UUID, content []byte, fn func() (Result, error)) (Result, error) {
	q, hash := store.New(tx), sha256.Sum256(content)
	// A second transaction with the same identifier waits here until the first one ends.
	claimed, err := q.ClaimAction(ctx, store.ClaimActionParams{ScopeID: organization, ActionID: action, ContentHash: hash[:]})
	if err != nil {
		return Result{}, err
	}
	if claimed == 0 {
		first, err := q.GetAction(ctx, store.GetActionParams{ScopeID: organization, ActionID: action})
		if err != nil {
			return Result{}, err
		}
		if !bytes.Equal(first.ContentHash, hash[:]) {
			return Result{}, apierror.RepeatedID
		}
		return Result{Status: int(first.Status.Int16), Body: first.Result}, nil
	}
	result, err := fn()
	if err != nil {
		return Result{}, err
	}
	return result, q.FinishAction(ctx, store.FinishActionParams{
		ScopeID: organization, ActionID: action, Status: pgtype.Int2{Int16: int16(result.Status), Valid: true}, Result: result.Body,
	})
}
