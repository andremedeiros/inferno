package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresLocation struct {
	reader Reader
	writer Writer
}

func NewLocation(reader Reader, writer Writer) repository.Location {
	return &postgresLocation{reader: reader, writer: writer}
}

func (p *postgresLocation) findOne(ctx context.Context, query string, args ...any) (*model.Location, error) {
	rows, _ := getTxOrReader(ctx, p.reader).Query(ctx, query, args...)

	return pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.Location])
}

func (p *postgresLocation) Find(ctx context.Context, id uuid.UUID) (*model.Location, error) {
	location, err := p.findOne(ctx, "SELECT * FROM locations WHERE id = $1", id)
	if err == nil {
		return location, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}

	return nil, fmt.Errorf("failed to find location: %w", err)
}

func (p *postgresLocation) FindOrCreateByParentID(ctx context.Context, parentID uuid.UUID, location *model.Location) error {
	stmt := `
		SELECT * FROM locations
		WHERE
			parent_id = $1
			AND executable_id = $2
			AND htlhash = $3
			AND frame_type = $4
			AND filename = $5
			AND line = $6
			AND function = $7`

	loc, err := p.findOne(ctx, stmt, parentID, location.ExecutableID, location.HTLHash, location.FrameType, location.Filename, location.Line, location.Function)
	if err == nil {
		*location = *loc

		return nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("failed to find location: %w", err)
	}

	location.ID = uuid.New()
	location.ParentID = parentID

	stmt = `
		INSERT INTO locations (id, parent_id, executable_id, htlhash, address, folded, frame_type, filename, line, function, memory_start, memory_limit, file_offset)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

	_, err = getTxOrWriter(ctx, p.writer).Exec(ctx, stmt,
		location.ID,
		location.ParentID,
		location.ExecutableID,
		location.HTLHash,
		location.Address,
		location.Folded,
		location.FrameType,
		location.Filename,
		location.Line,
		location.Function,
		location.MemoryStart,
		location.MemoryLimit,
		location.FileOffset,
	)
	if err != nil {
		return fmt.Errorf("failed to create location: %w", err)
	}

	return nil
}
