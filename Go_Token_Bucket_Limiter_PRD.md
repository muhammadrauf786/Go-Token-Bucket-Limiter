# Product Requirements Document (PRD)

**Project Title:** Go Custom Rate Limiter (Token Bucket)
**Category:** Python & Go - Advanced AI & Custom Engines
**Target Audience:** Backend Engineers, SREs.

## 1. Executive Summary & Objective
API Gateways frequently need to rate limit clients to prevent abuse. This project implements a custom Rate Limiter in Go from scratch using the Token Bucket algorithm. It allows bursts of traffic while enforcing a steady long-term rate, which is ideal for API endpoint protection.

## 2. Core Features & Capabilities
- **Token Bucket Algorithm:** Implements token generation and consumption logic.
- **Concurrency Safe:** Uses mutexes to ensure the limiter is safe for concurrent access across multiple goroutines.
- **Configurable Rates:** Allows setting the bucket capacity (burst) and token refill rate.
- **Non-blocking Allow:** Provides an `Allow()` method that returns true/false instantly without blocking.

## 3. Technical Specifications & Architecture
- **Language:** Go 1.20+
- **Key Packages:** `sync`, `time`, `testing`

### 3.1 Required Directory Structure
```text
Go_Token_Bucket_Limiter/
├── Go_Token_Bucket_Limiter_PRD.md
├── README.md
├── go.mod
├── .gitignore
├── LICENSE
├── limiter/
│   └── token_bucket.go
└── limiter/
    └── token_bucket_test.go
```

## 4. Organic Git & Anti-Bot Strategy
- **README Style:** Systems / Performance styling.
- **Commit Strategy:** 
  - `init Go token bucket rate limiter project`
  - `implement thread-safe token bucket logic`
  - `add concurrency tests for rate limiter`

## 5. Security & Edge Cases
- **Time Drift:** Relies on `time.Now()` for token calculation, resilient to slight delays.
- **Overflow:** Caps tokens at maximum capacity to avoid integer overflow issues.
- **Negative Tokens:** Prevents token count from dropping below zero.
