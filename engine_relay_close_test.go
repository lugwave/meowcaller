package meowcaller

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

type countingCloser struct{ closes atomic.Int32 }

func (c *countingCloser) Close() error {
	c.closes.Add(1)
	return nil
}

func TestRelayClosesWhenTheCallEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var ch countingCloser
	release := closeRelayWhenDone(ctx, &ch)
	defer release()
	cancel()
	deadline := time.Now().Add(time.Second)
	for ch.closes.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if got := ch.closes.Load(); got != 1 {
		t.Fatalf("relay closed %d times after the call ended, want 1", got)
	}
}

func TestRelayClosesOnceWhenReleasedAfterTheCallEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var ch countingCloser
	release := closeRelayWhenDone(ctx, &ch)
	cancel()
	time.Sleep(20 * time.Millisecond)
	release()
	if got := ch.closes.Load(); got != 1 {
		t.Fatalf("relay closed %d times, want once", got)
	}
}

func TestRelayClosesOnceOnReleaseWhileTheCallLives(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var ch countingCloser
	release := closeRelayWhenDone(ctx, &ch)
	release()
	if got := ch.closes.Load(); got != 1 {
		t.Fatalf("relay closed %d times on release, want once", got)
	}
}
