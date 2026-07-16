package model

type (
	Model[T any] interface {
		ToDomain() T
	}
)
