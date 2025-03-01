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
	repository.Profile

	reader Reader
	writer Writer
}

func NewProfile(reader Reader, writer Writer) *postgresProfile {
	return &postgresProfile{
		reader: reader,
		writer: writer,
	}
}

func (pp *postgresProfile) fetchMany(ctx context.Context, stmt string, args ...any) ([]model.Profile, error) {
	rows, _ := getTxOrReader(ctx, pp.reader).Query(ctx, stmt, args...)

	return pgx.CollectRows(rows, pgx.RowToStructByName[model.Profile])
}

func (pp *postgresProfile) GetByHostname(ctx context.Context, host string, start time.Time, end time.Time) ([]model.Profile, error) {
	return pp.fetchMany(ctx, "SELECT * FROM profiles WHERE hostname = $1 AND start_unix_nano BETWEEN $2 AND $3", host, start.UnixNano(), end.UnixNano())
}

func (pp *postgresProfile) GetByIPAddr(ctx context.Context, ip string, start time.Time, end time.Time) ([]model.Profile, error) {
	return pp.fetchMany(ctx, "SELECT * FROM profiles WHERE ip_addr = $1 AND start_unix_nano BETWEEN $2 AND $3", ip, start.UnixNano(), end.UnixNano())
}

func (pp *postgresProfile) GetCalculated(ctx context.Context, start time.Time, end time.Time) (model.CalculatedLocations, error) {
	type locationPeriod struct {
		TimeSpent  uint64
		LocationID uuid.UUID
	}

	stmt := `
		SELECT
			COUNT(samples.id) * profiles.period AS time_spent,
			locations.id AS location_id
		FROM profiles
		INNER JOIN samples ON profiles.id = samples.profile_id
		INNER JOIN locations ON samples.location_id = locations.id
		WHERE profiles.start_unix_nano BETWEEN $1 AND $2
		GROUP BY locations.id, profiles.period
		ORDER BY time_spent DESC`

	rows, _ := getTxOrReader(ctx, pp.reader).Query(ctx, stmt, start.UnixNano(), end.UnixNano())

	lps, err := pgx.CollectRows(rows, pgx.RowToStructByName[locationPeriod])
	if err != nil {
		return nil, fmt.Errorf("could not get locations with weights: %w", err)
	}

	ids := make([]uuid.UUID, len(lps))
	sums := make(map[uuid.UUID]uint64)
	for i, lp := range lps {
		ids[i] = lp.LocationID
		sums[lp.LocationID] = lp.TimeSpent
	}

	stmt = `
		WITH RECURSIVE recursive_locations(id, parent_id, filename, function, line, "offset") AS (
			SELECT locations.*, binaries.*, 0 FROM locations
			INNER JOIN binaries ON locations.binary_id = binaries.id
			WHERE locations.id = ANY($1)
			UNION ALL
				SELECT locations.*, binaries.*, 0 FROM locations
				INNER JOIN binaries ON locations.binary_id = binaries.id
				JOIN recursive_locations ON recursive_locations.parent_id = locations.id
		)
		SELECT * FROM recursive_locations`

	rows, _ = getTxOrReader(ctx, pp.reader).Query(ctx, stmt, ids)
	locs, err := pgx.CollectRows(rows, pgx.RowToStructByPos[model.CalculatedLocation])
	if err != nil {
		return nil, fmt.Errorf("could not get location tree: %w", err)
	}

	lookup := make(model.CalculatedLocations)
	for _, l := range locs {
		lookup[l.Location.ID] = l
	}

	for id, sum := range sums {
		loc := lookup[id]
		loc.TimeSpent = sum
		lookup[id] = loc
		for loc.ParentID != uuid.Nil {
			loc = lookup[loc.ParentID]
			loc.TimeSpent += sum
			lookup[loc.Location.ID] = loc
		}
	}

	return lookup, nil
}

func (pp *postgresProfile) Create(ctx context.Context, p *model.Profile) error {
	p.ID = uuid.New()

	stmt := `
		INSERT INTO profiles (
			id, start_unix_nano, period, type, unit, hostname, ip_addr
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7
		)`

	_, err := getTxOrWriter(ctx, pp.writer).Exec(ctx, stmt, p.ID, p.StartUnixNano, p.Period, p.Type, p.Unit, p.Hostname, p.IPAddr)

	return err
}
