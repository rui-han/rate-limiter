package main

import (
	"log"
	"net/http"

	"ratelimiter/limiter"
)

// rateLimitMiddleware creates an HTTP middleware that applies token bucket rate limiting.
// It checks if a request is allowed based on the token bucket and rejects with 429 if not.
func rateLimitMiddleware(tb *limiter.TokenBucket) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Check if the request is allowed by the token bucket
			if !tb.Allow() {
				// If no tokens are available, return 429 Too Many Requests
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte("429 Too Many Requests\n"))
				return
			}
			// If allowed, proceed to the next handler
			next.ServeHTTP(w, r)
		})
	}
}

// main sets up an HTTP server with a rate-limited endpoint.
// It uses the token bucket rate limiter to restrict requests to the /hello endpoint.
func main() {
	// Create a new token bucket with capacity=10 and refill rate=5 tokens per second
	tb := limiter.NewTokenBucket(10, 5)

	// Create a new HTTP multiplexer
	mux := http.NewServeMux()
	// Define the /hello endpoint, which responds with "hello"
	mux.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("hello\n"))
	})

	// Apply the rate limiting middleware to the multiplexer
	handler := rateLimitMiddleware(tb)(mux)
	// Log that the server is starting
	log.Println("listening on :8080  (GET /hello)")
	// Start the HTTP server on port 8080 and handle fatal errors
	log.Fatal(http.ListenAndServe(":8080", handler))
}
