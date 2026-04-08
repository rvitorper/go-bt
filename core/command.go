package core

type Command[T any] interface {
	Run(ctx *BTContext[T]) int
}
