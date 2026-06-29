package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"subscriptionaggregator/internal/domain"
)

func WriteError(w http.ResponseWriter, err error) {
	var status int
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrAlreadyExists):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrValidation):
		status = http.StatusBadRequest
	default:
		// Unmapped errors wrap internal/pgx details — log them, don't leak to the client.
		slog.Error("unhandled error", "error", err)
		JSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
		return
	}
	JSON(w, status, map[string]string{"error": err.Error()})
}

func JSON(w http.ResponseWriter, status int, v any) {
	buf, err := json.Marshal(v)
	if err != nil {
		slog.Error("marshal response", "error", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(buf); err != nil {
		slog.Warn("write response", "error", err)
	}
}

func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}
