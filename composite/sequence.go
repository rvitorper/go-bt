package composite

import "github.com/rvitorper/go-bt/core"

type Sequence[T any] struct {
	children []core.Command[T]
}

func NewSequence[T any](children ...core.Command[T]) *Sequence[T] {
	return &Sequence[T]{children: children}
}

func (s *Sequence[T]) Run(ctx *core.BTContext[T]) int {
	for _, child := range s.children {
		code := child.Run(ctx)
		if code < 0 {
			return -1
		}
		if code == 0 {
			return 0
		}
	}
	return 1
}
