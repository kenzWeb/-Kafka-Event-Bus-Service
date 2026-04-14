package service

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"
)

func TestRetryWithBackoff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		start := time.Now()
		tries := 0
		r := NewRetry(3, 200*time.Millisecond, nil)
		err := r.Do(context.Background(), func(context.Context) error {
			tries++
			if tries < 3 {
				return errors.New("boom")
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if tries != 3 {
			t.Fatalf("tries=%d", tries)
		}
		if got := time.Since(start); got != 400*time.Millisecond {
			t.Fatalf("elapsed=%v", got)
		}
	})
}

func TestRetryCanceledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r := NewRetry(3, time.Second, nil)
	err := r.Do(ctx, func(context.Context) error { return nil })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err=%v", err)
	}
}
