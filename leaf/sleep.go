package leaf

import (
	"github.com/rvitorper/go-bt/core"
	"time"
)

type Sleep[T any] struct {
	duration time.Duration
}

func NewSleep[T any](duration time.Duration) *Sleep[T] {
	return &Sleep[T]{duration: duration}
}

func (s *Sleep[T]) Run(ctx *core.BTContext[T]) int {
	now := ctx.Now()
	sleepUntil, exists := ctx.SleepState[s]
	if !exists {
		sleepUntil = now.Add(s.duration)
		ctx.SleepState[s] = sleepUntil
		return 0
	}
	if !now.Before(sleepUntil) {
		delete(ctx.SleepState, s)
		return 1
	}
	return 0
}
