package core

import (
	"context"
	"testing"
	"time"
)

func TestNewBTContext_ShouldInitializeAllStateMaps(t *testing.T) {
	blackboard := 42
	ctx := NewBTContext[int](context.Background(), &blackboard)

	if ctx.Blackboard == nil || *ctx.Blackboard != 42 {
		t.Log("Blackboard was not properly initialized")
		t.Fail()
	}
	if ctx.RepeaterState == nil {
		t.Log("RepeaterState was not initialized")
		t.Fail()
	}
	if ctx.RetryState == nil {
		t.Log("RetryState was not initialized")
		t.Fail()
	}
	if ctx.RetryTimeState == nil {
		t.Log("RetryTimeState was not initialized")
		t.Fail()
	}
	if ctx.MemSequenceState == nil {
		t.Log("MemSequenceState was not initialized")
		t.Fail()
	}
	if ctx.TimeoutState == nil {
		t.Log("TimeoutState was not initialized")
		t.Fail()
	}
	if ctx.SleepState == nil {
		t.Log("SleepState was not initialized")
		t.Fail()
	}
	if ctx.Now == nil {
		t.Log("Now function was not initialized")
		t.Fail()
	}
}

func TestNewBTContext_NowShouldReturnCurrentTime(t *testing.T) {
	blackboard := 0
	ctx := NewBTContext[int](context.Background(), &blackboard)

	before := time.Now()
	result := ctx.Now()
	after := time.Now()

	if result.Before(before) || result.After(after) {
		t.Log("Now function does not return current time")
		t.Fail()
	}
}

func TestNewBTContext_ShouldRespectParentContext(t *testing.T) {
	blackboard := 0
	parentCtx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx := NewBTContext[int](parentCtx, &blackboard)

	if ctx.Err() != nil {
		t.Log("Context should not be done yet")
		t.Fail()
	}

	cancel()

	if ctx.Err() == nil {
		t.Log("Context should be done after cancel")
		t.Fail()
	}
}

func TestBTContext_ResetState_ShouldClearAllStates(t *testing.T) {
	blackboard := 0
	ctx := NewBTContext[int](context.Background(), &blackboard)

	// Populate all state maps with dummy data
	dummyCmd := NewAction[int](func(ctx *BTContext[int]) int { return 1 })
	ctx.RepeaterState[dummyCmd] = 5
	ctx.RetryState[dummyCmd] = 3
	ctx.RetryTimeState[dummyCmd] = time.Now().Add(time.Minute)
	ctx.MemSequenceState[dummyCmd] = 2
	ctx.TimeoutState[dummyCmd] = time.Now().Add(time.Minute)
	ctx.SleepState[dummyCmd] = time.Now().Add(time.Minute)

	ctx.ResetState()

	if len(ctx.RepeaterState) != 0 {
		t.Log("RepeaterState was not cleared")
		t.Fail()
	}
	if len(ctx.RetryState) != 0 {
		t.Log("RetryState was not cleared")
		t.Fail()
	}
	if len(ctx.RetryTimeState) != 0 {
		t.Log("RetryTimeState was not cleared")
		t.Fail()
	}
	if len(ctx.MemSequenceState) != 0 {
		t.Log("MemSequenceState was not cleared")
		t.Fail()
	}
	if len(ctx.TimeoutState) != 0 {
		t.Log("TimeoutState was not cleared")
		t.Fail()
	}
	if len(ctx.SleepState) != 0 {
		t.Log("SleepState was not cleared")
		t.Fail()
	}
}

func TestBTContext_ResetState_ShouldNotAffectBlackboard(t *testing.T) {
	blackboard := 42
	ctx := NewBTContext[int](context.Background(), &blackboard)

	dummyCmd := NewAction[int](func(ctx *BTContext[int]) int { return 1 })
	ctx.RepeaterState[dummyCmd] = 5

	ctx.ResetState()

	if *ctx.Blackboard != 42 {
		t.Log("ResetState should not affect the blackboard")
		t.Fail()
	}
}

func TestBTContext_ResetState_ShouldNotAffectNowFunction(t *testing.T) {
	blackboard := 0
	ctx := NewBTContext[int](context.Background(), &blackboard)

	customNow := func() time.Time {
		return time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	ctx.Now = customNow

	ctx.ResetState()

	if ctx.Now() != customNow() {
		t.Log("ResetState should not affect the Now function")
		t.Fail()
	}
}

// Helper command for tests
type actionCommand[T any] struct {
	run func(ctx *BTContext[T]) int
}

func NewAction[T any](run func(ctx *BTContext[T]) int) Command[T] {
	return &actionCommand[T]{run: run}
}

func (a *actionCommand[T]) Run(ctx *BTContext[T]) int {
	return a.run(ctx)
}
