package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"fnb/server/internal/core/access"
	"fnb/server/internal/core/apierror"
	"fnb/server/internal/core/mask"
	"fnb/server/tests/sample/internal/store"
)

// Note is a note as this actor may see it. Phone is masked unless the actor holds notes.phone.
type Note struct {
	ID    uuid.UUID
	Title string
	Phone string
	unit  access.Unit
}

// phonePlace names the encrypted field, so that a value copied to another record cannot be read.
const phonePlace = "sample.notes.phone/"

// ListNotes returns only notes of the units in which the actor may view.
func (s *Service) ListNotes(ctx context.Context, actor access.Actor) ([]Note, error) {
	var filter store.ListNotesParams
	for _, u := range actor.Scopes("notes.view") {
		filter.WholeOrganization = filter.WholeOrganization || u.Kind == access.Organization
		filter.Units = append(filter.Units, u.ID)
	}
	var notes []Note
	err := s.db.InOrganization(ctx, actor.OrganizationID, func(tx pgx.Tx) error {
		rows, err := store.New(tx).ListNotes(ctx, filter)
		if err != nil {
			return err
		}
		for _, row := range rows {
			n, err := s.show(actor, row)
			if err != nil {
				return err
			}
			notes = append(notes, n)
		}
		return nil
	})
	return notes, err
}

func (s *Service) GetNote(ctx context.Context, actor access.Actor, id uuid.UUID) (n Note, err error) {
	err = s.db.InOrganization(ctx, actor.OrganizationID, func(tx pgx.Tx) error {
		found, err := s.read(ctx, tx, actor, id)
		if err != nil {
			return err
		}
		if err := actor.Check("notes.view", found.unit); err != nil {
			return err
		}
		n = found
		return nil
	})
	return n, err
}

// read does not check a permission. The caller does.
func (s *Service) read(ctx context.Context, tx pgx.Tx, actor access.Actor, id uuid.UUID) (Note, error) {
	row, err := store.New(tx).GetNote(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Note{}, apierror.NotFound
	}
	if err != nil {
		return Note{}, err
	}
	return s.show(actor, row)
}

func (s *Service) show(actor access.Actor, row store.SampleNote) (Note, error) {
	n := Note{ID: row.ID, Title: row.Title, unit: access.Unit{Kind: access.Kind(row.UnitKind), ID: row.UnitID}}
	if row.PhoneEnc == nil {
		return n, nil
	}
	phone, err := s.keys.Decrypt(phonePlace+n.ID.String(), row.PhoneEnc)
	if err != nil {
		return n, err
	}
	if actor.Check("notes.phone", n.unit) != nil {
		phone = mask.Phone(phone)
	}
	n.Phone = phone
	return n, nil
}
