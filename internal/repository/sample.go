package repository

import (
	"context"

	"github.com/andremedeiros/inferno/internal/model"
)

type Sample interface {
	Create(ctx context.Context, sample *model.Sample) error
	Search(ctx context.Context, criteria Criteria) ([]*model.Sample, error)
}
