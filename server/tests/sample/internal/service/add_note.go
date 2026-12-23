package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/actionid"
	"fnb/server/internal/core/audit"
	"fnb/server/internal/core/crypto"
	"fnb/server/tests/sample/internal/store"
)

type NewNote struct {
	Title, Phone string
	Unit         access.Unit
}

// AddNote saves a note once for each action identifier. It returns the note and the status of the first answer.
func (s *Service) AddNote(ctx context.Context, actor access.Actor, action actionid.Action, input NewNote) (n Note, status int, err error) {
	if err := actor.Check("notes.edit", input.Unit); err != nil {
		return Note{}, 0, err
	}
	err = s.db.InOrganization(ctx, actor.OrganizationID, func(tx pgx.Tx) error {
		result, err := actionid.Run(ctx, tx, action, func() (actionid.Result, error) {
			return SaveNote(ctx, tx, s.keys, actor, input, audit.RecordChanged)
		})
		if err != nil {
			return err
		}
		status = result.Status
		n, err = s.read(ctx, tx, actor, result.RecordID)
		return err
	})
	return n, status, err
}

// SaveNote saves a note and its log entry in tx.
func SaveNote(ctx context.Context, tx pgx.Tx, keys *crypto.Keyring, actor access.Actor, input NewNote, event audit.Event) (actionid.Result, error) {
	id := uuid.Must(uuid.NewV7())
	phone, err := keys.Encrypt(phonePlace+id.String(), input.Phone)
	if err != nil {
		return actionid.Result{}, err
	}
	if err := store.New(tx).AddNote(ctx, store.AddNoteParams{
		ID: id, OrganizationID: actor.OrganizationID, UnitKind: string(input.Unit.Kind), UnitID: input.Unit.ID, Title: input.Title, PhoneEnc: phone, CreatedBy: actor.AccountID,
	}); err != nil {
		return actionid.Result{}, err
	}
	return actionid.Result{Status: http.StatusCreated, RecordID: id}, writeEntry(ctx, tx, actor, "notes.edit", input.Unit, id, event)
}
