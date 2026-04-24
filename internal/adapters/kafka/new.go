package kafka

import (
	"strings"

	"github.com/twmb/franz-go/pkg/kgo"

	"kafka-event-bus/internal/config"
)

func NewBus(cfg config.Kafka) (*Bus, error) {
	opts := []kgo.Opt{
		kgo.SeedBrokers(split(cfg.Brokers)...),
		kgo.ClientID(cfg.ClientID),
		kgo.AllowAutoTopicCreation(),
		kgo.ConsumerGroup(cfg.GroupID),
		kgo.ConsumeTopics(cfg.IngressTopic),
	}
	cl, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, err
	}
	return &Bus{client: cl, max: cfg.MaxPollRecords}, nil
}

func split(in string) []string {
	parts := strings.Split(in, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		v := strings.TrimSpace(p)
		if v != "" {
			out = append(out, v)
		}
	}
	return out
}
