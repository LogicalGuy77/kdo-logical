package main

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestGracefulShutdownTimeoutConstants(t *testing.T) {
	// Verify timeout constants meet requirements
	// Requirement 12.3: Complete in-progress operations within 10 seconds
	if DefaultShutdownTimeout != 10*time.Second {
		t.Errorf("DefaultShutdownTimeout = %v, want 10s", DefaultShutdownTimeout)
	}

	// Requirement 12.5: Shutdown MUST complete within 30 seconds
	if MaxShutdownTimeout != 30*time.Second {
		t.Errorf("MaxShutdownTimeout = %v, want 30s", MaxShutdownTimeout)
	}
}

func TestNewShutdownManager(t *testing.T) {
	parent := context.Background()
	sm := NewShutdownManager(parent)

	if sm == nil {
		t.Fatal("NewShutdownManager returned nil")
	}

	if sm.ctx == nil {
		t.Error("ShutdownManager context is nil")
	}

	if sm.cancel == nil {
		t.Error("ShutdownManager cancel function is nil")
	}

	if sm.done == nil {
		t.Error("ShutdownManager done channel is nil")
	}
}

func TestShutdownManagerContext(t *testing.T) {
	parent := context.Background()
	sm := NewShutdownManager(parent)

	ctx := sm.Context()
	if ctx == nil {
		t.Fatal("Context() returned nil")
	}

	// Context should not be canceled initially
	select {
	case <-ctx.Done():
		t.Error("Context should not be canceled initially")
	default:
		// Expected
	}
}

func TestShutdownManagerRegisterCleanup(t *testing.T) {
	parent := context.Background()
	sm := NewShutdownManager(parent)

	var called atomic.Bool
	sm.RegisterCleanup(func() {
		called.Store(true)
	})

	// Cleanup should not be called yet
	if called.Load() {
		t.Error("Cleanup should not be called before shutdown")
	}

	// Manually run cleanup
	sm.runCleanup()

	if !called.Load() {
		t.Error("Cleanup function was not called")
	}
}

func TestShutdownManagerCleanupOrder(t *testing.T) {
	parent := context.Background()
	sm := NewShutdownManager(parent)

	var order []int

	sm.RegisterCleanup(func() {
		order = append(order, 1)
	})
	sm.RegisterCleanup(func() {
		order = append(order, 2)
	})
	sm.RegisterCleanup(func() {
		order = append(order, 3)
	})

	sm.runCleanup()

	// Cleanup should be called in reverse order (LIFO)
	expected := []int{3, 2, 1}
	if len(order) != len(expected) {
		t.Fatalf("Expected %d cleanup calls, got %d", len(expected), len(order))
	}

	for i, v := range expected {
		if order[i] != v {
			t.Errorf("Cleanup order[%d] = %d, want %d", i, order[i], v)
		}
	}
}

func TestGetShutdownContextWithoutInit(t *testing.T) {
	// Save and restore global state
	saved := globalShutdownManager
	globalShutdownManager = nil
	defer func() { globalShutdownManager = saved }()

	ctx := getShutdownContext()
	if ctx == nil {
		t.Error("getShutdownContext should return non-nil context")
	}

	// Should return background context when not initialized
	if ctx != context.Background() {
		t.Error("getShutdownContext should return background context when not initialized")
	}
}

func TestGetShutdownContextWithInit(t *testing.T) {
	// Save and restore global state
	saved := globalShutdownManager
	defer func() { globalShutdownManager = saved }()

	initShutdownManager()

	ctx := getShutdownContext()
	if ctx == nil {
		t.Error("getShutdownContext should return non-nil context")
	}

	// Should not be the background context
	if ctx == context.Background() {
		t.Error("getShutdownContext should return shutdown manager context, not background")
	}
}

func TestRegisterCleanupWithoutInit(t *testing.T) {
	// Save and restore global state
	saved := globalShutdownManager
	globalShutdownManager = nil
	defer func() { globalShutdownManager = saved }()

	// Should not panic when not initialized
	registerCleanup(func() {
		t.Error("Cleanup should not be called when manager is nil")
	})
}

func TestRegisterCleanupWithInit(t *testing.T) {
	// Save and restore global state
	saved := globalShutdownManager
	defer func() { globalShutdownManager = saved }()

	initShutdownManager()

	var called atomic.Bool
	registerCleanup(func() {
		called.Store(true)
	})

	// Manually trigger cleanup
	globalShutdownManager.runCleanup()

	if !called.Load() {
		t.Error("Registered cleanup function was not called")
	}
}

func TestShutdownManagerContextCancellation(t *testing.T) {
	parent := context.Background()
	sm := NewShutdownManager(parent)

	ctx := sm.Context()

	// Cancel the context
	sm.cancel()

	// Context should be canceled
	select {
	case <-ctx.Done():
		// Expected
	case <-time.After(100 * time.Millisecond):
		t.Error("Context should be canceled after cancel() is called")
	}
}
