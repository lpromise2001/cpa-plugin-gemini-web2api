package balancer

import (
	"testing"
	"time"

	"github.com/Mag1cFall/Gemini-Web2API/internal/gemini"
)

func TestNextForPinnedPreservesSessionBinding(t *testing.T) {
	pool := NewAccountPool(time.Minute, 10*time.Minute)
	clientA, err := gemini.NewClient(gemini.AccountSource{ID: "accA", Concurrency: 1}, "", false)
	if err != nil {
		t.Fatalf("create clientA: %v", err)
	}
	clientB, err := gemini.NewClient(gemini.AccountSource{ID: "accB", Concurrency: 1}, "", false)
	if err != nil {
		t.Fatalf("create clientB: %v", err)
	}
	pool.entries = []*accountEntry{
		{AccountID: "accA", Client: clientA, State: StateReady},
		{AccountID: "accB", Client: clientB, State: StateReady},
	}

	gotClient, gotID, release, _, _ := pool.tryAcquireForGeneration("accA", "s1", "", nil)
	if gotClient != clientA || gotID != "accA" {
		t.Fatalf("first turn: got (%p, %q), want (%p, accA)", gotClient, gotID, clientA)
	}
	release()

	// CPA core round-robins to accB on the next turn; existing session s1 must stay on accA.
	gotClient, gotID, release, _, _ = pool.tryAcquireForGeneration("accB", "s1", "", nil)
	if gotClient != clientA || gotID != "accA" {
		t.Fatalf("second turn with different pinnedID: got (%p, %q), want (%p, accA)", gotClient, gotID, clientA)
	}
	release()

	// If accA is excluded, tryAcquireForGeneration returns (nil, "accA") so the caller can rebuild on another account or report 503.
	gotClient, gotID, release, _, _ = pool.tryAcquireForGeneration("accB", "s1", "", map[string]struct{}{"accA": {}})
	if gotClient != nil || gotID != "accA" {
		t.Fatalf("excluded bound account: got (%p, %q), want (nil, accA)", gotClient, gotID)
	}
	if release != nil {
		release()
	}

	// Rebuilt / new session (empty sessionKey) uses the new pinnedID accB.
	gotClient, gotID, release, _, _ = pool.tryAcquireForGeneration("accB", "", "", map[string]struct{}{"accA": {}})
	if gotClient != clientB || gotID != "accB" {
		t.Fatalf("rebuilt session: got (%p, %q), want (%p, accB)", gotClient, gotID, clientB)
	}
	release()
}

func TestLookupAccountAndLeaveQueueBoundsSafety(t *testing.T) {
	pool := NewAccountPool(time.Minute, 10*time.Minute)
	pool.Register("User@Example.com", AccountInfo{}, false)

	id, state, enabled, ok := pool.LookupAccount("user@example.com")
	if !ok || id != "User@Example.com" || state != StateInitializing || !enabled {
		t.Fatalf("unexpected LookupAccount result: id=%q state=%q enabled=%v ok=%v", id, state, enabled, ok)
	}

	// Re-registering as disabled must notify waiters and report enabled=false.
	prevChanged := pool.changed
	pool.Register("User@Example.com", AccountInfo{}, true)
	select {
	case <-prevChanged:
	default:
		t.Fatalf("expected Register state update to close changed notification channel")
	}
	_, state, enabled, ok = pool.LookupAccount("user@example.com")
	if !ok || state != StateDisabled || enabled {
		t.Fatalf("expected disabled state after re-register, got state=%q enabled=%v ok=%v", state, enabled, ok)
	}

	// Calling leaveQueue for an already-removed wake channel must not panic.
	key, wake := pool.joinQueue("", "", "gemini-4-carbon", nil)
	pool.leaveQueue(key, wake)
	pool.leaveQueue(key, wake)
}
