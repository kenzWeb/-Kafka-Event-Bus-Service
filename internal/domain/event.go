package domain

import "time"

type Event struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	Source     string         `json:"source"`
	Key        string         `json:"key"`
	Payload    map[string]any `json:"payload"`
	OccurredAt time.Time      `json:"occurred_at"`
}

func (e Event) Valid() bool {
	return e.ID != "" && e.Type != "" && e.Source != ""
}
