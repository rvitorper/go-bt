package leaf

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"testing"
)

func TestAction_RunShouldReturnTheValueOfThePredicate(t *testing.T) {
	sleep := NewAction[int](func(ctx *core.BTContext[int]) int {
		return 123
	})
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := sleep.Run(ctx)
	if code != 123 {
		t.Log("Action did not return the expected value")
		t.Fail()
	}
}
