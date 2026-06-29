package subscription

import (
	"net/http"
	"subscriptionaggregator/internal/subscription/create"
	"subscriptionaggregator/internal/subscription/delete"
	"subscriptionaggregator/internal/subscription/list"
	"subscriptionaggregator/internal/subscription/read"
	"subscriptionaggregator/internal/subscription/totalcost"
	"subscriptionaggregator/internal/subscription/update"

	"github.com/go-chi/chi/v5"
)

func Routes(ucs *Usecases) func(chi.Router) {
	return func(r chi.Router) {
		r.Method(http.MethodPost, "/", create.NewHandler(ucs.Create))
		r.Method(http.MethodGet, "/{id}", read.NewHandler(ucs.Read))
		r.Method(http.MethodPut, "/{id}", update.NewHandler(ucs.Update))
		r.Method(http.MethodDelete, "/{id}", delete.NewHandler(ucs.Delete))
		r.Method(http.MethodGet, "/", list.NewHandler(ucs.List))
		r.Method(http.MethodGet, "/total-cost", totalcost.NewHandler(ucs.TotalCost))
	}
}
