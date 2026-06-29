package update

import (
	"encoding/json"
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

// @Summary  Update subscription
// @Tags     subscriptions
// @Accept   json
// @Produce  json
// @Param    id     path      string        true  "subscription ID (UUID)"
// @Param    input  body      update.Input  true  "subscription data"
// @Success  200    {object}  update.Output
// @Failure  400    {object}  map[string]string
// @Failure  404    {object}  map[string]string
// @Router   /subscriptions/{id} [put]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in Input
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: invalid id", domain.ErrValidation))
		return
	}
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: invalid body", domain.ErrValidation))
		return
	}
	in.ID = id
	out, err := h.uc.Execute(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
