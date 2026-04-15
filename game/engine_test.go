package game

import (
	"sync"
	"testing"
)

func TestEngineSingleWinner(t *testing.T) {
	e := NewEngine(2048)
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			e.Evaluate(id, id%2 == 0)
		}(i)
	}
	wg.Wait()

	m := e.Shutdown()
	if !m.HasWinner {
		t.Fatal("expected a winner")
	}
	if m.WinnerID%2 != 0 {
		t.Fatalf("winner %d did not give a correct answer", m.WinnerID)
	}
	if m.Correct+m.Incorrect != 1000 {
		t.Fatalf("expected 1000 total events, got %d correct + %d incorrect",
			m.Correct, m.Incorrect)
	}
	if m.Correct != 500 || m.Incorrect != 500 {
		t.Fatalf("expected 500/500 split, got %d/%d", m.Correct, m.Incorrect)
	}
}
