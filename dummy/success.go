package dummy

import "github.com/rvitorper/go-bt/core"

type Success[T any] struct{}

func NewSuccess[T any]() *Success[T] {
	return &Success[T]{}
}

func (s *Success[T]) Run(ctx *core.BTContext[T]) int {
	return 1
}
