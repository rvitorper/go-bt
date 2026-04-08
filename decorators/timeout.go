package decorators

import (
	"github.com/rvitorper/go-bt/core"
	"time"
)

type Timeout[T any] struct {
	child   core.Command[T]
	timeout time.Duration
}

func NewTimeout[T any](child core.Command[T], timeout time.Duration) *Timeout[T] {
	return &Timeout[T]{child: child, timeout: timeout}
}

func (t *Timeout[T]) Run(ctx *core.BTContext[T]) int {
	now := ctx.Now()
	cutoff, exists := ctx.TimeoutState[t]
	if exists && now.After(cutoff) {
		delete(ctx.TimeoutState, t)
		return -1
	}
	if !exists {
		ctx.TimeoutState[t] = now.Add(t.timeout)
	}
	code := t.child.Run(ctx)
	if code < 0 {
		delete(ctx.TimeoutState, t)
		return -1
	}
	if code == 0 {
		return 0
	}
	delete(ctx.TimeoutState, t)
	return 1
}
