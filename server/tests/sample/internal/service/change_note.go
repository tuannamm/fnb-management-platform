package service

import (
	"context"
	"net/http"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/actionid"
	"fnb/server/internal/core/audit"
	"fnb/server/tests/sample/internal/store"
)

func (s *Service) EditNote(ctx context.Context, actor access.Actor, action actionid.Action, id uuid.UUID, title string) (Note, int, error) {
	return s.change(ctx, actor, "notes.edit", action, id, func(q *store.Queries) error {
		return q.SetNoteTitle(ctx, store.SetNoteTitleParams{ID: id, Title: title})
	})
}

func (s *Service) ApproveNote(ctx context.Context, actor access.Actor, action actionid.Action, id uuid.UUID) (Note, int, error) {
	return s.change(ctx, actor, "notes.approve", action, id, func(q *store.Queries) error {
		return q.ApproveNote(ctx, id)
	})
}

// change checks the permission for the note, also for a repeat, then runs do once for each action identifier with its log entry.
func (s *Service) change(ctx context.Context, actor access.Actor, p access.Permission, action actionid.Action, id uuid.UUID, do func(*store.Queries) error) (n Note, status int, err error) {
	err = s.db.InOrganization(ctx, actor.OrganizationID, func(tx pgx.Tx) error {
		before, err := s.read(ctx, tx, actor, id)
		if err != nil {
			return err
		}
		if err := actor.Check(p, before.unit); err != nil {
			return err
		}
		result, err := actionid.Run(ctx, tx, action, func() (actionid.Result, error) {
			if err := do(store.New(tx)); err != nil {
				return actionid.Result{}, err
			}
			return actionid.Result{Status: http.StatusOK, RecordID: id}, writeEntry(ctx, tx, actor, p, before.unit, id, audit.RecordChanged)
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
