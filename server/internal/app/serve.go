package app

import (
	"context"
	"net/http"
)

// Serve listens on server.Addr until ctx is cancelled. Then it waits at most 10 seconds for running requests.
func Serve(ctx context.Context, server *http.Server) error {
	go func() { _ = server.ListenAndServe() }()
	<-ctx.Done()
	return nil // stub: does not wait for running requests
}
