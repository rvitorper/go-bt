package decorators

import "github.com/rvitorper/go-bt/core"

type Repeat[T any] struct {
	times int
	child core.Command[T]
}

func NewRepeat[T any](child core.Command[T], times int) *Repeat[T] {
	return &Repeat[T]{child: child, times: times}
}

func (r *Repeat[T]) Run(ctx *core.BTContext[T]) int {
	i, exists := ctx.RepeaterState[r]
	if !exists {
		i = 0
		ctx.RepeaterState[r] = i
	}
	code := r.child.Run(ctx)
	if code < 0 {
		delete(ctx.RepeaterState, r)
		return -1
	}
	if code == 0 {
		return 0
	}
	if i+1 >= r.times {
		delete(ctx.RepeaterState, r)
		return 1
	}
	ctx.RepeaterState[r] = i + 1
	return 0
}
