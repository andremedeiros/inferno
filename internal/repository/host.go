package repository

import (
	"context"

	"github.com/andremedeiros/inferno/internal/model"
)

type Host interface {
	FindByHostname(ctx context.Context, hostname string) (*model.Host, error)
	FindOrCreateByHostname(ctx context.Context, hostname string) (*model.Host, error)
}
