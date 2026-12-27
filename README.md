# Go Token Bucket Limiter: Token Bucket Rate Limiter in Go

A small token bucket rate limiter in Go, built from scratch with only the standard library. One struct holds capacity, current tokens, refill rate in tokens per second, and the last refill time. Allow refills lazily from elapsed time, caps tokens at capacity, and spends one token atomically under a mutex. Capacity is the burst size, refill rate is the sustained rate.

Full write-up: https://muhammadrauf.com/go-token-bucket-rate-limiter/

## Features

- Token bucket algorithm with lazy refill, no background goroutine or ticker
- Burst capacity and sustained refill rate configured independently
- Fractional tokens, so slow rates such as 0.5 tokens per second accumulate correctly
- Concurrency safe consumption under sync.Mutex
- Bucket starts full, refill capped at capacity, monotonic clock through time.Now
- Zero dependencies, Go 1.20 or newer

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-Token-Bucket-Limiter.git
cd Go-Token-Bucket-Limiter
go test ./limiter/... -v
```

The module path is the local name token_bucket_limiter, so the package is not go-gettable as published. Clone it or copy the limiter package into your own module.

## Usage

```go
package main

import (
	"fmt"
	"token_bucket_limiter/limiter"
)

func main() {
	// Burst of 5 requests, then a sustained 10 requests per second.
	// Argument order is capacity first, refill rate second. Note that
	// golang.org/x/time/rate NewLimiter takes rate first, burst second.
	tb := limiter.NewTokenBucket(5, 10)

	for i := 1; i <= 7; i++ {
		fmt.Println(i, tb.Allow())
	}
	// true true true true true false false if the loop runs instantly.
	// After 100ms one token has refilled and Allow returns true again.
}
```

## Testing

```bash
go test ./limiter/... -v
```

Two tests cover burst consumption with refill after a real 110ms sleep, and 200 goroutines hammering a capacity 100 bucket expecting exactly 100 successes. Tests were read and traced in the 2026-12-27 check, not run, because Go was not available in the checking environment. Note the concurrency test can flake if the hammer takes longer than 100ms, because a token refills mid-test at 10 per second.

## Limitations

- No input validation: capacity below 1, zero, negative, or NaN rejects every request forever, silently.
- Negative refill rate drains tokens below zero with no floor. Idle time builds unrecoverable debt.
- Infinite capacity or refill rate disables limiting by float arithmetic accident, not by an explicit unlimited mode.
- One token per call only: no AllowN, no Wait, no Reserve, so no exact Retry-After delay can be computed.
- No Tokens balance, no SetLimit or SetBurst. Rates are fixed at construction.
- Single global bucket: no per-client keying, no eviction, no distributed mode.
- No HTTP middleware, 429 handling, or rate limit headers.
- No injectable clock, so tests sleep in real time.
- Zero value struct never allows and copying the struct copies the mutex. Always use the constructor pointer.

For production traffic, validate inputs and add per-client keying with eviction, or use golang.org/x/time/rate.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Input validation, an injectable clock for exact tests, and AllowN are clean first contributions, each with tests.

## License

MIT License. See the `LICENSE` file for details. Copyright holder Shahzad Sial as stated in that file.

Maintainer: Muhammad Rauf. Related API and AI automation work: https://muhammadrauf.com/ai-solutions/
