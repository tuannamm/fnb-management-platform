// Command admin runs deployment work. "admin migrate" updates the database as its owner.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"

	"fnb/server/migrations"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] != "migrate" {
		fmt.Fprintln(os.Stderr, "usage: admin migrate")
		os.Exit(2)
	}
	if err := migrate(context.Background()); err != nil {
		fmt.Fprintln(os.Stderr, "migrate:", err)
		os.Exit(1)
	}
	fmt.Println("database is up to date")
}

func migrate(ctx context.Context) error {
	owner, err := sql.Open("pgx", os.Getenv("DATABASE_OWNER_URL"))
	if err != nil {
		return err
	}
	defer owner.Close()
	if err := migrations.Up(ctx, owner); err != nil {
		return err
	}
	app, err := pgx.ParseConfig(os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	if app.User != "fnb_app" || app.Password == "" {
		return fmt.Errorf("DATABASE_URL must name the user fnb_app and its password")
	}
	// ALTER ROLE takes no parameters, so PostgreSQL quotes the password itself.
	var command string
	if err := owner.QueryRowContext(ctx, "SELECT format('ALTER ROLE fnb_app LOGIN PASSWORD %L', $1::text)", app.Password).Scan(&command); err != nil {
		return err
	}
	_, err = owner.ExecContext(ctx, command)
	return err
}
