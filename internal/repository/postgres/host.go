package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresHost struct {
	reader Reader
	writer Writer
}

func NewHost(reader Reader, writer Writer) repository.Host {
	return &postgresHost{reader: reader, writer: writer}
}

func (p *postgresHost) findOne(ctx context.Context, query string, args ...any) (*model.Host, error) {
	rows, _ := getTxOrReader(ctx, p.reader).Query(ctx, query, args...)

	return pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.Host])
}

func (p *postgresHost) FindByHostname(ctx context.Context, hostname string) (*model.Host, error) {
	host, err := p.findOne(ctx, "SELECT * FROM hosts WHERE hostname = $1", hostname)
	if err == nil {
		return host, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}

	return nil, fmt.Errorf("failed to find host: %w", err)
}

func (p *postgresHost) FindOrCreateByHostname(ctx context.Context, hostname string) (*model.Host, error) {
	host, err := p.FindByHostname(ctx, hostname)
	if err == nil {
		return host, nil
	}

	if err == repository.ErrNotFound {
		host = &model.Host{
			ID:        uuid.New(),
			CreatedAt: time.Now(),
			Hostname:  hostname,
		}

		_, err = getTxOrWriter(ctx, p.writer).Exec(ctx, "INSERT INTO hosts (id, created_at, hostname) VALUES ($1, $2, $3)",
			host.ID,
			host.CreatedAt,
			host.Hostname,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create host: %w", err)
		}

		return host, nil
	}

	return nil, fmt.Errorf("failed to find host: %w", err)
}
