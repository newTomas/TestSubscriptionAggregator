package read

import (
	"context"
	"fmt"
	"subscriptionaggregator/internal/adapter/repository"
	"subscriptionaggregator/internal/apitypes"
)

type Usecase struct {
	subscriptionRepo *repository.SubscriptionRepo
}

func New(subscriptionRepo *repository.SubscriptionRepo) *Usecase {
	return &Usecase{subscriptionRepo: subscriptionRepo}
}

func (s *Usecase) Execute(ctx context.Context, in Input) (Output, error) {
	sub, err := s.subscriptionRepo.Read(ctx, in.ID)
	if err != nil {
		return Output{}, fmt.Errorf("read subscription in repository: %w", err)
	}

	return Output{
		ID:          sub.ID,
		ServiceName: sub.ServiceName,
		Price:       sub.Price,
		UserId:      sub.UserId,
		StartDate:   apitypes.NewMonthYear(sub.StartDate),
		EndDate:     apitypes.NewMonthYearPtr(sub.EndDate),
	}, nil
}
