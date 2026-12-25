package http

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

/*
How long a small server waits for a request's headers and for its last
requests when it stops.
*/
const (
	standaloneHeaders = 10 * time.Second
	standaloneDrain   = 10 * time.Second
)

/*
ServeStandalone serves one handler until the process is told to stop. It
is for a small program that is not the application: no middleware, no
certificates, plain HTTP behind whatever is in front of it.
*/
func ServeStandalone(ctx context.Context, address string, h Handler) error {
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	server := &http.Server{Addr: address, Handler: h, ReadHeaderTimeout: standaloneHeaders}
	failed := make(chan error, 1)

	go func() { failed <- server.ListenAndServe() }()

	select {
	case err := <-failed:
		return fmt.Errorf("serve on %s: %w", address, err)
	case <-ctx.Done():
	}

	last, cancel := context.WithTimeout(context.WithoutCancel(ctx), standaloneDrain)
	defer cancel()

	if err := server.Shutdown(last); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("stop serving on %s: %w", address, err)
	}

	return nil
}
