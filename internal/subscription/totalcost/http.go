package totalcost

import (
	"fmt"
	"net/http"
	"subscriptionaggregator/internal/apitypes"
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

// @Summary      Total subscriptions cost for a period
// @Description  Sums the monthly price of all subscriptions active during [from, to]. A subscription is active if it started on or before `to` and has no end date or ends on or after `from`. Filters by user_id and service_name are optional.
// @Tags         subscriptions
// @Produce      json
// @Param    from          query     string  true   "period start (MM-YYYY)"
// @Param    to            query     string  true   "period end (MM-YYYY)"
// @Param    user_id       query     string  false  "filter by user ID (UUID)"
// @Param    service_name  query     string  false  "filter by service name"
// @Success  200           {object}  totalcost.Output
// @Failure  400           {object}  map[string]string
// @Router   /subscriptions/total-cost [get]
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var in Input
	q := r.URL.Query()

	from, err := apitypes.ParseMonthYear(q.Get("from"))
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: from %v", domain.ErrValidation, err))
		return
	}
	in.From = from

	to, err := apitypes.ParseMonthYear(q.Get("to"))
	if err != nil {
		httpx.WriteError(w, fmt.Errorf("%w: to %v", domain.ErrValidation, err))
		return
	}
	in.To = to

	if s := q.Get("service_name"); s != "" {
		in.ServiceName = &s
	}

	if s := q.Get("user_id"); s != "" {
		uid, err := uuid.Parse(s)
		if err != nil {
			httpx.WriteError(w, fmt.Errorf("%w: invalid user_id", domain.ErrValidation))
			return
		}
		in.UserId = &uid
	}

	out, err := h.uc.Execute(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, out)
}
