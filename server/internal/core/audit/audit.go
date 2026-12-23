// Package audit writes log entries in the same transaction as the change they describe (T1-Q02.4).
package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/store"
)

type Event string

// The fixed event list (BR-615). Each module adds its events here.
const (
	RequestRefused Event = "request_refused"
	RecordChanged  Event = "record_changed"
)

var events = map[Event]bool{RequestRefused: true, RecordChanged: true}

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
	Permission     string
	Event          Event
	ObjectType     string
	ObjectID       uuid.UUID
	Result         Result
	Reason         string
	Old, New       map[string]any
	RequestID      string
}

// Write adds the entry to tx. With the gin context as ctx it adds the request code itself.
// The caller must return the error so that the change is undone as well.
func Write(ctx context.Context, tx pgx.Tx, e Entry) error {
	if !events[e.Event] {
		return fmt.Errorf("audit: event %q is not in the list", e.Event)
	}
	if e.RequestID == "" {
		e.RequestID, _ = ctx.Value(apierror.RequestIDKey).(string)
	}
	before, err := values(e.Old)
	if err != nil {
		return err
	}
	after, err := values(e.New)
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	return store.New(tx).AddLogEntry(ctx, store.AddLogEntryParams{
		ID: id, OrganizationID: optional(e.OrganizationID), ActorAccountID: optional(e.ActorID), ActorRole: e.ActorRole, Scope: e.Scope,
		Permission: e.Permission, Event: string(e.Event), ObjectType: e.ObjectType, ObjectID: optional(e.ObjectID), Result: string(e.Result),
		Reason: e.Reason, OldValues: before, NewValues: after, RequestID: e.RequestID,
	})
}

func optional(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil} }

func values(v map[string]any) ([]byte, error) {
	if v == nil {
		return nil, nil
	}
	return json.Marshal(v)
}
