package decorators

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
)

func TestRepeat_RunShouldYieldOnSuccess(t *testing.T) {
	repeat := NewRepeat[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		*ctx.Blackboard++
		return 1
	}), 5)
	blackboard := 456
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := repeat.Run(ctx)
	if code != 0 {
		t.Log("Repeat did not yield")
		t.Fail()
	}
}

func TestRepeat_RunShouldYieldOnYield(t *testing.T) {
	repeat := NewRepeat[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		*ctx.Blackboard++
		return 0
	}), 5)
	blackboard := 456
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := repeat.Run(ctx)
	if code != 0 {
		t.Log("Repeat did not yield")
		t.Fail()
	}
	if i, exists := ctx.RepeaterState[repeat]; !exists || i != 0 {
		t.Log("Repeat state was not properly set")
		t.Fail()
	}
}

func TestRepeat_RunShouldFailOnFailure(t *testing.T) {
	repeat := NewRepeat[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		*ctx.Blackboard++
		return -1
	}), 5)
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := repeat.Run(ctx)
	if code != -1 {
		t.Log("Repeat did not fail")
		t.Fail()
	}
	if blackboard != 1 {
		t.Log("Repeat did not run the expected number of times")
		t.Fail()
	}
	if _, exists := ctx.RepeaterState[repeat]; exists {
		t.Log("Repeat state was not properly removed")
		t.Fail()
	}
}

func TestRepeat_RunShouldReturnSuccessWhenRanEnoughTimes(t *testing.T) {
	repeat := NewRepeat[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		*ctx.Blackboard++
		return 1
	}), 5)
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := -1
	for {
		code = repeat.Run(ctx)
		if code != 0 {
			break
		}
	}
	if code != 1 {
		t.Log("Repeat did not return the expected value")
		t.Fail()
	}
	if blackboard != 5 {
		t.Log("Repeat did not run the expected number of times")
		t.Fail()
	}
	if _, exists := ctx.RepeaterState[repeat]; exists {
		t.Log("Repeat state was not removed")
		t.Fail()
	}
}
