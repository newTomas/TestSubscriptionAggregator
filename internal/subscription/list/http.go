package list

import (
	"fmt"
	"net/http"
	"subscriptionaggregator/internal/domain"
	"subscriptionaggregator/internal/httpx"

	"github.com/google/uuid"
)

type Handler struct {
	uc *Usecase
}

func NewHandler(uc *Usecase) *Handler {
	return &Handler{uc: uc}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in Input
	q := r.URL.Query()

	userId, err := uuid.Parse(q.Get("user_id"))
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: invalid user_id", domain.ErrValidation))
		return
	}
	in.UserId = userId

	if s := q.Get("service_name"); s != "" {
		in.ServiceName = &s
	}

	out, err := h.uc.Execute(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
