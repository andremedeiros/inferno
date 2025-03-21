package service

import (
	"github.com/google/uuid"

	"github.com/andremedeiros/inferno/internal/model"
)

type LocationNode struct {
	Location   *model.Location   `json:"location,omitempty"`
	Hits       int               `json:"hits"`
	Children   []*LocationNode   `json:"children,omitempty"`
	Executable *model.Executable `json:"executable,omitempty"`
}

type Sample struct {
	ExecutableID uuid.UUID `json:"executableId"`
	LocationID   uuid.UUID `json:"locationId"`
	Hits         int       `json:"hits"`
}
