package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"kafka-event-bus/internal/config"
	"kafka-event-bus/internal/di"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}
	c, err := di.Build(cfg)
	if err != nil {
		panic(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 2)
	go func() {
		c.Logger.Info("http server started", "addr", cfg.HTTPAddr)
		err := c.Server.ListenAndServe()
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	go func() { errCh <- c.Consumer.Run(ctx) }()
	select {
	case <-ctx.Done():
	case err = <-errCh:
		if err != nil {
			c.Logger.Error("runtime error", "error", err)
		}
		stop()
	}
	sdCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = c.Shutdown(sdCtx); err != nil {
		c.Logger.Error("shutdown failed", "error", err)
	}
}
