// Command server starts the API.
package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"fnb/server/internal/app"
	"fnb/server/internal/core/db"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	database, err := db.Open(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer database.Close()
	handler, err := app.New(database, app.NobodySignedIn{})
	if err != nil {
		return err
	}
	server := &http.Server{Addr: os.Getenv("LISTEN_ADDRESS"), Handler: handler, ReadHeaderTimeout: 10 * time.Second}
	slog.Info("server starts", "address", server.Addr)
	return app.Serve(ctx, server)
}
