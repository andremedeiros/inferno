package repository

import "context"

type Transactor interface {
	WithTransaction(ctx context.Context, fn func(context.Context) error) error
}
