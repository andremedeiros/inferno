package model

import "github.com/google/uuid"

type Sample struct {
	ID           uuid.UUID
	ProfileID    uuid.UUID
	ExecutableID uuid.UUID
	LocationID   uuid.UUID
	ContainerID  string
	ThreadName   string
	PID          int
	Hits         int
}
