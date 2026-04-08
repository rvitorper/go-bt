package composite

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
)

type MemSequenceTestBlackboard struct {
	Count int
}

func TestMemSequence_RunShouldRunAllNodes(t *testing.T) {
	seq := NewMemSequence[MemSequenceTestBlackboard](
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &MemSequenceTestBlackboard{}
	ctx := core.NewBTContext[MemSequenceTestBlackboard](context.Background(), blackboard)
	seq.Run(ctx)
	if blackboard.Count != 3 {
		t.Log("Failed to run all nodes in sequence")
		t.Fail()
	}
	if _, exists := ctx.MemSequenceState[seq]; exists {
		t.Log("Sequence state was not removed")
		t.Fail()
	}
}

func TestMemSequence_RunShouldStopOnFirstFailure(t *testing.T) {
	seq := NewMemSequence[MemSequenceTestBlackboard](
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			return -1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &MemSequenceTestBlackboard{}
	ctx := core.NewBTContext[MemSequenceTestBlackboard](context.Background(), blackboard)
	seq.Run(ctx)
	if blackboard.Count != 1 {
		t.Log("Ran too many nodes in sequence")
		t.Fail()
	}
	if _, exists := ctx.MemSequenceState[seq]; exists {
		t.Log("Sequence state was not removed")
		t.Fail()
	}
}

func TestMemSequence_RunShouldYieldWhenChildYields(t *testing.T) {
	seq := NewMemSequence[MemSequenceTestBlackboard](
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			return 0
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &MemSequenceTestBlackboard{}
	code := seq.Run(core.NewBTContext[MemSequenceTestBlackboard](context.Background(), blackboard))
	if blackboard.Count != 1 {
		t.Log("Ran too many nodes in sequence")
		t.Fail()
	}
	if code != 0 {
		t.Log("Sequence did not yield")
		t.Fail()
	}
}
