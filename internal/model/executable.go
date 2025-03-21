package model

import "github.com/google/uuid"

type Executable struct {
	ID     uuid.UUID `json:"id"`
	HostID uuid.UUID `json:"hostId"`
	Path   string    `json:"path"`
}
