package app

import (
	"context"
	"net/http"
	"time"
)

var stopLimit = 10 * time.Second

// Serve listens on server.Addr until ctx is cancelled. Then it waits at most stopLimit for running requests.
func Serve(ctx context.Context, server *http.Server) error {
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	wait, cancel := context.WithTimeout(context.WithoutCancel(ctx), stopLimit)
	defer cancel()
	if err := server.Shutdown(wait); err != nil {
		_ = server.Close() // cancels the requests that are still running
		return err
	}
	return nil
}
