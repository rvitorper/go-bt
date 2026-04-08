package decorators

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
)

func TestOptional_RunShouldNotReturnFailWhenChildFails(t *testing.T) {
	opt := NewOptional[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		return -1
	}))
	blackboard := 123
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := opt.Run(ctx)
	if code != 1 {
		t.Log("Optional did not ignore the failure")
		t.Fail()
	}
}

func TestOptional_RunShouldYieldWhenChildYields(t *testing.T) {
	opt := NewOptional[int](leaf.NewAction(func(ctx *core.BTContext[int]) int {
		return 0
	}))
	blackboard := 123
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := opt.Run(ctx)
	if code != 0 {
		t.Log("Optional did not yield")
		t.Fail()
	}
}
