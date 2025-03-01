package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type transactionKey struct{}

type Transactor struct {
	writer Writer
}

func NewTransactor(writer Writer) *Transactor {
	return &Transactor{writer: writer}
}

func (pt *Transactor) WithTransaction(ctx context.Context, fn func(context.Context) error) error {
	tx, err := pt.writer.Begin(ctx)
	if err != nil {
		return err
	}

	ctx = context.WithValue(ctx, transactionKey{}, tx)
	defer tx.Rollback(ctx) // nolint: errcheck

	if err := fn(ctx); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func getTxOrReader(ctx context.Context, fb Reader) Reader {
	if tx, ok := ctx.Value(transactionKey{}).(pgx.Tx); ok {
		return tx
	}

	return fb
}

func getTxOrWriter(ctx context.Context, fb Writer) Writer {
	if tx, ok := ctx.Value(transactionKey{}).(pgx.Tx); ok {
		return tx
	}

	return fb
}
