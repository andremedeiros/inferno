package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresLocation struct {
	repository.Location

	reader Reader
	writer Writer
}

func NewLocation(reader Reader, writer Writer) *postgresLocation {
	return &postgresLocation{
		reader: reader,
		writer: writer,
	}
}

func (pl *postgresLocation) fetchOne(ctx context.Context, stmt string, args ...any) (model.Location, error) {
	rows, _ := getTxOrReader(ctx, pl.reader).Query(ctx, stmt, args...)
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[model.Location])
}

func (pl *postgresLocation) GetOrCreate(ctx context.Context, l *model.Location) error {
	{
		stmt := `
		SELECT *
		FROM locations
		WHERE binary_id = $1 AND filename = $2 AND function = $3 AND line = $4 AND "offset" = $5`

		loc, err := pl.fetchOne(ctx, stmt, l.BinaryID, l.Filename, l.Function, l.Line, l.Offset)

		if err == nil {
			l.ID = loc.ID
			l.ParentID = loc.ParentID

			return nil
		}
	}

	l.ID = uuid.New()

	{
		stmt := `
		INSERT INTO locations (
			id, parent_id, binary_id, filename, function, line, "offset"
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)`

		_, err := getTxOrWriter(ctx, pl.writer).Exec(ctx, stmt, l.ID, l.ParentID, l.BinaryID, l.Filename, l.Function, l.Line, l.Offset)

		return err
	}
}
