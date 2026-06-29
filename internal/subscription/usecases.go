package subscription

import (
	"subscriptionaggregator/internal/adapter/repository"
	"subscriptionaggregator/internal/subscription/create"
	"subscriptionaggregator/internal/subscription/delete"
	"subscriptionaggregator/internal/subscription/list"
	"subscriptionaggregator/internal/subscription/read"
	"subscriptionaggregator/internal/subscription/totalcost"
	"subscriptionaggregator/internal/subscription/update"
)

type Usecases struct {
	Create    *create.Usecase
	Read      *read.Usecase
	Update    *update.Usecase
	Delete    *delete.Usecase
	List      *list.Usecase
	TotalCost *totalcost.Usecase
}

func NewUsecases(repo *repository.SubscriptionRepo) *Usecases {
	return &Usecases{
		Create:    create.New(repo),
		Read:      read.New(repo),
		Update:    update.New(repo),
		Delete:    delete.New(repo),
		List:      list.New(repo),
		TotalCost: totalcost.New(repo),
	}
}
