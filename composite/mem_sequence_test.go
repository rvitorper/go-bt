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

func TestMemSequence_RunShouldResumeFromYieldedChild(t *testing.T) {
	callCounts := []int{0, 0, 0}
	seq := NewMemSequence[MemSequenceTestBlackboard](
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			callCounts[0]++
			return 1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			callCounts[1]++
			if callCounts[1] < 3 {
				return 0
			}
			return 1
		}),
		leaf.NewAction[MemSequenceTestBlackboard](func(ctx *core.BTContext[MemSequenceTestBlackboard]) int {
			callCounts[2]++
			return 1
		}),
	)
	blackboard := &MemSequenceTestBlackboard{}
	ctx := core.NewBTContext[MemSequenceTestBlackboard](context.Background(), blackboard)

	// Tick 1: first child succeeds, second child yields
	code := seq.Run(ctx)
	if code != 0 {
		t.Log("First tick should yield")
		t.Fail()
	}
	if callCounts[0] != 1 || callCounts[1] != 1 || callCounts[2] != 0 {
		t.Logf("Tick 1: expected [1,1,0] got %v", callCounts)
		t.Fail()
	}

	// Tick 2: should resume at second child (not restart from first)
	code = seq.Run(ctx)
	if code != 0 {
		t.Log("Second tick should yield")
		t.Fail()
	}
	if callCounts[0] != 1 || callCounts[1] != 2 || callCounts[2] != 0 {
		t.Logf("Tick 2: expected [1,2,0] got %v - first child should NOT run again", callCounts)
		t.Fail()
	}

	// Tick 3: second child finally succeeds, third child succeeds
	code = seq.Run(ctx)
	if code != 1 {
		t.Log("Third tick should return success")
		t.Fail()
	}
	if callCounts[0] != 1 || callCounts[1] != 3 || callCounts[2] != 1 {
		t.Logf("Tick 3: expected [1,3,1] got %v", callCounts)
		t.Fail()
	}

	// State should be cleaned up
	if _, exists := ctx.MemSequenceState[seq]; exists {
		t.Log("State should be cleaned up after completion")
		t.Fail()
	}
}
