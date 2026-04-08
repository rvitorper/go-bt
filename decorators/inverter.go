package decorators

import "github.com/rvitorper/go-bt/core"

type Inverter[T any] struct {
	child core.Command[T]
}

func NewInverter[T any](child core.Command[T]) *Inverter[T] {
	return &Inverter[T]{child: child}
}

func (i *Inverter[T]) Run(ctx *core.BTContext[T]) int {
	return -i.child.Run(ctx)
}
