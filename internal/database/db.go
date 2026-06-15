package database

import "context"

type Database[T any] interface {
	DSN() string
	Connect(ctx context.Context) (T, error)
	Close()
}
