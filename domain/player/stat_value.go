package player

import (
	"github.com/google/uuid"
)

type StatValueDto struct {
	PlayerId uuid.UUID
	Name     string
	Value    float64
}
