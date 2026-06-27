package update

import (
	"subscriptionaggregator/internal/apitypes"

	"github.com/google/uuid"
)

type Output struct {
	ID uuid.UUID `json:"id"`
}

type Input struct {
	ID          uuid.UUID           `json:"id"`
	ServiceName string              `json:"service_name"`
	Price       int                 `json:"price"`
	UserId      uuid.UUID           `json:"user_id"`
	StartDate   apitypes.MonthYear  `json:"start_date"`
	EndDate     *apitypes.MonthYear `json:"end_date"`
}
