package totalcost

import (
	"subscriptionaggregator/internal/apitypes"

	"github.com/google/uuid"
)

type Output struct {
	TotalCost int64 `json:"total_cost"`
}

type Input struct {
	From        apitypes.MonthYear
	To          apitypes.MonthYear
	UserId      *uuid.UUID
	ServiceName *string
}
