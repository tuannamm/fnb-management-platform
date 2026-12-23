// Package audit writes log entries in the same transaction as the change they describe (T1-Q02.4).
package audit

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Event string

// The fixed event list (BR-615). Each module adds its events here.
const (
	RequestRefused Event = "request_refused"
	RecordChanged  Event = "record_changed"
)

type Result string

const (
	Allowed Result = "allowed"
	Refused Result = "refused"
	Failed  Result = "failed"
)

// Entry must hold masked values only (BR-617).
type Entry struct {
	OrganizationID uuid.UUID
	ActorID        uuid.UUID
	ActorRole      string
	Scope          string
	Event          Event
	ObjectType     string
	ObjectID       uuid.UUID
	Result         Result
	Reason         string
	Old, New       map[string]any
	RequestID      string
}

// Write adds the entry to tx. The caller must return the error so that the change is undone as well.
func Write(ctx context.Context, tx pgx.Tx, e Entry) error {
	return nil // stub
}
