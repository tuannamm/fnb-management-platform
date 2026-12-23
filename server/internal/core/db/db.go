// Package db opens the database and states the organization of every transaction (T1-Q02.1).
package db

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoOrganization is returned when a transaction does not name an organization.
var ErrNoOrganization = errors.New("db: no organization stated")

type DB struct{ pool *pgxpool.Pool }

// Open connects as the application account, which owns no table and cannot bypass row-level security.
func Open(ctx context.Context, url string) (*DB, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	return &DB{pool: pool}, nil
}

func (d *DB) Close()                         { d.pool.Close() }
func (d *DB) Ping(ctx context.Context) error { return d.pool.Ping(ctx) }

// InOrganization runs fn in one transaction that sees and writes only rows of this organization.
func (d *DB) InOrganization(ctx context.Context, organization uuid.UUID, fn func(tx pgx.Tx) error) error {
	if organization == uuid.Nil {
		return ErrNoOrganization
	}
	return pgx.BeginFunc(ctx, d.pool, func(tx pgx.Tx) error {
		// "true" limits the setting to this transaction, so a reused connection keeps nothing.
		if _, err := tx.Exec(ctx, "SELECT set_config('app.organization_id', $1, true)", organization.String()); err != nil {
			return err
		}
		return fn(tx)
	})
}
