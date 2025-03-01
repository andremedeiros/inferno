package repository

import (
	"context"

	"github.com/google/uuid"

	"github.com/andremedeiros/inferno/internal/model"
)

type Sample interface {
	GetByProfileID(ctx context.Context, id uuid.UUID) ([]model.Sample, error)
	GetByProfileAndProcessID(ctx context.Context, prid uuid.UUID, pid int) ([]model.Sample, error)
	Create(ctx context.Context, s *model.Sample) error
}
