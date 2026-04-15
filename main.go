// Command ascendium wires together the API server, Game Engine, and
// Mock User Engine, and handles graceful shutdown on SIGINT/SIGTERM.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"ascendium/api"
	"ascendium/config"
	"ascendium/game"
	"ascendium/mock"
)

func main() {
	// Engine starts its consumer goroutine immediately; StartTime begins here.
	engine := game.NewEngine(config.EventBuffer)
	server := api.NewServer(config.ServerAddr, engine)

	// Context that cancels on Ctrl-C or SIGTERM. Drives graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Run the HTTP server in the background. ErrServerClosed is expected
	// after Shutdown() is called; anything else is fatal.
	go func() {
		log.Printf("API server listening on %s", config.ServerAddr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Small pause to give the listener a moment to bind before mock users fire.
	time.Sleep(config.ServerStartupDelay)

	log.Printf("Spawning %d mock users...", config.NumUsers)
	start := time.Now()

	// SpawnUsers blocks until all users are done, so run it in its own
	// goroutine and surface completion through the `done` channel.
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		mock.SpawnUsers(config.NumUsers, config.SubmitURL)
	}()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	// Wait for either natural completion or a shutdown signal — whichever
	// comes first triggers the same graceful teardown below.
	select {
	case <-done:
		log.Printf("All %d users finished in %s", config.NumUsers, time.Since(start))
	case <-ctx.Done():
		log.Printf("Shutdown signal received — stopping gracefully...")
	}

	// Graceful HTTP shutdown: stop accepting new connections and give
	// in-flight requests a bounded window to finish.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), config.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown error: %v", err)
	}

	// Engine shutdown closes the event channel and drains the consumer,
	// returning final metrics.
	metrics := engine.Shutdown()
	log.Printf("Metrics — correct: %d, incorrect: %d, total: %d",
		metrics.Correct, metrics.Incorrect, metrics.Correct+metrics.Incorrect)
	if metrics.HasWinner {
		log.Printf("Final winner: user %d (found in %s)",
			metrics.WinnerID, metrics.TimeToWinner)
	} else {
		log.Printf("No winner — nobody answered correctly")
	}
}
