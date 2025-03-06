package model

import (
	"time"

	"github.com/google/uuid"
)

type Profile struct {
	ID          uuid.UUID
	HostID      uuid.UUID
	CreatedAt   time.Time
	PeriodNanos int
}
