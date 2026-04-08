package composite

import "github.com/rvitorper/go-bt/core"

type MemSequence[T any] struct {
	children []core.Command[T]
}

func NewMemSequence[T any](children ...core.Command[T]) *MemSequence[T] {
	return &MemSequence[T]{children: children}
}

func (s *MemSequence[T]) Run(ctx *core.BTContext[T]) int {
	i, exists := ctx.MemSequenceState[s]
	if !exists {
		i = 0
		ctx.MemSequenceState[s] = i
	}
	for ; i < len(s.children); i++ {
		child := s.children[i]
		code := child.Run(ctx)
		if code < 0 {
			delete(ctx.MemSequenceState, s)
			return -1
		}
		if code == 0 {
			ctx.MemSequenceState[s] = i
			return 0
		}
	}
	delete(ctx.MemSequenceState, s)
	return 1
}
