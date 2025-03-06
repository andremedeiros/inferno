package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/andremedeiros/inferno/internal/model"
)

type Location interface {
	Find(ctx context.Context, id uuid.UUID) (*model.Location, error)
	FindOrCreateByParentID(ctx context.Context, parentID uuid.UUID, location *model.Location) error
}
