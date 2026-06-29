package update

import (
	"subscriptionaggregator/internal/apitypes"

	"github.com/google/uuid"
)

type Output struct {
	ID uuid.UUID `json:"id" swaggertype:"string" format:"uuid"`
}

type Input struct {
	ID          uuid.UUID           `json:"-"`
	ServiceName string              `json:"service_name"`
	Price       int                 `json:"price"`
	UserId      uuid.UUID           `json:"user_id" swaggertype:"string" format:"uuid"`
	StartDate   apitypes.MonthYear  `json:"start_date" swaggertype:"string" example:"07-2025"`
	EndDate     *apitypes.MonthYear `json:"end_date" swaggertype:"string" example:"12-2025"`
}
