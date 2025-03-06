package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type postgresExecutable struct {
	reader Reader
	writer Writer
}

func NewExecutable(reader Reader, writer Writer) repository.Executable {
	return &postgresExecutable{reader: reader, writer: writer}
}

func (pe *postgresExecutable) findOne(ctx context.Context, query string, args ...any) (*model.Executable, error) {
	rows, _ := getTxOrReader(ctx, pe.reader).Query(ctx, query, args...)

	return pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.Executable])
}

func (pe *postgresExecutable) FindByHostIDAndPath(ctx context.Context, hostID uuid.UUID, path string) (*model.Executable, error) {
	exe, err := pe.findOne(ctx, "SELECT * FROM executables WHERE host_id = $1 AND path = $2", hostID, path)
	if err == nil {
		return exe, nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, repository.ErrNotFound
	}

	return nil, fmt.Errorf("failed to find executable: %w", err)
}

func (pe *postgresExecutable) FindOrCreateByHostIDAndPath(ctx context.Context, hostID uuid.UUID, path string) (*model.Executable, error) {
	exe, err := pe.FindByHostIDAndPath(ctx, hostID, path)
	if err == nil {
		return exe, nil
	}

	if err == repository.ErrNotFound {
		exe = &model.Executable{
			ID:     uuid.New(),
			HostID: hostID,
			Path:   path,
		}

		_, err = getTxOrWriter(ctx, pe.writer).Exec(ctx, "INSERT INTO executables (id, host_id, path) VALUES ($1, $2, $3)",
			exe.ID,
			exe.HostID,
			exe.Path,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create executable: %w", err)
		}

		return exe, nil
	}

	return nil, fmt.Errorf("failed to find executable: %w", err)
}
