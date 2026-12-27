# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-04-02, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- Token bucket rate limiter in Go: lazy refill from elapsed time, burst capacity, fractional tokens, mutex safe Allow, bucket starts full
- Two tests covering burst, refill after sleep, and concurrent consumption, read and traced in the 2026-12-27 check, not run because Go was unavailable in the checking environment
- Professional README and community files, with verified limitations including no input validation, sub-one capacity rejecting forever, negative refill debt with no floor, NaN silence, no AllowN Wait or Reserve, no per-client keying, and no injectable clock
