package domain

import (
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Subscription struct {
	ID          uuid.UUID
	ServiceName string    `validate:"required,max=64"`
	Price       int       `validate:"min=0,max=2147483647"`
	UserId      uuid.UUID `validate:"required"`
	StartDate   time.Time `validate:"required"`
	EndDate     *time.Time
}

var validate = validator.New(validator.WithRequiredStructEnabled())

func NewSubscriptionWithID(id uuid.UUID, serviceName string, price int, userId uuid.UUID, startDate time.Time, endDate *time.Time) (Subscription, error) {
	return newSubscription(id, serviceName, price, userId, startDate, endDate)
}

func NewSubscription(serviceName string, price int, userId uuid.UUID, startDate time.Time, endDate *time.Time) (Subscription, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Subscription{}, fmt.Errorf("uuidv7 generator: %w", err)
	}

	return newSubscription(id, serviceName, price, userId, startDate, endDate)
}

func newSubscription(id uuid.UUID, serviceName string, price int, userId uuid.UUID, startDate time.Time, endDate *time.Time) (Subscription, error) {
	sub := Subscription{
		ID:          id,
		ServiceName: serviceName,
		Price:       price,
		UserId:      userId,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := validate.Struct(sub); err != nil {
		return Subscription{}, fmt.Errorf("%w: %v", ErrValidation, err)
	}

	if endDate != nil && endDate.Before(startDate) {
		return Subscription{}, fmt.Errorf("%w: end_date must not be before start_date", ErrValidation)
	}

	return sub, nil
}
