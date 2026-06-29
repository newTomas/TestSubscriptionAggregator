package create

import (
	"encoding/json"
	"fmt"
	"net/http"
	"subscriptionaggregator/internal/domain"
	"subscriptionaggregator/internal/httpx"
)

type Handler struct {
	uc *Usecase
}

func NewHandler(uc *Usecase) *Handler {
	return &Handler{uc: uc}
}

// @Summary  Create subscription
// @Tags     subscriptions
// @Accept   json
// @Produce  json
// @Param    input  body      create.Input  true  "subscription data"
// @Success  201    {object}  create.Output
// @Failure  400    {object}  map[string]string
// @Failure  409    {object}  map[string]string
// @Router   /subscriptions [post]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in Input
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: invalid body", domain.ErrValidation))
		return
	}
	out, err := h.uc.Execute(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, out)
}
