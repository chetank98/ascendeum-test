// Package mock contains the Mock User Engine that spawns N concurrent
// fake users, each picking a random answer and sending it to the API
// after a random network-lag delay.
package mock

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"ascendium/config"
)

// submitRequest mirrors the server's /submit body schema.
type submitRequest struct {
	UserID  int  `json:"user_id"`
	Correct bool `json:"correct"`
}

// SpawnUsers launches n goroutines, each acting as one user. It blocks
// until every user has finished sending its request, then closes idle
// HTTP connections.
func SpawnUsers(n int, url string) {
	// A single tuned transport is shared across all users so we don't
	// exhaust sockets when firing 1000 concurrent POSTs at one host.
	transport := &http.Transport{
		MaxIdleConns:        n,
		MaxIdleConnsPerHost: n,
		MaxConnsPerHost:     n,
		IdleConnTimeout:     30 * time.Second,
	}
	client := &http.Client{
		Transport: transport,
		Timeout:   config.HTTPClientTimeout,
	}

	// WaitGroup lets main know when every mock user has returned.
	var wg sync.WaitGroup
	wg.Add(n)

	for i := 0; i < n; i++ {
		go func(userID int) {
			defer wg.Done()

			// Each goroutine gets its own rand source to avoid contention
			// on math/rand's global mutex.
			rng := rand.New(rand.NewSource(time.Now().UnixNano() + int64(userID)))

			// Simulate network lag in [MinDelayMS, MaxDelayMS].
			delayRange := config.MaxDelayMS - config.MinDelayMS + 1
			delay := time.Duration(rng.Intn(delayRange)+config.MinDelayMS) * time.Millisecond
			time.Sleep(delay)

			// Randomly decide whether this user got the answer right.
			body, _ := json.Marshal(submitRequest{
				UserID:  userID,
				Correct: rng.Intn(2) == 0,
			})

			resp, err := client.Post(url, "application/json", bytes.NewReader(body))
			if err != nil {
				log.Printf("user %d: post error: %v", userID, err)
				return
			}
			// Drain and close to let the connection return to the pool.
			_, _ = io.Copy(io.Discard, resp.Body)
			_ = resp.Body.Close()
		}(i)
	}

	wg.Wait()
	transport.CloseIdleConnections()
}
