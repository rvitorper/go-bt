package core

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestSupervisor_StartShouldTickTheTree(t *testing.T) {
	var count atomic.Int32
	tree := NewAction[int](func(ctx *BTContext[int]) int {
		count.Add(1)
		return 1
	})

	blackboard := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	btCtx := NewBTContext[int](ctx, &blackboard)

	supervisor := NewSupervisor(tree, 10*time.Millisecond, func(err any) {})
	wg := supervisor.Start(btCtx)

	// Wait for at least 3 ticks
	time.Sleep(50 * time.Millisecond)
	cancel()
	wg.Wait()

	if count.Load() < 3 {
		t.Log("Supervisor did not tick the tree enough times")
		t.Fail()
	}
}

func TestSupervisor_StartShouldResetStateOnSuccess(t *testing.T) {
	tickCount := 0
	tree := NewAction[int](func(ctx *BTContext[int]) int {
		tickCount++
		// Populate some state to verify it gets cleared
		ctx.RepeaterState[tree] = tickCount
		return 1 // Return success to trigger reset
	})

	blackboard := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	btCtx := NewBTContext[int](ctx, &blackboard)

	supervisor := NewSupervisor(tree, 10*time.Millisecond, func(err any) {})
	wg := supervisor.Start(btCtx)

	time.Sleep(50 * time.Millisecond)
	cancel()
	wg.Wait()

	// After each successful tick, state should have been reset
	// So the state map should be empty or re-created
	if len(btCtx.RepeaterState) != 0 {
		t.Log("Supervisor should have reset state after success")
		t.Fail()
	}
}

func TestSupervisor_StartShouldResetStateOnFailure(t *testing.T) {
	tree := NewAction[int](func(ctx *BTContext[int]) int {
		ctx.RetryState[tree] = 99
		return -1 // Return failure to trigger reset
	})

	blackboard := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	btCtx := NewBTContext[int](ctx, &blackboard)

	supervisor := NewSupervisor(tree, 10*time.Millisecond, func(err any) {})
	wg := supervisor.Start(btCtx)

	time.Sleep(50 * time.Millisecond)
	cancel()
	wg.Wait()

	if len(btCtx.RetryState) != 0 {
		t.Log("Supervisor should have reset state after failure")
		t.Fail()
	}
}

func TestSupervisor_StartShouldNotResetStateWhenRunning(t *testing.T) {
	var stateValue atomic.Int32
	tree := NewAction[int](func(ctx *BTContext[int]) int {
		val := stateValue.Add(1)
		ctx.RepeaterState[tree] = int(val)
		return 0 // Return running - should NOT trigger reset
	})

	blackboard := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	btCtx := NewBTContext[int](ctx, &blackboard)

	supervisor := NewSupervisor(tree, 10*time.Millisecond, func(err any) {})
	wg := supervisor.Start(btCtx)

	time.Sleep(50 * time.Millisecond)
	cancel()
	wg.Wait()

	// State should NOT have been reset since tree always returns running
	if len(btCtx.RepeaterState) == 0 {
		t.Log("Supervisor should not reset state when tree returns running")
		t.Fail()
	}
}

func TestSupervisor_StartShouldStopOnContextCancellation(t *testing.T) {
	tree := NewAction[int](func(ctx *BTContext[int]) int {
		return 0
	})

	blackboard := 0
	ctx, cancel := context.WithCancel(context.Background())
	btCtx := NewBTContext[int](ctx, &blackboard)

	supervisor := NewSupervisor(tree, 10*time.Millisecond, func(err any) {})
	wg := supervisor.Start(btCtx)

	cancel()

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		// Success - supervisor stopped
	case <-time.After(1 * time.Second):
		t.Log("Supervisor did not stop after context cancellation")
		t.Fail()
	}
}

func TestSupervisor_StartShouldRecoverFromPanics(t *testing.T) {
	var recovered atomic.Bool
	tree := NewAction[int](func(ctx *BTContext[int]) int {
		panic("test panic")
	})

	blackboard := 0
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	btCtx := NewBTContext[int](ctx, &blackboard)

	supervisor := NewSupervisor(tree, 10*time.Millisecond, func(err any) {
		if err == "test panic" {
			recovered.Store(true)
		}
	})
	wg := supervisor.Start(btCtx)

	time.Sleep(50 * time.Millisecond)
	cancel()
	wg.Wait()

	if !recovered.Load() {
		t.Log("Supervisor did not recover from panic")
		t.Fail()
	}
}
