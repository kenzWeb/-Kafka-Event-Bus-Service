package httpapi

import "time"

type PublishRequest struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Source     string         `json:"source"`
	Key        string         `json:"key"`
	Payload    map[string]any `json:"payload"`
	OccurredAt time.Time      `json:"occurred_at"`
}

type PublishResponse struct {
	Status string `json:"status"`
	ID     string `json:"id"`
}
