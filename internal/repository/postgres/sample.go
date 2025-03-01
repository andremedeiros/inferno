package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresSample struct {
	repository.Sample

	reader Reader
	writer Writer
}

func NewSample(reader Reader, writer Writer) *postgresSample {
	return &postgresSample{
		reader: reader,
		writer: writer,
	}
}

func (ps *postgresSample) fetchMany(ctx context.Context, stmt string, args ...any) ([]model.Sample, error) {
	rows, _ := getTxOrReader(ctx, ps.reader).Query(ctx, stmt, args...)

	return pgx.CollectRows(rows, pgx.RowToStructByName[model.Sample])
}

func (ps *postgresSample) GetByProfileID(ctx context.Context, pid uuid.UUID) ([]model.Sample, error) {
	return ps.fetchMany(ctx, "SELECT * FROM samples WHERE profile_id = $1", pid)
}

func (ps *postgresSample) GetByProfileAndProcessID(ctx context.Context, pid uuid.UUID, processID int) ([]model.Sample, error) {
	return ps.fetchMany(ctx, "SELECT * FROM samples WHERE profile_id = $1 AND process_id = $2", pid, processID)
}

func (ps *postgresSample) Create(ctx context.Context, s *model.Sample) error {
	s.ID = uuid.New()

	stmt := `
		INSERT INTO samples (
			id, location_id, profile_id, binary_id, unix_nano, process_id
		) VALUES (
			$1, $2, $3, $4, $5, $6
		)`

	_, err := getTxOrWriter(ctx, ps.writer).Exec(ctx, stmt, s.ID, s.LocationID, s.ProfileID, s.BinaryID, s.UnixNano, s.ProcessID)

	return err
}
