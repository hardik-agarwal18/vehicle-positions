package store

import (
	"context"
	"fmt"
	"time"

	"github.com/OneBusAway/vehicle-positions/internal/arrivals"
	"github.com/OneBusAway/vehicle-positions/internal/store/db"
	"github.com/jackc/pgx/v5/pgtype"
)

// ArrivalForecastAccuracyLister reads captured arrival forecast accuracy for
// forecasts created in the half-open time range [startAt, endAt).
type ArrivalForecastAccuracyLister interface {
	ListArrivalForecastAccuracy(ctx context.Context, startAt, endAt time.Time) (arrivals.ForecastAccuracyReport, error)
}

var _ ArrivalForecastAccuracyLister = (*Store)(nil)

// ListArrivalForecastAccuracy groups observed forecast errors by their
// original prediction horizon. Positive signed bias means the predicted
// arrival was later than the observed arrival; negative means it was early.
func (s *Store) ListArrivalForecastAccuracy(ctx context.Context, startAt, endAt time.Time) (arrivals.ForecastAccuracyReport, error) {
	report := arrivals.ForecastAccuracyReport{
		StartAt: startAt.UTC(),
		EndAt:   endAt.UTC(),
		Buckets: make([]arrivals.ForecastAccuracyBucket, 0, 5),
	}
	rows, err := s.queries.ListArrivalForecastAccuracy(ctx, db.ListArrivalForecastAccuracyParams{
		StartAt: pgtype.Timestamptz{Time: startAt, Valid: true},
		EndAt:   pgtype.Timestamptz{Time: endAt, Valid: true},
	})
	if err != nil {
		return arrivals.ForecastAccuracyReport{}, fmt.Errorf("list arrival forecast accuracy: %w", err)
	}
	for _, row := range rows {
		report.Buckets = append(report.Buckets, arrivals.ForecastAccuracyBucket{
			HorizonBucket:       row.HorizonBucket,
			HorizonLabel:        arrivals.ForecastHorizonLabel(row.HorizonBucket),
			TotalForecasts:      row.TotalForecasts,
			ObservedForecasts:   row.ObservedForecasts,
			PendingForecasts:    row.PendingForecasts,
			UnobservedForecasts: row.UnobservedForecasts,
			MAESeconds: accuracyMetric(
				row.MeanAbsoluteErrorSeconds,
				row.ObservedForecasts,
			),
			MedianAbsoluteErrorSeconds: accuracyMetric(
				row.MedianAbsoluteErrorSeconds,
				row.ObservedForecasts,
			),
			P90AbsoluteErrorSeconds: accuracyMetric(
				row.P90AbsoluteErrorSeconds,
				row.ObservedForecasts,
			),
			MeanSignedBiasSeconds: accuracyMetric(
				row.MeanSignedBiasSeconds,
				row.ObservedForecasts,
			),
		})
	}
	return report, nil
}

func accuracyMetric(value float64, observedForecasts int64) *float64 {
	if observedForecasts == 0 {
		return nil
	}

	result := value
	return &result
}
