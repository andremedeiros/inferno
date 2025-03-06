package repository

import (
	"context"

	"github.com/andremedeiros/inferno/internal/model"
)

type Profile interface {
	Create(ctx context.Context, profile *model.Profile) error
	Search(ctx context.Context, criteria Criteria) ([]*model.Profile, error)
}
