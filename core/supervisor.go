package core

import (
	"sync"
	"time"
)

type Supervisor[T any] struct {
	root        Command[T]
	recoverFunc func(any)
	tick        time.Duration
}

func NewSupervisor[T any](root Command[T], tick time.Duration, recoverFunc func(any)) *Supervisor[T] {
	return &Supervisor[T]{
		root:        root,
		tick:        tick,
		recoverFunc: recoverFunc,
	}
}

func (s *Supervisor[T]) Start(ctx *BTContext[T]) *sync.WaitGroup {
	wg := &sync.WaitGroup{}
	wg.Go(func() {
		ticker := time.NewTicker(s.tick)
		defer ticker.Stop()
		defer func() {
			if r := recover(); r != nil {
				s.recoverFunc(r)
			}
		}()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				code := s.root.Run(ctx)
				if code != 0 {
					ctx.ResetState()
				}
			}
		}
	})
	return wg
}
