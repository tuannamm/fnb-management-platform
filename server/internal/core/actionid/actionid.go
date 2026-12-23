// Package actionid answers a repeated submission with its first result (T1-Q02.5, BR-462, BR-676).
package actionid

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// Result is the stored answer of an action.
type Result struct {
	Status int
	Body   []byte // JSON
}

// Run calls fn once for each identifier in the organization of tx. A repeat returns the first result.
// The same identifier with different content gives apierror.RepeatedID. When fn fails, nothing is stored.
func Run(ctx context.Context, tx pgx.Tx, organization, action uuid.UUID, content []byte, fn func() (Result, error)) (Result, error) {
	return fn() // stub
}
