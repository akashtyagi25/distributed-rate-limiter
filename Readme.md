Distributed Rate Limiter (Go + Redis)

This project is a production-style distributed rate limiter built using Golang and Redis. It demonstrates how real-world backend systems protect APIs from abuse, traffic spikes, and unfair usage using a shared, scalable mechanism.

This is not a CRUD application. It is an infrastructure-level component similar to what is used in API gateways, reverse proxies, and large-scale backend systems.

Why this project exists

Modern backend systems are accessed by thousands or millions of clients. Without rate limiting, a single user or script can overwhelm the system. This project solves that problem by implementing a rate limiter that works correctly even when multiple server instances are running.

The main goal of this project is to show system design thinking, not just coding skills.

Core concepts used

Token Bucket rate limiting algorithm

Distributed systems fundamentals

Redis as shared, centralized state

Time-based logic and concurrency handling

Clean, modular project structure in Go

High-level architecture
Client
  |
Load Balancer
  |
Multiple Go API Servers
  |
Redis (shared rate limit state)

Each API server is stateless. Redis stores the rate limit state so that all servers enforce the same limits. This allows horizontal scaling without breaking rate limiting.

Technology stack

Language: Go (Golang)

Cache / shared state: Redis

Rate limiting algorithm: Token Bucket

HTTP server: net/http

Concurrency: Goroutines and mutexes
How to run the project

Start Redis locally:

redis-server

Verify Redis is running:

redis-cli ping

Run the Go server:

go run cmd/main.go

The server will start on port 8080.

Test rate limiting:

curl http://localhost:8080

After exceeding the limit, requests will be rejected until tokens are refilled.