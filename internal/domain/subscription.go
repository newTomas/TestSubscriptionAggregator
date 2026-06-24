package domain

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID  `json:"id"`
	ServiceName string     `json:"service_name" validate:"required,min=3,max=64"`
	Price       int        `json:"price" validate:"min=0"`
	UserId      uuid.UUID  `json:"user_id" validate:"required"`
	StartDate   time.Time  `json:"start_date" validate:"required"`
	EndDate     *time.Time `json:"end_date"`
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func NewSubscription(serviceName string, price int, userId uuid.UUID, startDate time.Time, endDate *time.Time) (Subscription, error) {
	sub := Subscription{
		ID:          uuid.New(),
		ServiceName: serviceName,
		Price:       price,
		UserId:      userId,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := validate.Struct(sub); err != nil {
		return Subscription{}, fmt.Errorf("Validate: %w", err)
	}

	return sub, nil
}
