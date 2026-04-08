package core

import (
	"context"
	"time"
)

type Clock interface {
	Now() time.Time
}

type BTContext[T any] struct {
	context.Context

	Blackboard       *T
	RepeaterState    map[Command[T]]int
	RetryState       map[Command[T]]int
	RetryTimeState   map[Command[T]]time.Time
	MemSequenceState map[Command[T]]int
	TimeoutState     map[Command[T]]time.Time
	SleepState       map[Command[T]]time.Time
	Now              func() time.Time
}

func NewBTContext[T any](ctx context.Context, blackboard *T) *BTContext[T] {
	return &BTContext[T]{
		Context:          ctx,
		Blackboard:       blackboard,
		RepeaterState:    make(map[Command[T]]int),
		RetryState:       make(map[Command[T]]int),
		RetryTimeState:   make(map[Command[T]]time.Time),
		MemSequenceState: make(map[Command[T]]int),
		TimeoutState:     make(map[Command[T]]time.Time),
		SleepState:       make(map[Command[T]]time.Time),
		Now:              time.Now,
	}
}

func (t *BTContext[T]) ResetState() {
	t.RepeaterState = make(map[Command[T]]int)
	t.RetryState = make(map[Command[T]]int)
	t.RetryTimeState = make(map[Command[T]]time.Time)
	t.MemSequenceState = make(map[Command[T]]int)
	t.TimeoutState = make(map[Command[T]]time.Time)
	t.SleepState = make(map[Command[T]]time.Time)
}
