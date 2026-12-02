# hotel-booking-api

A small REST API in Go for listing hotel rooms and managing bookings. It uses only the standard library (Go 1.22 or newer) and keeps its data in memory, so there is nothing to install or configure.

This is a first Go project, built with AI assistance (Claude) as a way to learn the language.

## What it does

| Method | Path | Result |
| --- | --- | --- |
| GET | `/healthz` | `{"status":"ok"}` |
| GET | `/rooms` | All rooms |
| GET | `/rooms?check_in=2026-12-10&check_out=2026-12-12` | Only rooms free for those nights |
| POST | `/bookings` | Create a booking: 201, or 409 if the room is taken, 404 for an unknown room, 400 for bad input |
| GET | `/bookings/{id}` | One booking, or 404 |
| DELETE | `/bookings/{id}` | Cancel a booking: 204, or 404 |

Dates are `YYYY-MM-DD`. A guest checking out on the day another checks in is not a conflict.

## Run it

```
go run .                # listens on :8080, or set PORT
go test -race ./...
```

Example:

```
curl -X POST localhost:8080/bookings \
  -d '{"room_id":1,"guest":"Aino","check_in":"2026-12-10","check_out":"2026-12-12"}'
```

## Design notes

- The overlap check and the insert happen under one mutex, so two simultaneous requests cannot book the same room. `TestConcurrentBookingsOnlyOneWins` fires 50 goroutines at one room and expects exactly one success.
- Request bodies are limited to 1 MB and unknown JSON fields are rejected.
- The server has read and write timeouts and shuts down cleanly on SIGINT or SIGTERM.
- Routing uses the method and path patterns added in Go 1.22, so no router library is needed.

## Not done yet

- Data is lost on restart. The next step is a SQL database behind the same `Store` methods.
- No authentication.
- The Dockerfile has not been built or tested yet.
