package create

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
	sub, err := domain.NewSubscription(in.ServiceName, in.Price, in.UserId, in.StartDate.Time(), in.EndDate.TimePtr())
	if err != nil {
		return Output{}, fmt.Errorf("new subscription: %w", err)
	}

	if err := s.subscriptionRepo.Create(ctx, sub); err != nil {
		return Output{}, fmt.Errorf("create new subscription in repository: %w", err)
	}

	return Output{ID: sub.ID}, nil
}
