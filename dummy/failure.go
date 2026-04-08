package dummy

import "github.com/rvitorper/go-bt/core"

type Failure[T any] struct{}

func NewFailure[T any]() *Failure[T] {
	return &Failure[T]{}
}

func (f *Failure[T]) Run(ctx *core.BTContext[T]) int {
	return -1
}
