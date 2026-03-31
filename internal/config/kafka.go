package config

type Kafka struct {
	Brokers         string `env:"KAFKA_BROKERS" env-default:"localhost:9092"`
	ClientID        string `env:"KAFKA_CLIENT_ID" env-default:"eventbus-service"`
	GroupID         string `env:"KAFKA_GROUP_ID" env-default:"eventbus-group"`
	IngressTopic    string `env:"KAFKA_INGRESS_TOPIC" env-default:"events.in"`
	EgressTopic     string `env:"KAFKA_EGRESS_TOPIC" env-default:"events.out"`
	MaxPollRecords  int32  `env:"KAFKA_MAX_POLL_RECORDS" env-default:"100"`
	ConsumerWorkers int    `env:"KAFKA_CONSUMER_WORKERS" env-default:"8"`
}
