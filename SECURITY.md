# Security Policy

Supported version: v0.1.0, the initial public release.

A rate limiter is a security control only when its configuration is valid. Capacity below 1 or NaN values reject all traffic, while infinite values allow all traffic, so validate configuration before deployment and never take capacity or refill rate directly from untrusted input. This bucket is per process: multiple replicas multiply the effective limit. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal synthetic reproduction.
