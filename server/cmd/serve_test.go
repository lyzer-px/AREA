package cmd

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/lyzer-px/AREA/server/config"
)

func TestServeAnswersThenStops(t *testing.T) {
	cfg = &config.Config{Version: "test"}
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- serve(ctx, http.NotFoundHandler()) }()

	var err error
	for range 50 {
		var resp *http.Response
		if resp, err = http.Get("http://localhost:8080/"); err == nil {
			_ = resp.Body.Close()
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err != nil {
		t.Fatalf("serve does not answer on :8080: %v", err)
	}

	stop() // what SIGTERM does through signal.NotifyContext
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("serve() = %v, want nil", err)
		}
	case <-time.After(shutdownTimeout):
		t.Fatal("serve did not stop within the shutdown timeout")
	}
}
