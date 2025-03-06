package postgres

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresSample struct {
	reader Reader
	writer Writer
}

func NewSample(reader Reader, writer Writer) repository.Sample {
	return &postgresSample{reader: reader, writer: writer}
}

func (p *postgresSample) fetchMany(ctx context.Context, query string, args ...any) ([]*model.Sample, error) {
	rows, _ := getTxOrReader(ctx, p.reader).Query(ctx, query, args...)

	return pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.Sample])
}

func (p *postgresSample) Create(ctx context.Context, sample *model.Sample) error {
	sample.ID = uuid.New()

	stmt := `
		INSERT INTO samples (id, profile_id, executable_id, location_id, container_id, thread_name, pid, hits)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	_, err := getTxOrWriter(ctx, p.writer).Exec(ctx, stmt,
		sample.ID,
		sample.ProfileID,
		sample.ExecutableID,
		sample.LocationID,
		sample.ContainerID,
		sample.ThreadName,
		sample.PID,
		sample.Hits,
	)
	if err != nil {
		return fmt.Errorf("failed to create sample: %w", err)
	}

	return nil
}

func (p *postgresSample) Search(ctx context.Context, criteria repository.Criteria) ([]*model.Sample, error) {
	stmt := `SELECT samples.*
		FROM samples
		INNER JOIN profiles ON samples.profile_id = profiles.id
		INNER JOIN executables ON samples.executable_id = executables.id
		WHERE TRUE`

	params := []any{}
	for key, val := range criteria {
		params = append(params, val)

		switch key {
		case "host_id":
			stmt = fmt.Sprintf("%s AND profiles.host_id = $%d", stmt, len(params))
		case "executable_id":
			stmt = fmt.Sprintf("%s AND samples.executable_id = $%d", stmt, len(params))
		default:
			return nil, fmt.Errorf("unsupported sample search criteria: %s", key)
		}
	}

	return p.fetchMany(ctx, stmt, params...)
}
