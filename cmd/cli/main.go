package main

import (
	"fmt"
	"time"

	"ratelimiter/limiter"
)

// main demonstrates the usage of the TokenBucket rate limiter.
// It creates a token bucket and simulates requests to show rate limiting behavior.
func main() {
	// Create a new token bucket with capacity=5 and refill rate=2 tokens per second
	tb := limiter.NewTokenBucket(5, 2)

	// Simulate 20 requests with a 300ms delay between each
	for i := 1; i <= 20; i++ {
		// Check if the request is allowed by the rate limiter
		allowed := tb.Allow()
		// Print the current time, request number, and whether it was allowed
		fmt.Printf("%s request %02d allowed=%v\n",
			time.Now().Format("15:04:05"), i, allowed)
		// Wait 300ms before the next request
		time.Sleep(300 * time.Millisecond)
	}
}
