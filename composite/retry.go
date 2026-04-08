package composite

import (
	"github.com/rvitorper/go-bt/core"
	"time"
)

type Retry[T any] struct {
	retries int
	delay   time.Duration
	child   core.Command[T]
}

func NewRetry[T any](child core.Command[T], delay time.Duration, retries int) *Retry[T] {
	return &Retry[T]{
		retries: retries,
		delay:   delay,
		child:   child,
	}
}

func (r *Retry[T]) Run(ctx *core.BTContext[T]) int {
	timeToRerun, exists := ctx.RetryTimeState[r]
	if exists && ctx.Now().Before(timeToRerun) {
		return 0
	}
	i, exists := ctx.RetryState[r]
	if !exists {
		i = 0
	}
	code := r.child.Run(ctx)
	if code > 0 {
		delete(ctx.RetryState, r)
		delete(ctx.RetryTimeState, r)
		return 1
	}
	if code == 0 {
		delete(ctx.RetryTimeState, r)
		return 0
	}
	if i == r.retries {
		delete(ctx.RetryState, r)
		delete(ctx.RetryTimeState, r)
		return -1
	}
	ctx.RetryState[r] = i + 1
	ctx.RetryTimeState[r] = ctx.Now().Add(r.delay)
	return 0
}
