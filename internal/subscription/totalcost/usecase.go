package totalcost

import (
	"context"
	"fmt"
	"subscriptionaggregator/internal/adapter/repository"
	"subscriptionaggregator/internal/domain"
)

type Usecase struct {
	subscriptionRepo *repository.SubscriptionRepo
}

func New(subscriptionRepo *repository.SubscriptionRepo) *Usecase {
	return &Usecase{subscriptionRepo: subscriptionRepo}
}

func (s *Usecase) Execute(ctx context.Context, in Input) (Output, error) {
	from := in.From.Time()
	to := in.To.Time()
	if from.After(to) {
		return Output{}, fmt.Errorf("%w: `from` must be before or equal to `to`", domain.ErrValidation)
	}

	totalCost, err := s.subscriptionRepo.TotalCost(ctx, from, to, in.UserId, in.ServiceName)
	if err != nil {
		return Output{}, fmt.Errorf("calculate total cost in repository: %w", err)
	}

	return Output{
		TotalCost: totalCost,
	}, nil
}
