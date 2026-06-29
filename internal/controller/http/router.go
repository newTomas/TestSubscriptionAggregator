package http

import (
	"net/http"
	"subscriptionaggregator/internal/subscription"

	_ "subscriptionaggregator/docs"

	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// @title       Subscriptions Aggregator API
// @version     1.0
// @description REST subscription aggregator.
// @host        localhost:8080
// @BasePath    /api/v1
func Router(subscriptionUCs *subscription.Usecases) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)

	r.Get("/live", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Route("/api", func(r chi.Router) {
		r.Route("/v1", func(r chi.Router) {
			r.Route("/subscriptions", subscription.Routes(subscriptionUCs))
		})
	})

	return r
}
