package main

import (
	"context"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"

	"github.com/andremedeiros/inferno/internal/cmdutil"
	"github.com/andremedeiros/inferno/internal/model"
)

type sample struct {
	ExecutableID uuid.UUID
	LocationID   uuid.UUID
	Hits         int
}

type locationNode struct {
	Location *model.Location
	Hits     int
	Children []*locationNode
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := godotenv.Load(); err != nil {
		panic(err)
	}

	reader, err := cmdutil.DatabasePool(ctx, os.Getenv("DATABASE_READER_URL"))
	if err != nil {
		panic(err)
	}
	defer reader.Close()

	// Query samples and aggregate hits.
	rows, err := reader.Query(ctx, `
		SELECT executable_id, location_id, SUM(hits) AS hits
		FROM samples
		GROUP BY executable_id, location_id
		ORDER BY executable_id`)
	if err != nil {
		panic(err)
	}
	samples, err := pgx.CollectRows(rows, pgx.RowToStructByName[sample])
	if err != nil {
		panic(err)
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
	rows, err = reader.Query(ctx, stmt, locationIDs)
	if err != nil {
		panic(err)
	}
	locations, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[model.Location])
	if err != nil {
		panic(err)
	}

	// Build unique node lookup.
	nodeLookups := make(map[uuid.UUID]*locationNode)
	for _, loc := range locations {
		hits := locationHits[loc.ID] // may be zero if not present in samples
		nodeLookups[loc.ID] = &locationNode{
			Location: loc,
			Hits:     hits,
			Children: []*locationNode{},
		}
	}

	// Create synthetic roots per executable.
	executableRoots := make(map[uuid.UUID]*locationNode)
	// Build tree from unique nodes.
	for _, node := range nodeLookups {
		loc := node.Location
		// If there is no valid parent (either ParentID is nil or equals the node's own ID),
		// attach the node to its executable's synthetic root.
		if loc.ParentID == uuid.Nil || loc.ParentID == loc.ID {
			root, exists := executableRoots[loc.ExecutableID]
			if !exists {
				root = &locationNode{
					Location: nil, // synthetic root
					Hits:     0,
					Children: []*locationNode{},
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
				root = &locationNode{
					Location: nil,
					Hits:     0,
					Children: []*locationNode{},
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
		rows, _ := reader.Query(ctx, "SELECT * FROM executables WHERE id = $1", execID)
		exe, _ := pgx.CollectOneRow(rows, pgx.RowToAddrOfStructByName[model.Executable])

		fmt.Printf("Executable: %s\n", exe.Path)
		propagateHits(root)
		printNode(root, 0)
		fmt.Println(strings.Repeat("=", 40))
	}
}

// propagateHits recursively sums the hits from children upward.
func propagateHits(node *locationNode) int {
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

func printNode(node *locationNode, depth int) {
	indent := strings.Repeat("|   ", depth)
	if node.Location == nil {
		fmt.Printf("%s<root>\n", indent)
	} else {
		fmt.Printf("%s%s:%d hits:%d\n", indent, node.Location.Function, node.Location.Line, node.Hits)
	}

	// Sort children by hits (highest first).
	sort.Slice(node.Children, func(i, j int) bool {
		return node.Children[i].Hits > node.Children[j].Hits
	})

	for _, child := range node.Children {
		printNode(child, depth+1)
	}
}
