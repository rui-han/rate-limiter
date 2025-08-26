package limiter

import (
	"sync"
	"time"
)

// TokenBucket represents a token bucket rate limiter.
// It manages tokens that are refilled at a constant rate,
// allowing for bursty traffic up to the bucket's capacity.
type TokenBucket struct {
	capacity       int        // Maximum number of tokens the bucket can hold
	tokens         float64    // Current number of tokens in the bucket
	refillRate     float64    // Rate at which tokens are added per second
	lastRefillTime time.Time  // Timestamp of the last token refill
	mu             sync.Mutex // Mutex to ensure thread-safe access
}

// NewTokenBucket creates a new TokenBucket instance.
// It initializes the bucket with the given capacity and refill rate.
// If invalid values are provided, defaults to minimum values.
func NewTokenBucket(capacity int, refillRate float64) *TokenBucket {
	if capacity <= 0 {
		capacity = 1 // Ensure capacity is at least 1
	}
	if refillRate <= 0 {
		refillRate = 1 // Ensure refill rate is at least 1 token per second
	}

	return &TokenBucket{
		capacity:       capacity,
		tokens:         float64(capacity), // Start with a full bucket
		refillRate:     refillRate,
		lastRefillTime: time.Now(), // Set initial refill time to now
	}
}

// Allow checks if a request is allowed based on available tokens.
// It refills tokens based on elapsed time since last refill,
// then consumes one token if available.
// Returns true if allowed, false otherwise.
// This method is thread-safe.
func (tb *TokenBucket) Allow() bool {
	tb.mu.Lock()         // Acquire lock for concurrency safety
	defer tb.mu.Unlock() // Ensure lock is released after function exits

	now := time.Now()                               // Get current time
	elapsed := now.Sub(tb.lastRefillTime).Seconds() // Calculate time elapsed since last refill

	// Refill tokens based on elapsed time and refill rate
	tb.tokens += elapsed * tb.refillRate
	if tb.tokens > float64(tb.capacity) {
		tb.tokens = float64(tb.capacity) // Cap tokens at maximum capacity
	}
	tb.lastRefillTime = now // Update last refill time

	if tb.tokens >= 1 {
		tb.tokens -= 1 // Consume one token
		return true    // Request is allowed
	}

	return false // No tokens available, request is denied
}
