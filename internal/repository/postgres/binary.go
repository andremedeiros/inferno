package postgres

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
)

type postgresBinary struct {
	repository.Binary

	reader Reader
	writer Writer
}

func NewBinary(reader Reader, writer Writer) *postgresBinary {
	return &postgresBinary{
		reader: reader,
		writer: writer,
	}
}

func (pb *postgresBinary) fetchOne(ctx context.Context, stmt string, args ...any) (model.Binary, error) {
	rows, _ := getTxOrReader(ctx, pb.reader).Query(ctx, stmt, args...)
	return pgx.CollectExactlyOneRow(rows, pgx.RowToStructByName[model.Binary])
}

func (pb *postgresBinary) GetByPath(ctx context.Context, path string) (model.Binary, error) {
	return pb.fetchOne(ctx, "SELECT * FROM binaries WHERE path = $1", path)
}

func (pb *postgresBinary) GetByHash(ctx context.Context, hash string) (model.Binary, error) {
	return pb.fetchOne(ctx, "SELECT * FROM binaries WHERE hash = $1", hash)
}

func (pb *postgresBinary) Create(ctx context.Context, b *model.Binary) error {
	b.ID = uuid.New()

	stmt := `
		INSERT INTO binaries (
			id, path, hash
		) VALUES (
			$1, $2, $3
		)`

	_, err := getTxOrWriter(ctx, pb.writer).Exec(ctx, stmt, b.ID, b.Path, b.Hash)
	return err
}
