package app

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

// Not parallel: it shortens the limit for the whole package.
func TestTC0_24_BR462_StoppingCancelsARequestThatNeverFinishes(t *testing.T) {
	defer func(before time.Duration) { stopLimit = before }(stopLimit)
	stopLimit = 50 * time.Millisecond
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	address, working, cancelled := make(chan string, 1), make(chan struct{}), make(chan struct{})
	server := &http.Server{
		Addr:        "127.0.0.1:0",
		BaseContext: func(l net.Listener) context.Context { address <- l.Addr().String(); return context.Background() },
		Handler: http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
			close(working)
			<-r.Context().Done() // like a query that runs until its request is cancelled
			close(cancelled)
		}),
	}
	defer server.Close()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, server) }()
	go func() {
		if answer, err := http.Get("http://" + <-address); err == nil {
			_ = answer.Body.Close()
		}
	}()
	<-working
	stop()
	if err := <-served; err == nil {
		t.Error("Serve reports nothing although it cut a request")
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Error("the request still runs after Serve has returned")
	}
}
