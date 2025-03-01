package model

import "github.com/google/uuid"

type CalculatedLocation struct {
	Location
	Binary
	TimeSpent uint64
}

type CalculatedLocations map[uuid.UUID]CalculatedLocation

type CalculatedLocationNode struct {
	Location CalculatedLocation
	Children []CalculatedLocationNode
}
