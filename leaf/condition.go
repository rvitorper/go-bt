package leaf

import "github.com/rvitorper/go-bt/core"

type Condition[T any] struct {
	predicate func(ctx *T) bool
}

func NewCondition[T any](predicate func(ctx *T) bool) *Condition[T] {
	return &Condition[T]{predicate: predicate}
}

func (c *Condition[T]) Run(ctx *core.BTContext[T]) int {
	condition := c.predicate(ctx.Blackboard)
	if condition {
		return 1
	}
	return -1
}
