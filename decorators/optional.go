package decorators

import "github.com/rvitorper/go-bt/core"

type Optional[T any] struct {
	child core.Command[T]
}

func NewOptional[T any](child core.Command[T]) *Optional[T] {
	return &Optional[T]{child: child}
}

func (s *Optional[T]) Run(ctx *core.BTContext[T]) int {
	code := s.child.Run(ctx)
	if code != 0 {
		return 1
	}
	return 0
}
