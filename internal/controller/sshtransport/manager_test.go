package sshtransport

import (
	stderrors "errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

func TestConnectionManagerCloseConnectionEvictsExactNodeOutsideLock(t *testing.T) {
	manager := NewConnectionManager()
	var targetCloseCalls atomic.Int32
	var adjacentCloseCalls atomic.Int32

	adjacent := trackedSSHConnection(func() error {
		adjacentCloseCalls.Add(1)
		return nil
	})
	manager.cache["node-adjacent"] = adjacent

	target := trackedSSHConnection(func() error {
		targetCloseCalls.Add(1)
		return manager.CloseConnection("node-adjacent")
	})
	manager.cache["node-target"] = target

	result := make(chan error, 1)
	go func() { result <- manager.CloseConnection("node-target") }()

	select {
	case err := <-result:
		if err != nil {
			t.Fatalf("CloseConnection() error = %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("CloseConnection() held the cache lock while closing")
	}

	if got := targetCloseCalls.Load(); got != 1 {
		t.Fatalf("target close calls = %d, want 1", got)
	}
	if got := adjacentCloseCalls.Load(); got != 1 {
		t.Fatalf("adjacent close calls = %d, want 1", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache")
	}
	if _, ok := manager.cache["node-adjacent"]; ok {
		t.Fatal("adjacent entry remained in cache after explicit nested close")
	}
}

func TestConnectionManagerCloseConnectionLeavesAdjacentNode(t *testing.T) {
	manager := NewConnectionManager()
	var targetCloseCalls atomic.Int32
	var adjacentCloseCalls atomic.Int32

	target := trackedSSHConnection(func() error {
		targetCloseCalls.Add(1)
		return nil
	})
	adjacent := trackedSSHConnection(func() error {
		adjacentCloseCalls.Add(1)
		return nil
	})
	manager.cache["node-target"] = target
	manager.cache["node-adjacent"] = adjacent

	if err := manager.CloseConnection("node-target"); err != nil {
		t.Fatalf("CloseConnection() error = %v", err)
	}
	if got := targetCloseCalls.Load(); got != 1 {
		t.Fatalf("target close calls = %d, want 1", got)
	}
	if got := adjacentCloseCalls.Load(); got != 0 {
		t.Fatalf("adjacent close calls = %d, want 0", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache")
	}
	if got := manager.cache["node-adjacent"]; got != adjacent {
		t.Fatal("closing target changed the adjacent cache entry")
	}
}

func TestConnectionManagerCloseConnectionMissingAndRepeatedAreNoOps(t *testing.T) {
	manager := NewConnectionManager()
	var closeCalls atomic.Int32
	connection := trackedSSHConnection(func() error {
		closeCalls.Add(1)
		return nil
	})
	manager.cache["node-target"] = connection

	for _, nodeID := range []string{"node-missing", "node-target", "node-target", "node-missing"} {
		if err := manager.CloseConnection(nodeID); err != nil {
			t.Fatalf("CloseConnection(%q) error = %v", nodeID, err)
		}
	}

	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls = %d, want 1", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache")
	}
}

func TestConnectionManagerCloseConnectionConcurrentEvictionIsIdempotent(t *testing.T) {
	manager := NewConnectionManager()
	closeErr := stderrors.New("fixture close failure")
	closeStarted := make(chan struct{})
	releaseClose := make(chan struct{})
	var closeCalls atomic.Int32
	connection := trackedSSHConnection(func() error {
		closeCalls.Add(1)
		close(closeStarted)
		<-releaseClose
		return closeErr
	})
	manager.cache["node-target"] = connection

	const callers = 32
	results := make(chan error, callers)
	var group sync.WaitGroup
	group.Add(callers)
	for range callers {
		go func() {
			defer group.Done()
			results <- manager.CloseConnection("node-target")
		}()
	}

	select {
	case <-closeStarted:
	case <-time.After(time.Second):
		t.Fatal("concurrent close did not reach the detached connection")
	}
	close(releaseClose)
	group.Wait()
	close(results)

	closeErrors := 0
	for err := range results {
		if err == nil {
			continue
		}
		closeErrors++
		if !stderrors.Is(err, closeErr) {
			t.Fatalf("CloseConnection() error = %v, want %v", err, closeErr)
		}
	}
	if closeErrors != 1 {
		t.Fatalf("close-error results = %d, want 1", closeErrors)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls = %d, want 1", got)
	}
	if _, ok := manager.cache["node-target"]; ok {
		t.Fatal("target entry remained in cache after close error")
	}
	if err := manager.CloseConnection("node-target"); err != nil {
		t.Fatalf("repeated CloseConnection() error = %v, want nil", err)
	}
	if got := closeCalls.Load(); got != 1 {
		t.Fatalf("underlying close calls after repeat = %d, want 1", got)
	}
}

func TestConnectionManagerCloseConnectionInvalidInputAndDependencyDoNotClose(t *testing.T) {
	manager := NewConnectionManager()
	var closeCalls atomic.Int32
	connection := trackedSSHConnection(func() error {
		closeCalls.Add(1)
		return nil
	})
	manager.cache["node-target"] = connection

	for _, nodeID := range []string{"", " node-target", "node-target ", "\tnode-target"} {
		if err := manager.CloseConnection(nodeID); err == nil {
			t.Fatalf("CloseConnection(%q) error = nil, want invalid-input error", nodeID)
		}
	}
	if got := closeCalls.Load(); got != 0 {
		t.Fatalf("underlying close calls after invalid input = %d, want 0", got)
	}
	if got := manager.cache["node-target"]; got != connection {
		t.Fatal("invalid input evicted the target entry")
	}

	var nilManager *ConnectionManager
	if err := nilManager.CloseConnection("node-target"); err == nil {
		t.Fatal("nil manager CloseConnection() error = nil, want dependency error")
	}
	if got := closeCalls.Load(); got != 0 {
		t.Fatalf("underlying close calls after nil manager = %d, want 0", got)
	}
}

func TestConnectionManagerCloseConnectionNilEntryIsEvictedNoOp(t *testing.T) {
	manager := NewConnectionManager()
	manager.cache["node-nil"] = nil

	if err := manager.CloseConnection("node-nil"); err != nil {
		t.Fatalf("CloseConnection() error = %v, want nil", err)
	}
	if _, ok := manager.cache["node-nil"]; ok {
		t.Fatal("nil entry remained in cache")
	}
}

func trackedSSHConnection(close func() error) *SSHConnection {
	return &SSHConnection{client: &ssh.Client{Conn: &fakeSSHConn{close: close}}}
}
