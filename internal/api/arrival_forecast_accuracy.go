package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/OneBusAway/vehicle-positions/internal/arrivals"
	"github.com/OneBusAway/vehicle-positions/internal/httpx"
)

// ArrivalForecastAccuracyReader reads forecast accuracy for a requested
// forecast-creation interval.
type ArrivalForecastAccuracyReader interface {
	ListArrivalForecastAccuracy(ctx context.Context, startAt, endAt time.Time) (arrivals.ForecastAccuracyReport, error)
}

// HandleListArrivalForecastAccuracy serves the admin forecast-accuracy report.
// Both query parameters must be RFC 3339 timestamps and define [start_at,end_at).
func HandleListArrivalForecastAccuracy(reader ArrivalForecastAccuracyReader) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		startRaw, endRaw := query.Get("start_at"), query.Get("end_at")
		if startRaw == "" || endRaw == "" {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "start_at and end_at are required RFC 3339 timestamps"})
			return
		}
		startAt, err := time.Parse(time.RFC3339Nano, startRaw)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "start_at must be an RFC 3339 timestamp"})
			return
		}
		endAt, err := time.Parse(time.RFC3339Nano, endRaw)
		if err != nil {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "end_at must be an RFC 3339 timestamp"})
			return
		}
		if !startAt.Before(endAt) {
			httpx.WriteJSON(w, http.StatusBadRequest, map[string]string{"error": "start_at must be before end_at"})
			return
		}

		report, err := reader.ListArrivalForecastAccuracy(r.Context(), startAt.UTC(), endAt.UTC())
		if err != nil {
			slog.Error("arrival forecast accuracy: query report", "start_at", startAt, "end_at", endAt, "error", err)
			httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{"error": "internal server error"})
			return
		}
		httpx.WriteJSON(w, http.StatusOK, report)
	}
}
