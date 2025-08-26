package limiter

import (
	"testing"
	"time"
)

func TestTokenBucket(t *testing.T) {
	tb := NewTokenBucket(2, 2)
	if !tb.Allow() {
		t.Fatal("first should pass")
	}
	if !tb.Allow() {
		t.Fatal("second should pass")
	}
	if tb.Allow() {
		t.Fatal("third should be denied immediately")
	}

	time.Sleep(600 * time.Millisecond)
	if !tb.Allow() {
		t.Fatal("should pass after refill")
	}
}

func BenchmarkAllow(b *testing.B) {
	tb := NewTokenBucket(100, 1000)
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = tb.Allow()
		}
	})
}
