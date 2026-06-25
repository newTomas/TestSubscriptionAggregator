package domain

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID
	ServiceName string    `validate:"required,min=3,max=64"`
	Price       int       `validate:"min=0"`
	UserId      uuid.UUID `validate:"required"`
	StartDate   time.Time `validate:"required"`
	EndDate     *time.Time
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func NewSubscription(serviceName string, price int, userId uuid.UUID, startDate time.Time, endDate *time.Time) (Subscription, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Subscription{}, fmt.Errorf("uuidv7 generator: %w", err)
	}

	sub := Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       price,
		UserId:      userId,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := validate.Struct(sub); err != nil {
		return Subscription{}, fmt.Errorf("validate: %w", err)
	}

	return sub, nil
}
