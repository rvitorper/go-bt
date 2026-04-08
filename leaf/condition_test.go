package leaf

import (
	"context"
	"github.com/rvitorper/go-bt/core"
	"testing"
)

func TestCondition_RunShouldReturnSuccessWhenPredicateReturnsTrue(t *testing.T) {
	cond := NewCondition[int](func(ctx *int) bool {
		return *ctx > 0
	})
	blackboard := 456
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := cond.Run(ctx)
	if code != 1 {
		t.Log("Condition failed")
		t.Fail()
	}
}

func TestCondition_RunShouldReturnFailureWhenPredicateReturnsFalse(t *testing.T) {
	cond := NewCondition[int](func(ctx *int) bool {
		return *ctx > 0
	})
	blackboard := 0
	ctx := core.NewBTContext[int](context.Background(), &blackboard)
	code := cond.Run(ctx)
	if code != -1 {
		t.Log("Condition failed")
		t.Fail()
	}
}
