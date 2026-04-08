package composite

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"github.com/rvitorper/go-bt/leaf"
	"testing"
)

type SequenceTestBlackboard struct {
	Count int
}

func TestSequence_RunShouldRunAllNodes(t *testing.T) {
	seq := NewSequence[SequenceTestBlackboard](
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &SequenceTestBlackboard{}
	ctx := core.NewBTContext[SequenceTestBlackboard](context.Background(), blackboard)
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

func TestSequence_RunShouldStopOnFirstFailure(t *testing.T) {
	seq := NewSequence[SequenceTestBlackboard](
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			return -1
		}),
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &SequenceTestBlackboard{}
	ctx := core.NewBTContext[SequenceTestBlackboard](context.Background(), blackboard)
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

func TestSequence_RunShouldYieldWhenChildYields(t *testing.T) {
	seq := NewSequence[SequenceTestBlackboard](
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			return 0
		}),
		leaf.NewAction[SequenceTestBlackboard](func(ctx *core.BTContext[SequenceTestBlackboard]) int {
			ctx.Blackboard.Count++
			return 1
		}),
	)
	blackboard := &SequenceTestBlackboard{}
	code := seq.Run(core.NewBTContext[SequenceTestBlackboard](context.Background(), blackboard))
	if blackboard.Count != 1 {
		t.Log("Ran too many nodes in sequence")
		t.Fail()
	}
	if code != 0 {
		t.Log("Sequence did not yield")
		t.Fail()
	}
}
