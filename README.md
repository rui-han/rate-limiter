# Go Token Bucket Rate Limiter

An implementation of a rate limiter based on the **Token Bucket algorithm**, supporting:

- **Single-machine token bucket rate limiting**
- **HTTP middleware**
- **Concurrency safety**
- Simple structure, easy to extend to distributed rate limiting (Redis)

---

## 🚀 Project Structure

```

rate-limiter/
├── go.mod                # Go Module definition
├── limiter/
│   └── token_bucket.go   # Core token bucket logic
├── cmd/
│   ├── cli/
│   │   └── main.go       # CLI demo: print allow/deny
│   └── http/
│       └── main.go       # HTTP demo: return 200 or 429

```

---

## ⚙️ Installation and Running

### 1. Clone the Project & Initialize

```bash
git clone <your-repo-url>
cd rate-limiter
go mod tidy
```

### 2. Run CLI Demo

```bash
go run ./cmd/cli
```

Output example (request every 300ms, initial bursts allowed, then limited by rate):

```
15:04:05.001  request 01  allowed=true
15:04:05.301  request 02  allowed=true
...
15:04:08.201  request 12  allowed=false
```

### 3. Run HTTP Demo

```bash
go run ./cmd/http
```

Access:

```bash
curl http://localhost:8080/hello
```

High concurrency test (Linux/Mac):

```bash
seq 50 | xargs -n1 -P10 curl -s -o /dev/null -w "%{http_code}\n" http://localhost:8080/hello
```

---

## Core Design (Token Bucket)

- **Burst Capability**: Bucket capacity `capacity`, allowing instantaneous traffic.
- **Rate Control**: Refill tokens at `refillRate` per second.
- **Lazy Refill Strategy**: Dynamically refill tokens based on time difference each time `Allow()` is called → Avoid goroutines and extra tickers.

Core logic:

```go
elapsed := now.Sub(tb.last).Seconds()
tb.tokens += elapsed * tb.refillRate
if tb.tokens > tb.capacity {
    tb.tokens = tb.capacity
}
tb.last = now

if tb.tokens >= 1 {
    tb.tokens--
    return true
}
return false
```

---

## Example Code

### Create Rate Limiter and Call

```go
tb := limiter.NewTokenBucket(5, 2) // capacity=5, rate=2 rps
if tb.Allow() {
    fmt.Println("allowed")
} else {
    fmt.Println("denied")
}
```

---

## 🔍 Extension Directions

1. **Multi-Key Rate Limiting**

   - Create independent token buckets by user ID or IP
   - Use `map[string]*TokenBucket` or `sync.Map`

2. **HTTP Framework Integration**

   - Gin / Fiber middleware

3. **Return Retry-After**

   - Tell the client when to retry

4. **Distributed Rate Limiting**

   - Use Redis + Lua scripts to ensure atomicity

5. **Configuration & Hot Updates**

   - Dynamically adjust rate and capacity

---

## Unit Tests & Benchmark

Run tests:

```bash
go test ./... -v
```

Performance tests:

```bash
go test -bench=. -benchmem
```

---

## 📚 Learning Notes

- **Token Bucket vs Leaky Bucket**: Token bucket is better for bursty traffic, leaky bucket is better for smoothing output.
- **Fixed Window & Sliding Window**: Suitable for time-period rate limiting, slightly easier to implement.
- **Go Concurrency Safety**: `sync.Mutex` is simple and efficient, avoiding race conditions.

---

## ✅ Next Steps

- [ ] Implement rate limiting by IP
- [ ] Redis distributed rate limiting version
- [ ] Integrate into Gin framework
