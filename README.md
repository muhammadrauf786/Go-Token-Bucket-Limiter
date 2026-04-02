# Go Custom Rate Limiter (Token Bucket)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight, concurrency-safe **Token Bucket Rate Limiter** from scratch in Go. It is a fundamental building block for API Gateways, defending backend services from traffic spikes while allowing temporary burst capacities.

> **White-Hat Educational Disclaimer:** This tool is for educational purposes. All code is ethical and explicitly compliant with GitHub's Terms of Service and Community Guidelines.

## Features
- **Token Bucket Algorithm:** Smoothly limits request rate while permitting sudden bursts.
- **Concurrency Safe:** Built with `sync.Mutex` to safely handle multiple goroutines attempting to acquire tokens simultaneously.
- **Configurable Refill Rates:** Specify maximum capacity and refill rate (tokens per second) independently.
- **Zero Dependencies:** Pure standard library implementation.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests (includes concurrency hammer tests)
go test ./limiter/... -v
```

## License
MIT License. See the `LICENSE` file for details.
