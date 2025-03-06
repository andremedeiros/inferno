package model

import (
	"time"

	"github.com/google/uuid"
)

type Host struct {
	ID        uuid.UUID
	CreatedAt time.Time
	Hostname  string
}
