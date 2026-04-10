package kafka

import "github.com/twmb/franz-go/pkg/kgo"

type Bus struct {
	client *kgo.Client
	max    int32
}

func (b *Bus) Close() {
	b.client.Close()
}
