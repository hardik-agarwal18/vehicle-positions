package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/OneBusAway/vehicle-positions/internal/arrivals"
	"github.com/stretchr/testify/require"
)

type testArrivalForecastAccuracyReader struct {
	report arrivals.ForecastAccuracyReport
	err    error
	calls  int
	start  time.Time
	end    time.Time
}

func (r *testArrivalForecastAccuracyReader) ListArrivalForecastAccuracy(
	_ context.Context,
	startAt, endAt time.Time,
) (arrivals.ForecastAccuracyReport, error) {
	r.calls++
	r.start = startAt
	r.end = endAt
	return r.report, r.err
}

func TestHandleListArrivalForecastAccuracy_Success(t *testing.T) {
	startAt := time.Date(2026, 12, 1, 5, 30, 0, 0, time.FixedZone("IST", 19800))
	endAt := startAt.Add(24 * time.Hour)

	reader := &testArrivalForecastAccuracyReader{
		report: arrivals.ForecastAccuracyReport{
			StartAt: startAt.UTC(),
			EndAt:   endAt.UTC(),
			Buckets: []arrivals.ForecastAccuracyBucket{
				{
					HorizonBucket:              0,
					HorizonLabel:               "<5m",
					TotalForecasts:             5,
					ObservedForecasts:          3,
					PendingForecasts:           1,
					UnobservedForecasts:        1,
					MAESeconds:                 float64Ptr(120),
					MedianAbsoluteErrorSeconds: float64Ptr(120),
					P90AbsoluteErrorSeconds:    float64Ptr(168),
					MeanSignedBiasSeconds:      float64Ptr(40),
				},
			},
		},
	}

	query := url.Values{}
	query.Set("start_at", startAt.Format(time.RFC3339Nano))
	query.Set("end_at", endAt.Format(time.RFC3339Nano))

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/arrivals/accuracy?"+query.Encode(),
		nil,
	)
	recorder := httptest.NewRecorder()

	HandleListArrivalForecastAccuracy(reader).ServeHTTP(recorder, req)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Equal(t, 1, reader.calls)
	require.Equal(t, startAt.UTC(), reader.start)
	require.Equal(t, endAt.UTC(), reader.end)

	var got arrivals.ForecastAccuracyReport
	require.NoError(t, json.NewDecoder(recorder.Body).Decode(&got))

	require.Equal(t, reader.report, got)
	require.Equal(t, "application/json", recorder.Header().Get("Content-Type"))
}

func TestHandleListArrivalForecastAccuracy_InvalidRange(t *testing.T) {
	validStart := "2026-12-01T00:00:00Z"
	validEnd := "2026-12-02T00:00:00Z"

	tests := []struct {
		name  string
		query string
	}{
		{
			name:  "missing parameters",
			query: "",
		},
		{
			name:  "missing start",
			query: "end_at=" + validEnd,
		},
		{
			name:  "missing end",
			query: "start_at=" + validStart,
		},
		{
			name:  "invalid start",
			query: "start_at=not-a-date&end_at=" + validEnd,
		},
		{
			name:  "invalid end",
			query: "start_at=" + validStart + "&end_at=not-a-date",
		},
		{
			name: "equal timestamps",
			query: "start_at=" + validStart +
				"&end_at=" + validStart,
		},
		{
			name: "reversed timestamps",
			query: "start_at=" + validEnd +
				"&end_at=" + validStart,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			reader := &testArrivalForecastAccuracyReader{}

			req := httptest.NewRequest(
				http.MethodGet,
				"/api/v1/admin/arrivals/accuracy?"+tc.query,
				nil,
			)
			recorder := httptest.NewRecorder()

			HandleListArrivalForecastAccuracy(reader).ServeHTTP(recorder, req)

			require.Equal(t, http.StatusBadRequest, recorder.Code)
			require.Zero(t, reader.calls)

			var response map[string]string
			require.NoError(t, json.NewDecoder(recorder.Body).Decode(&response))
			require.NotEmpty(t, response["error"])
		})
	}
}

func TestHandleListArrivalForecastAccuracy_ReaderError(t *testing.T) {
	reader := &testArrivalForecastAccuracyReader{
		err: errors.New("database unavailable"),
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/api/v1/admin/arrivals/accuracy?start_at=2026-12-01T00:00:00Z&end_at=2026-12-02T00:00:00Z",
		nil,
	)
	recorder := httptest.NewRecorder()

	HandleListArrivalForecastAccuracy(reader).ServeHTTP(recorder, req)

	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	require.Equal(t, 1, reader.calls)

	var response map[string]string
	require.NoError(t, json.NewDecoder(recorder.Body).Decode(&response))
	require.Equal(t, "internal server error", response["error"])
}

func float64Ptr(value float64) *float64 {
	return &value
}
