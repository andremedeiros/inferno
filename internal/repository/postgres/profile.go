package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresProfile struct {
	reader Reader
	writer Writer
}

func NewProfile(reader Reader, writer Writer) repository.Profile {
	return &postgresProfile{reader: reader, writer: writer}
}

func (p *postgresProfile) fetchMany(ctx context.Context, query string, args ...any) ([]*model.Profile, error) {
	rows, _ := getTxOrReader(ctx, p.reader).Query(ctx, query, args...)

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.Profile])
}

func (p *postgresProfile) Create(ctx context.Context, profile *model.Profile) error {
	profile.ID = uuid.New()
	profile.CreatedAt = time.Now()

	_, err := getTxOrWriter(ctx, p.writer).Exec(ctx, "INSERT INTO profiles (id, host_id, created_at, period_nanos) VALUES ($1, $2, $3, $4)",
		profile.ID,
		profile.HostID,
		profile.CreatedAt,
		profile.PeriodNanos,
	)
	if err != nil {
		return fmt.Errorf("failed to create profile: %w", err)
	}

	return nil
}

func (p *postgresProfile) Search(ctx context.Context, criteria repository.Criteria) ([]*model.Profile, error) {
	stmt := `SELECT * FROM profiles WHERE TRUE`

	params := []any{}
	for key, val := range criteria {
		params = append(params, val)

		switch key {
		case "host_id":
			stmt = fmt.Sprintf("%s AND host_id = $%d", stmt, len(params))
		case "before":
			stmt = fmt.Sprintf("%s AND created_at <= $%d", stmt, len(params))
		case "after":
			stmt = fmt.Sprintf("%s AND created_at >= $%d", stmt, len(params))
		default:
			return nil, fmt.Errorf("unknown profile search criteria: %s", key)
		}
	}

	stmt = fmt.Sprintf("%s ORDER BY created_at", stmt)

	return p.fetchMany(ctx, stmt, params...)
}
