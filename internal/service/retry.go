package service

import (
	"context"
	"time"
)

type Retry struct {
	Attempts int
	Backoff  time.Duration
	sleep    func(time.Duration)
}

func NewRetry(attempts int, backoff time.Duration, sleep func(time.Duration)) Retry {
	if attempts < 1 {
		attempts = 1
	}
	if sleep == nil {
		sleep = time.Sleep
	}
	return Retry{Attempts: attempts, Backoff: backoff, sleep: sleep}
}

func (r Retry) Do(ctx context.Context, fn func(context.Context) error) error {
	var err error
	for i := 0; i < r.Attempts; i++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		err = fn(ctx)
		if err == nil {
			return nil
		}
		if i < r.Attempts-1 && r.Backoff > 0 {
			r.sleep(r.Backoff)
		}
	}
	return err
}
