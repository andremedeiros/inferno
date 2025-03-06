package model

import "github.com/google/uuid"

type Executable struct {
	ID     uuid.UUID
	HostID uuid.UUID
	Path   string
}
