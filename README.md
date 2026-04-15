# Ascendium — Concurrent Game Engine in Go

A small Go backend that simulates N users concurrently answering a game question, evaluates their responses in real time over HTTP, and announces the first user to submit a correct answer — race-free and deadlock-free under 1000 concurrent requests.

## What it does

1. A **Mock User Engine** spawns N goroutines, each acting as one player. Each user sleeps for a random 10–1000 ms (simulated network lag), randomly flips a coin for its answer, and POSTs the result to the API.
2. An **API Server** exposes `POST /submit` and forwards every response to the Game Engine.
3. A **Game Engine** consumes events from a channel in a single goroutine, counts correct/incorrect answers, and records the first user to answer correctly as the winner. All subsequent correct answers are counted in metrics but ignored for winner selection.
4. On completion (or `Ctrl-C`), the program performs a graceful shutdown and prints final metrics and the time-to-winner.

## Project layout

```
ascendium/
├── main.go              # wires everything, handles SIGINT/SIGTERM shutdown
├── go.mod
├── config/
│   └── config.go        # tunable constants (addresses, timeouts, sizes)
├── api/
│   ├── server.go        # NewServer: builds *http.Server with timeouts
│   ├── routes.go        # registerRoutes: path -> handler wiring
│   └── handlers.go      # Handler struct, Submit, Healthz methods
├── game/
│   ├── engine.go        # channel-based event consumer + metrics
│   └── engine_test.go   # race-tested winner/metrics test
└── mock/
    └── users.go         # SpawnUsers: N goroutines, each one player
```

## Concurrency model

- **Engine = single consumer goroutine** reading from a buffered channel. Because only one goroutine writes to metrics/winner state, there's no lock contention on the hot path and no possibility of a race on the winner decision.
- **HTTP handlers** run in their own goroutines (Go's `net/http` default) and simply push an `Event` into the engine's channel via `engine.Evaluate(...)`.
- **Mock users** use a `sync.WaitGroup` so `main` knows when every user has returned.
- **Graceful shutdown** uses `signal.NotifyContext` + `server.Shutdown(ctx)` + `engine.Shutdown()` (closes the event channel and waits for the consumer to drain). The event channel is sized to `EventBuffer` (≥ `NumUsers`) so `Evaluate` never blocks producers.

See `game/engine.go` for the full consumer loop and `main.go` for the shutdown sequence.

## Running it

Requires Go 1.22+.

```bash
# From the project root
go mod tidy
go run .
```

Expected output (abridged):

```
API server listening on :8080
Spawning 1000 mock users...
user 262 answered: wrong
user 343 answered: CORRECT
Winner: user 343 gave the correct answer (time to winner: 118ms)
user 36 answered: CORRECT
...
All 1000 users finished in 1.005s
Metrics — correct: 514, incorrect: 486, total: 1000
Final winner: user 343 (found in 118ms)
```

Press `Ctrl-C` at any point — the server drains in-flight requests, the engine drains pending events, and the final metrics are still printed cleanly.

## Testing

```bash
go vet ./...
go build ./...
go test -race ./...
```

The engine test fires 1000 goroutines at `Evaluate` concurrently and asserts that (a) exactly one winner is chosen, (b) the winner's event was marked correct, and (c) correct + incorrect counts total 1000. Running under `-race` confirms there are no data races.

## Manual check

With the server running, you can send a request by hand:

```bash
curl -X POST http://localhost:8080/submit \
  -H 'Content-Type: application/json' \
  -d '{"user_id": 42, "correct": true}'
```

Health probe:

```bash
curl http://localhost:8080/healthz
```

## Configuration

All knobs live in `config/config.go`:

| Constant | Purpose |
|---|---|
| `ServerAddr` / `SubmitURL` | Where the server binds, where mock users post |
| `NumUsers` | How many concurrent mock users to spawn |
| `EventBuffer` | Size of the engine's event channel (≥ `NumUsers`) |
| `MinDelayMS` / `MaxDelayMS` | Simulated network-lag range per user |
| `HTTPClientTimeout`, `ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`, `ShutdownTimeout` | Defensive HTTP timeouts |
| `ServerStartupDelay` | Brief wait for the listener to bind before mock users fire |

## Notes on "correct answer"

The "correct" flag is self-declared by each mock user via a random coin flip — there is no server-side answer key. The task is about concurrency (who arrives first with `correct=true`), not about grading real answers. To turn this into real evaluation, add a correct-answer constant, send the user's guess in the request, and compare them inside `Handler.Submit` before calling `engine.Evaluate`.
