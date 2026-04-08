package composite

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
)

type SelectorTestBlackboard struct {
	Count int
}

func TestSelector_RunShouldStopOnFirstSuccess(t *testing.T) {
	sel := NewSelector[SelectorTestBlackboard](
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 0
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
	)
	blackboard := &SelectorTestBlackboard{}
	ctx := core.NewBTContext[SelectorTestBlackboard](context.Background(), blackboard)
	code := sel.Run(ctx)
	if blackboard.Count != 1 {
		t.Log("Ran too many nodes in selector")
		t.Fail()
	}
	if code != 1 {
		t.Log("Selector did not return success")
		t.Fail()
	}
}

func TestSelector_RunShouldRunUntilSuccess(t *testing.T) {
	sel := NewSelector[SelectorTestBlackboard](
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &SelectorTestBlackboard{}
	ctx := core.NewBTContext[SelectorTestBlackboard](context.Background(), blackboard)
	code := sel.Run(ctx)
	if blackboard.Count != 3 {
		t.Log("Missing node runs in selector")
		t.Fail()
	}
	if code != 1 {
		t.Log("Selector did not return success")
		t.Fail()
	}
}

func TestSelector_RunShouldYield(t *testing.T) {
	sel := NewSelector[SelectorTestBlackboard](
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 0
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &SelectorTestBlackboard{}
	ctx := core.NewBTContext[SelectorTestBlackboard](context.Background(), blackboard)
	code := sel.Run(ctx)
	if blackboard.Count != 2 {
		t.Log("Selector did not stop on the first yield")
		t.Fail()
	}
	if code != 0 {
		t.Log("Selector did not yield")
		t.Fail()
	}
}

func TestSelector_RunShouldFailWhenAllNodesFail(t *testing.T) {
	sel := NewSelector[SelectorTestBlackboard](
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
		leaf.NewAction[SelectorTestBlackboard](func(ctx *core.BTContext[SelectorTestBlackboard]) int {
			ctx.Blackboard.Count++
			return -1
		}),
	)
	blackboard := &SelectorTestBlackboard{}
	ctx := core.NewBTContext[SelectorTestBlackboard](context.Background(), blackboard)
	code := sel.Run(ctx)
	if blackboard.Count != 3 {
		t.Log("Missing node runs in selector")
		t.Fail()
	}
	if code != -1 {
		t.Log("Selector did not fail")
		t.Fail()
	}
}
