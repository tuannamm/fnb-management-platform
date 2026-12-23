package app

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestTC0_24_BR462_RunningRequestFinishesWhenTheServerStops(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithCancel(t.Context())
	defer stop()
	address, working, finish := make(chan string, 1), make(chan struct{}), make(chan struct{})
	server := &http.Server{
		Addr: "127.0.0.1:0",
		// The only way to learn the free port that the system chose.
		BaseContext: func(l net.Listener) context.Context { address <- l.Addr().String(); return context.Background() },
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			close(working)
			<-finish
			if r.Context().Err() != nil {
				w.WriteHeader(http.StatusInternalServerError)
			}
		}),
	}
	defer server.Close()
	served := make(chan error, 1)
	go func() { served <- Serve(ctx, server) }()

	var host string
	select {
	case host = <-address:
	case err := <-served:
		t.Fatalf("Serve ended at once: %v", err)
	}
	answer := make(chan error, 1)
	status := 0
	go func() {
		response, err := http.Get("http://" + host)
		if err == nil {
			status = response.StatusCode
			response.Body.Close()
		}
		answer <- err
	}()
	select {
	case <-working:
	case err := <-answer:
		t.Fatal(err)
	}

	stop()
	// Nothing signals that Serve keeps waiting, so a short limit has to do. A correct Serve never fails here.
	select {
	case err := <-served:
		t.Errorf("Serve returned %v while a request was running", err)
		served <- err
	case <-time.After(200 * time.Millisecond):
		if conn, err := net.Dial("tcp", host); err == nil {
			conn.Close()
			t.Error("the server still accepts connections after the stop")
		}
	}
	close(finish)
	if err := <-answer; err != nil || status != http.StatusOK {
		t.Errorf("running request: status %d, error %v, want 200", status, err)
	}
	if err := <-served; err != nil {
		t.Errorf("Serve = %v, want nil", err)
	}
}
