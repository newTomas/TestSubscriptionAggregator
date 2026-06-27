package delete

import (
	"github.com/google/uuid"
)

type Output struct{}

type Input struct {
	ID uuid.UUID
}
