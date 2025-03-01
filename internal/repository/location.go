package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/andremedeiros/inferno/internal/model"
)

type Location interface {
	GetByParentID(ctx context.Context, pid uuid.UUID) ([]model.Location, error)
	GetOrCreate(ctx context.Context, l *model.Location) error
	Create(ctx context.Context, l *model.Location) error
}
