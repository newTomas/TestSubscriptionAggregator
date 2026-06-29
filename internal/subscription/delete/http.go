package delete

import (
	"fmt"
	"net/http"
	"subscriptionaggregator/internal/domain"
	"subscriptionaggregator/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	uc *Usecase
}

func NewHandler(uc *Usecase) *Handler {
	return &Handler{uc: uc}
}

// @Summary  Delete subscription
// @Tags     subscriptions
// @Param    id   path  string  true  "subscription ID (UUID)"
// @Success  204  "No Content"
// @Failure  400  {object}  map[string]string
// @Failure  404  {object}  map[string]string
// @Router   /subscriptions/{id} [delete]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in Input
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: invalid id", domain.ErrValidation)) // → 400
		return
	}
	in.ID = id
	if _, err := h.uc.Execute(r.Context(), in); err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.NoContent(w)
}
