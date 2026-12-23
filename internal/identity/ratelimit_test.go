package identity

import (
	"context"
	"testing"
	"time"
)

func TestLimiterBurstAndRefill(t *testing.T) {
	now := time.Unix(0, 0)
	l := NewLimiter(3, time.Second)
	l.now = func() time.Time { return now }

	for i := 0; i < 3; i++ {
		if !l.Allow(context.Background(), "ip:1") {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	if l.Allow(context.Background(), "ip:1") {
		t.Fatal("fourth request should be limited")
	}
	if !l.Allow(context.Background(), "ip:2") {
		t.Fatal("other key should not be limited")
	}
	now = now.Add(time.Second)
	if !l.Allow(context.Background(), "ip:1") {
		t.Fatal("bucket should refill after a window")
	}
}
