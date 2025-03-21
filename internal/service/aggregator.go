package service

import (
	"context"
	"fmt"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/andremedeiros/inferno/internal/model"
	"github.com/andremedeiros/inferno/internal/repository"
	"github.com/andremedeiros/inferno/internal/repository/postgres"
)

type Aggregator struct {
	reader postgres.Reader
}

func NewAggregator(reader postgres.Reader) *Aggregator {
	return &Aggregator{
		reader: reader,
	}
}

func (a *Aggregator) Aggregate(ctx context.Context, _ repository.Criteria) (map[uuid.UUID]*LocationNode, error) {
	// Query samples and aggregate hits.
	rows, err := a.reader.Query(ctx, `
		SELECT executable_id, location_id, SUM(hits) AS hits
		FROM samples
		GROUP BY executable_id, location_id
		ORDER BY executable_id`)
	if err != nil {
		panic(err)
	}

	samples, err := pgx.CollectRows(rows, pgx.RowToStructByName[Sample])
	if err != nil {
		return nil, fmt.Errorf("could not get samples: %w", err)
	}

	// Accumulate hits per location.
	locationIDs := make([]uuid.UUID, 0)
	locationHits := make(map[uuid.UUID]int)

	for _, s := range samples {
		locationIDs = append(locationIDs, s.LocationID)
		locationHits[s.LocationID] += s.Hits
	}

	// Retrieve recursive locations.
	stmt := `
		WITH RECURSIVE recursive_locations(
			id, parent_id, executable_id, htlhash, address, folded, frame_type, filename, line, function, memory_start, memory_limit, file_offset
		) AS (
			SELECT locations.* FROM locations WHERE id = ANY($1)
			UNION ALL
			SELECT locations.* FROM locations
			JOIN recursive_locations ON recursive_locations.parent_id = locations.id
		)
		SELECT * FROM recursive_locations`
	rows, err = a.reader.Query(ctx, stmt, locationIDs)

	if err != nil {
		return nil, fmt.Errorf("could not get locations: %w", err)
	}

	locations, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.Location])
	if err != nil {
		panic(err)
	}

	// Build unique node lookup.
	nodeLookups := make(map[uuid.UUID]*LocationNode)

	for _, loc := range locations {
		hits := locationHits[loc.ID] // may be zero if not present in samples
		nodeLookups[loc.ID] = &LocationNode{
			Location: loc,
			Hits:     hits,
			Children: []*LocationNode{},
		}
	}

	// Create synthetic roots per executable.
	executableRoots := make(map[uuid.UUID]*LocationNode)
	// Build tree from unique nodes.
	for _, node := range nodeLookups {
		loc := node.Location

		// If there is no valid parent (either ParentID is nil or equals the node's own ID),
		// attach the node to its executable's synthetic root.
		if loc.ParentID == uuid.Nil || loc.ParentID == loc.ID {
			root, exists := executableRoots[loc.ExecutableID]
			if !exists {
				root = &LocationNode{
					Location: nil, // synthetic root
					Hits:     0,
					Children: []*LocationNode{},
				}
				executableRoots[loc.ExecutableID] = root
			}

			if !slices.Contains(root.Children, node) {
				root.Children = append(root.Children, node)
			}
		} else if parentNode, ok := nodeLookups[loc.ParentID]; ok {
			// Otherwise, attach to the parent's children list.
			if !slices.Contains(parentNode.Children, node) {
				parentNode.Children = append(parentNode.Children, node)
			}
		} else {
			// If parent not found, attach to synthetic root.
			root, exists := executableRoots[loc.ExecutableID]
			if !exists {
				root = &LocationNode{
					Location: nil,
					Hits:     0,
					Children: []*LocationNode{},
				}
				executableRoots[loc.ExecutableID] = root
			}

			if !slices.Contains(root.Children, node) {
				root.Children = append(root.Children, node)
			}
		}
	}

	// For each executable tree, propagate hits upward and print.
	for execID, root := range executableRoots {
		rows, _ := a.reader.Query(ctx, "SELECT * FROM executables WHERE id = $1", execID)
		exe, _ := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.Executable])

		root.Executable = exe
		propagateHits(root)
	}

	return executableRoots, nil
}

func propagateHits(node *LocationNode) int {
	if node == nil {
		return 0
	}

	totalHits := node.Hits
	for _, child := range node.Children {
		totalHits += propagateHits(child)
	}

	// Update the node's hits only if it's a real location (not a synthetic root).
	if node.Location != nil {
		node.Hits = totalHits
	}

	return totalHits
}
