package decorators

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
	"time"
)

func TestTimeout_RunShouldReturnTheValueOfTheChild(t *testing.T) {
	timeout := NewTimeout[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		return 1
	}), 1*time.Minute)
	blackboard := 123
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := timeout.Run(ctx)
	if code != 1 {
		t.Log("Timeout did not return the expected value")
		t.Fail()
	}
}

func TestTimeout_RunShouldFailWhenTheChildFails(t *testing.T) {
	timeout := NewTimeout[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		return -1
	}), 1*time.Minute)
	blackboard := 123
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := timeout.Run(ctx)
	if code != -1 {
		t.Log("Timeout did not return the expected value")
		t.Fail()
	}
}

func TestTimeout_RunShouldFailIfTheExecutionHappensAfterTimeout(t *testing.T) {
	timeout := NewTimeout[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		return 0
	}), 1*time.Minute)
	blackboard := 123
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	now := time.Now()
	ctx.Now = func() time.Time {
		return now
	}
	code := timeout.Run(ctx)
	if code != 0 {
		t.Log("Timeout did not yield")
		t.Fail()
	}
	ctx.Now = func() time.Time {
		return now.Add(2 * time.Minute)
	}
	code = timeout.Run(ctx)
	if code != -1 {
		t.Log("Timeout did not fail")
		t.Fail()
	}
	if _, exists := ctx.TimeoutState[timeout]; exists {
		t.Log("Timeout state was not removed")
		t.Fail()
	}
}

func TestTimeout_RunShouldRunIfTheExecutionHappensBeforeTimeout(t *testing.T) {
	timeout := NewTimeout[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		*ctx.Blackboard++
		return 0
	}), 2*time.Minute)
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := timeout.Run(ctx)
	if code != 0 {
		t.Log("Timeout did not yield")
		t.Fail()
	}
	ctx.Now = func() time.Time {
		return time.Now().Add(1 * time.Minute)
	}
	code = timeout.Run(ctx)
	if code != 0 {
		t.Log("Timeout did not yield")
		t.Fail()
	}
	if blackboard != 2 {
		t.Log("Timeout did not run the child enough times")
	}
}
