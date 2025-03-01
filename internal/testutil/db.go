package testutil

import (
	"context"
	"io"
	"log"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/andremedeiros/inferno/internal/cmdutil"
	"github.com/andremedeiros/inferno/internal/repository"
	"github.com/andremedeiros/inferno/internal/repository/postgres"
	"github.com/andremedeiros/inferno/migration"
)

var (
	once sync.Once
	pool *pgxpool.Pool
)

func SetupDatabase(t *testing.T) (pgx.Tx, repository.Transactor) {
	t.Helper()

	once.Do(func() {
		// Disable testcontainers logs. They're very verbose.
		testcontainers.Logger = log.New(io.Discard, "", 0)

		defer func() {
			if r := recover(); r != nil {
				t.Skipf("skipping because we could not get postgres running: %v", r)
			}
		}()

		container, err := tcpostgres.Run(t.Context(),
			"postgres:16-alpine",
			tcpostgres.WithSQLDriver("pgx"),
			tcpostgres.BasicWaitStrategies(),
		)
		if err != nil {
			t.Skipf("skipping because we could not get postgres container up: %v", err)
		}

		uri, err := container.ConnectionString(t.Context(), "sslmode=disable")
		if err != nil {
			t.Fatalf("could not get connection string: %v", err)
		}

		if err := migration.Migrate(uri, true); err != nil {
			t.Fatalf("could not run migrations: %v", err)
		}

		pool, err = cmdutil.DatabasePool(t.Context(), uri)
		if err != nil {
			t.Fatalf("could not connect to postgres: %v", err)
		}
	})

	if pool == nil {
		t.Fatalf("could not create pool")
	}

	tx, err := pool.Begin(t.Context())
	if err != nil {
		t.Fatalf("could not start transaction: %v", err)
	}

	t.Cleanup(func() {
		if err := tx.Rollback(context.Background()); err != nil {
			t.Fatalf("could not rollback transaction: %v", err)
		}
	})

	return tx, postgres.NewTransactor(tx)
}
