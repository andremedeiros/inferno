package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/andremedeiros/inferno/internal/model"
)

type Executable interface {
	FindByHostIDAndPath(ctx context.Context, hostID uuid.UUID, path string) (*model.Executable, error)
	FindOrCreateByHostIDAndPath(ctx context.Context, hostID uuid.UUID, path string) (*model.Executable, error)
}
