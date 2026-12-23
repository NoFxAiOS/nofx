package trader

import (
	"errors"
	"sync"
	"testing"
)

// Concurrent launch paths (API start, manager auto-start on load,
// update-restart) must produce exactly one running loop per trader.
func TestClaimRunConcurrentExactlyOneWins(t *testing.T) {
	at := &AutoTrader{}
	const n = 32
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = at.claimRun()
		}(i)
	}
	wg.Wait()

	wins := 0
	for _, err := range errs {
		if err == nil {
			wins++
		} else if !errors.Is(err, ErrAlreadyRunning) {
			t.Fatalf("unexpected claim error: %v", err)
		}
	}
	if wins != 1 {
		t.Fatalf("claimRun successes = %d, want exactly 1", wins)
	}
}

func TestClaimRunAfterStopSucceedsAgain(t *testing.T) {
	at := &AutoTrader{}
	if _, err := at.claimRun(); err != nil {
		t.Fatalf("first claim: %v", err)
	}
	at.Stop()
	if _, err := at.claimRun(); err != nil {
		t.Fatalf("claim after Stop (restart) must succeed: %v", err)
	}
	at.Stop()
}

// A stale Run releasing after a restart must not clear the new run.
func TestReleaseRunStaleChannelDoesNotClobberRestart(t *testing.T) {
	at := &AutoTrader{}
	stale, err := at.claimRun()
	if err != nil {
		t.Fatalf("first claim: %v", err)
	}
	at.Stop()
	if _, err := at.claimRun(); err != nil {
		t.Fatalf("restart claim: %v", err)
	}
	at.releaseRun(stale)
	at.isRunningMutex.RLock()
	running := at.isRunning
	at.isRunningMutex.RUnlock()
	if !running {
		t.Fatal("stale releaseRun cleared the restarted run")
	}
	at.Stop()
}
