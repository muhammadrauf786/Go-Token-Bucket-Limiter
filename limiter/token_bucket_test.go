package limiter

import (
	"sync"
	"testing"
	"time"
)

func TestTokenBucket_Allow(t *testing.T) {
	// Capacity 5, Refill 10 tokens/sec
	tb := NewTokenBucket(5, 10)

	// Consume all 5 tokens instantly
	for i := 0; i < 5; i++ {
		if !tb.Allow() {
			t.Errorf("Expected token %d to be allowed", i+1)
		}
	}

	// 6th request should fail
	if tb.Allow() {
		t.Error("Expected 6th request to be denied immediately")
	}

	// Wait enough for 1 token to refill (100ms)
	time.Sleep(110 * time.Millisecond)

	// Should be allowed now
	if !tb.Allow() {
		t.Error("Expected request to be allowed after refill delay")
	}
}

func TestTokenBucket_Concurrency(t *testing.T) {
	tb := NewTokenBucket(100, 10)
	var wg sync.WaitGroup

	successCount := 0
	var mu sync.Mutex

	// Hammer with 200 concurrent requests
	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if tb.Allow() {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	// Since they run almost instantly, we expect exactly 100 to succeed
	if successCount != 100 {
		t.Errorf("Expected exactly 100 successful requests, got %d", successCount)
	}
}
