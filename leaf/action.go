package leaf

import "github.com/rvitorper/go-bt/core"

type Action[T any] struct {
	predicate func(ctx *core.BTContext[T]) int
}

func NewAction[T any](predicate func(ctx *core.BTContext[T]) int) *Action[T] {
	return &Action[T]{predicate: predicate}
}

func (a *Action[T]) Run(ctx *core.BTContext[T]) int {
	return a.predicate(ctx)
}
