package delete

import (
	"context"
	"fmt"
	"subscriptionaggregator/internal/adapter/repository"
)

type Usecase struct {
	subscriptionRepo *repository.SubscriptionRepo
}

func New(subscriptionRepo *repository.SubscriptionRepo) *Usecase {
	return &Usecase{subscriptionRepo: subscriptionRepo}
}

func (s *Usecase) Execute(ctx context.Context, in Input) (Output, error) {
	if err := s.subscriptionRepo.Delete(ctx, in.ID); err != nil {
		return Output{}, fmt.Errorf("delete subscription in repository: %w", err)
	}

	return Output{}, nil
}
