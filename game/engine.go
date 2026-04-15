// Package game contains the concurrency-safe Game Engine that
// decides which user sent the first correct answer and tracks metrics.
package game

import (
	"log"
	"sync"
	"time"
)

// Event represents a single user's answer submission flowing through
// the engine's event channel.
type Event struct {
	UserID  int
	Correct bool
}

// Metrics captures the engine's running state: counts of correct/incorrect
// answers, the winner (if any), and how long it took to find them.
type Metrics struct {
	Correct      int
	Incorrect    int
	WinnerID     int
	HasWinner    bool
	TimeToWinner time.Duration
}

// Engine is an event-driven game engine. All state mutation happens in a
// single consumer goroutine (run) reading from the events channel, so the
// hot path is lock-free on the producer side and deadlock-free.
type Engine struct {
	events    chan Event    // producers -> consumer goroutine
	done      chan struct{} // closed when run() exits (after Shutdown)
	startTime time.Time     // when the engine started — basis for TimeToWinner

	// mu guards metrics for readers calling Snapshot() concurrently with run().
	// The consumer itself is the only writer, so there's no write-side contention.
	mu      sync.RWMutex
	metrics Metrics
}

// NewEngine creates an Engine with a buffered event channel and starts
// its consumer goroutine. buffer should be >= expected concurrent producers
// so Evaluate never blocks the HTTP handler.
func NewEngine(buffer int) *Engine {
	e := &Engine{
		events:    make(chan Event, buffer),
		done:      make(chan struct{}),
		startTime: time.Now(),
		metrics:   Metrics{WinnerID: -1},
	}
	go e.run()
	return e
}

// run is the single consumer of the events channel. Because it's the only
// writer to metrics, the state transitions are naturally serialized — no
// race conditions possible on the winner decision.
func (e *Engine) run() {
	defer close(e.done)
	for ev := range e.events {
		e.mu.Lock()
		if ev.Correct {
			e.metrics.Correct++
			log.Printf("user %d answered: CORRECT", ev.UserID)
			// First correct answer wins. Subsequent correct answers are
			// still counted in metrics but do not change the winner.
			if !e.metrics.HasWinner {
				e.metrics.HasWinner = true
				e.metrics.WinnerID = ev.UserID
				e.metrics.TimeToWinner = time.Since(e.startTime)
				log.Printf("Winner: user %d gave the correct answer (time to winner: %s)",
					ev.UserID, e.metrics.TimeToWinner)
			}
		} else {
			e.metrics.Incorrect++
			log.Printf("user %d answered: wrong", ev.UserID)
		}
		e.mu.Unlock()
	}
}

// Evaluate enqueues an answer for the consumer goroutine. It is safe to
// call from any goroutine (e.g. HTTP handlers). Uses a buffered channel so
// this call does not block under normal load.
func (e *Engine) Evaluate(userID int, correct bool) {
	e.events <- Event{UserID: userID, Correct: correct}
}

// Shutdown closes the events channel, waits for the consumer to drain,
// and returns the final metrics. Call exactly once.
func (e *Engine) Shutdown() Metrics {
	close(e.events)
	<-e.done
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.metrics
}

// Snapshot returns a copy of the current metrics without stopping the engine.
func (e *Engine) Snapshot() Metrics {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.metrics
}
