package di

import (
	"context"
	"log/slog"
	"net/http"

	"kafka-event-bus/internal/service"
)

type Container struct {
	Logger   *slog.Logger
	Server   *http.Server
	Consumer *service.ConsumerRunner
	Shutdown func(context.Context) error
}
