package composite

import "github.com/rvitorper/go-bt/core"

type Selector[T any] struct {
	children []core.Command[T]
}

func NewSelector[T any](children ...core.Command[T]) *Selector[T] {
	return &Selector[T]{children: children}
}

func (s *Selector[T]) Run(ctx *core.BTContext[T]) int {
	for _, child := range s.children {
		code := child.Run(ctx)
		if code == 0 {
			return 0
		}
		if code > 0 {
			return 1
		}
	}
	return -1
}
