package repository

import (
	"context"
	"time"

	"github.com/andremedeiros/inferno/internal/model"
)

type Profile interface {
	GetByHostname(ctx context.Context, host string, start time.Time, end time.Time) ([]model.Profile, error)
	GetByIPAddr(ctx context.Context, ip string, start time.Time, end time.Time) ([]model.Profile, error)
	GetCalculated(ctx context.Context, start time.Time, end time.Time) (model.CalculatedLocations, error)
	Create(ctx context.Context, p *model.Profile) error
}
