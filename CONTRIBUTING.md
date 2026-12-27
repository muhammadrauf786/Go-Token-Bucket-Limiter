# Contributing

Thanks for your interest in Go Token Bucket Limiter.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./limiter/... -v`
- Run `go vet ./...` and check for copylocks warnings

## Process

- Open an issue first for new methods, validation rules, or clock injection design.
- Every behaviour change needs tests, including sub-one capacity, zero and negative rates, NaN, refill timing, and concurrent consumption.
- Keep timing tests exact where possible. Prefer an injectable clock over longer sleeps.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.
