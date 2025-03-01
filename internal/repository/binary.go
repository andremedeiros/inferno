package repository

import (
	"context"

	"github.com/andremedeiros/inferno/internal/model"
)

type Binary interface {
	GetByPath(ctx context.Context, path string) (model.Binary, error)
	GetByHash(ctx context.Context, hash string) (model.Binary, error)
	Create(ctx context.Context, b *model.Binary) error
}
