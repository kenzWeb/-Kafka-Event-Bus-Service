package di

import (
	"context"
	"net/http"

	kafkaad "kafka-event-bus/internal/adapters/kafka"
	redisad "kafka-event-bus/internal/adapters/redis"
	"kafka-event-bus/internal/config"
	"kafka-event-bus/internal/observability"
	"kafka-event-bus/internal/service"
	"kafka-event-bus/internal/transport/httpapi"
)

func Build(cfg config.Config) (*Container, error) {
	logger := observability.NewLogger(cfg.AppEnv)
	bus, err := kafkaad.NewBus(cfg.Kafka)
	if err != nil {
		return nil, err
	}
	store := redisad.NewStore(cfg.Redis)
	retry := service.NewRetry(cfg.Publish.Retries, cfg.Publish.Backoff, nil)
	ingress := service.NewIngressPublisher(bus, cfg.Kafka.IngressTopic, retry, logger)
	processor := service.NewRouterProcessor(store, bus, cfg.RouteMap(), cfg.Kafka.EgressTopic, cfg.Redis.DedupTTL, retry, logger)
	runner := service.NewConsumerRunner(bus, processor, cfg.Kafka.ConsumerWorkers, logger)
	h := httpapi.NewHandler(ingress)
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.NewMux(h)}
	shutdown := func(ctx context.Context) error {
		hErr := srv.Shutdown(ctx)
		rErr := store.Close()
		bus.Close()
		if hErr != nil {
			return hErr
		}
		return rErr
	}
	return &Container{Logger: logger, Server: srv, Consumer: runner, Shutdown: shutdown}, nil
}
