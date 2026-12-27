## What changed

## How tested

- [ ] `go test ./limiter/... -v` passes
- [ ] `go vet ./...` is clean
- [ ] Edge cases considered: sub-one capacity, zero and negative rates, NaN, concurrency

## Checklist

- [ ] No configuration value can silently disable or permanently block the limiter
- [ ] Limitations stay honest in README
