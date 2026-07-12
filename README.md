# Concurrent Seat Booking System

A small Go project that explores concurrent seat booking and store-level contention control. The codebase currently focuses on the booking domain, an in-memory concurrent store, and an experimental Redis-backed store.

## What It Does

- Models seats, users, movies, and bookings.
- Provides a `BookingStore` abstraction so different storage strategies can be swapped in.
- Includes an in-memory store protected with a mutex for concurrent booking tests.
- Includes a Redis-backed store implementation that is being developed for session-based seat holds.
- Contains a concurrency test that verifies only one goroutine can claim the same seat.

## Demo Video

<video controls width="100%" src="static/cinema%20booking.mp4">
	Sorry, your browser does not support embedded video.
</video>

The video file lives at `static/cinema booking.mp4`.

## Project Structure

- `cmd/main.go` - application entrypoint placeholder.
- `internal/domain.go` - domain types and shared errors.
- `internal/service.go` - thin service layer over a booking store.
- `internal/memory_store.go` - basic in-memory booking store.
- `internal/concurrent_storage.go` - mutex-protected in-memory booking store.
- `internal/redis_store.go` - Redis-backed booking store in progress.
- `internal/service_test.go` - concurrency test for the booking flow.
- `docker-compose.yml` - Redis and Redis Commander services for local development.

## Requirements

- Go 1.26.1 or later.
- Docker and Docker Compose if you want to run the Redis services locally.

## Getting Started

Clone the repository and install dependencies through Go modules:

```bash
go mod tidy
```

Run the tests:

```bash
go test ./internal
```

The full `go test ./...` command currently fails because `cmd/main.go` is only a placeholder and does not contain a valid `package main` body yet.

## Redis Development Setup

The repository includes a compose file for local Redis support:

```bash
docker compose up -d
```

That starts:

- Redis on port `6379`
- Redis Commander on port `8081`

## How Booking Works

The `Service` type delegates booking to a `BookingStore` implementation. The in-memory concurrent store uses a mutex to make the `Book` operation safe under contention. The test in `internal/service_test.go` launches many goroutines against the same seat and expects exactly one success.

## Current Status

This project is best described as a booking-system prototype and concurrency exercise rather than a finished application. The domain layer and in-memory concurrency behavior are implemented and tested; the Redis-backed flow is still incomplete.

## Next Steps

- Add a real `main` package and wire the service into a runnable application.
- Finish the Redis booking flow and persistence logic.
- Expand tests around list operations, expiration, and Redis behavior.
