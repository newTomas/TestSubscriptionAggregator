package list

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

func (s *Usecase) Execute(ctx context.Context, in Input) ([]Output, error) {
	list, err := s.subscriptionRepo.List(ctx, in.UserId, in.ServiceName)
	if err != nil {
		return nil, fmt.Errorf("list subscriptions in repository: %w", err)
	}

	out := make([]Output, 0, len(list))
	for _, sub := range list {
		out = append(out, Output{
			ID:          sub.ID,
			ServiceName: sub.ServiceName,
			Price:       sub.Price,
			UserId:      sub.UserId,
			StartDate:   apitypes.NewMonthYear(sub.StartDate),
			EndDate:     apitypes.NewMonthYearPtr(sub.EndDate),
		})
	}

	return out, nil
}
