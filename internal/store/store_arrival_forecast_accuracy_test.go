package store_test

import (
	"context"
	"testing"
	"time"

	"github.com/OneBusAway/vehicle-positions/internal/arrivals"
	"github.com/stretchr/testify/require"
)

func TestListArrivalForecastAccuracy_AggregatesByHorizon(t *testing.T) {
	fx := newLearnFixture(t)
	ctx := context.Background()

	startAt := fx.dayAgo.Add(-3 * time.Hour)
	endAt := startAt.Add(2 * time.Hour)

	tripID := fx.ended(
		"T1",
		startAt.Add(-time.Hour),
		endAt.Add(time.Hour),
	)

	// Three observed forecasts in bucket 0 have signed errors:
	// +60, -120, and +180 seconds.
	// Their absolute errors are 60, 120, and 180 seconds.
	firstPrediction := startAt.Add(time.Hour)
	secondPrediction := startAt.Add(70 * time.Minute)
	thirdPrediction := startAt.Add(80 * time.Minute)

	samples := []arrivals.ForecastSample{
		{
			TripID:             tripID,
			StopID:             "ST1",
			StopSequence:       1,
			HorizonBucket:      0,
			ForecastedAt:       startAt.Add(10 * time.Minute),
			PredictedArrivalAt: firstPrediction,
			HorizonSeconds:     300,
		},
		{
			TripID:             tripID,
			StopID:             "ST2",
			StopSequence:       2,
			HorizonBucket:      0,
			ForecastedAt:       startAt.Add(15 * time.Minute),
			PredictedArrivalAt: secondPrediction,
			HorizonSeconds:     300,
		},
		{
			TripID:             tripID,
			StopID:             "ST3",
			StopSequence:       3,
			HorizonBucket:      0,
			ForecastedAt:       startAt.Add(20 * time.Minute),
			PredictedArrivalAt: thirdPrediction,
			HorizonSeconds:     300,
		},
		{
			// Pending forecast in bucket 0.
			TripID:             tripID,
			StopID:             "ST4",
			StopSequence:       4,
			HorizonBucket:      0,
			ForecastedAt:       startAt.Add(25 * time.Minute),
			PredictedArrivalAt: startAt.Add(90 * time.Minute),
			HorizonSeconds:     300,
		},
		{
			// Unobserved forecast in bucket 0.
			TripID:             tripID,
			StopID:             "ST5",
			StopSequence:       5,
			HorizonBucket:      0,
			ForecastedAt:       startAt.Add(30 * time.Minute),
			PredictedArrivalAt: startAt.Add(95 * time.Minute),
			HorizonSeconds:     300,
		},
		{
			// Bucket 1 has a pending forecast but no observed outcomes.
			TripID:             tripID,
			StopID:             "ST6",
			StopSequence:       6,
			HorizonBucket:      1,
			ForecastedAt:       startAt.Add(35 * time.Minute),
			PredictedArrivalAt: startAt.Add(100 * time.Minute),
			HorizonSeconds:     600,
		},
		{
			// Bucket 2 has an unobserved forecast but no observed outcomes.
			TripID:             tripID,
			StopID:             "ST7",
			StopSequence:       7,
			HorizonBucket:      2,
			ForecastedAt:       startAt.Add(40 * time.Minute),
			PredictedArrivalAt: startAt.Add(110 * time.Minute),
			HorizonSeconds:     1200,
		},
	}

	require.NoError(t, fx.store.SaveArrivalForecasts(ctx, samples))

	markForecastObserved(t, fx, tripID, 1, 0, firstPrediction.Add(-60*time.Second))
	markForecastObserved(t, fx, tripID, 2, 0, secondPrediction.Add(120*time.Second))
	markForecastObserved(t, fx, tripID, 3, 0, thirdPrediction.Add(-180*time.Second))

	markForecastUnobserved(t, fx, tripID, 5, 0)
	markForecastUnobserved(t, fx, tripID, 7, 2)

	report, err := fx.store.ListArrivalForecastAccuracy(ctx, startAt, endAt)
	require.NoError(t, err)

	require.Equal(t, startAt.UTC(), report.StartAt)
	require.Equal(t, endAt.UTC(), report.EndAt)

	// The query must return all five horizon buckets, including empty ones.
	require.Len(t, report.Buckets, 5)

	require.Equal(t, []string{
		"<5m",
		"5–10m",
		"10–20m",
		"20–40m",
		"≥40m",
	}, []string{
		report.Buckets[0].HorizonLabel,
		report.Buckets[1].HorizonLabel,
		report.Buckets[2].HorizonLabel,
		report.Buckets[3].HorizonLabel,
		report.Buckets[4].HorizonLabel,
	})

	bucket0 := report.Buckets[0]

	require.EqualValues(t, 0, bucket0.HorizonBucket)
	require.EqualValues(t, 5, bucket0.TotalForecasts)
	require.EqualValues(t, 3, bucket0.ObservedForecasts)
	require.EqualValues(t, 1, bucket0.PendingForecasts)
	require.EqualValues(t, 1, bucket0.UnobservedForecasts)

	// MAE = (60 + 120 + 180) / 3 = 120.
	require.NotNil(t, bucket0.MAESeconds)
	require.InDelta(t, 120, *bucket0.MAESeconds, 1e-9)

	// Median absolute error = 120.
	require.NotNil(t, bucket0.MedianAbsoluteErrorSeconds)
	require.InDelta(t, 120, *bucket0.MedianAbsoluteErrorSeconds, 1e-9)

	// PostgreSQL PERCENTILE_CONT(0.9) interpolates to 168.
	require.NotNil(t, bucket0.P90AbsoluteErrorSeconds)
	require.InDelta(t, 168, *bucket0.P90AbsoluteErrorSeconds, 1e-9)

	// Mean signed bias = (60 - 120 + 180) / 3 = 40.
	require.NotNil(t, bucket0.MeanSignedBiasSeconds)
	require.InDelta(t, 40, *bucket0.MeanSignedBiasSeconds, 1e-9)

	// Bucket 1 contains only a pending forecast.
	require.EqualValues(t, 1, report.Buckets[1].TotalForecasts)
	require.EqualValues(t, 0, report.Buckets[1].ObservedForecasts)
	require.EqualValues(t, 1, report.Buckets[1].PendingForecasts)

	// Bucket 2 contains only an unobserved forecast.
	require.EqualValues(t, 1, report.Buckets[2].TotalForecasts)
	require.EqualValues(t, 0, report.Buckets[2].ObservedForecasts)
	require.EqualValues(t, 1, report.Buckets[2].UnobservedForecasts)

	// Buckets 3 and 4 have no forecasts.
	for _, bucket := range report.Buckets[3:] {
		require.Zero(t, bucket.TotalForecasts)
		require.Zero(t, bucket.ObservedForecasts)
		require.Zero(t, bucket.PendingForecasts)
		require.Zero(t, bucket.UnobservedForecasts)
	}

	// Every bucket without observations must return nil metrics,
	// not misleading zero-second errors.
	for _, bucket := range report.Buckets[1:] {
		require.Nil(t, bucket.MAESeconds)
		require.Nil(t, bucket.MedianAbsoluteErrorSeconds)
		require.Nil(t, bucket.P90AbsoluteErrorSeconds)
		require.Nil(t, bucket.MeanSignedBiasSeconds)
	}
}

func TestListArrivalForecastAccuracy_UsesHalfOpenTimeRange(t *testing.T) {
	fx := newLearnFixture(t)
	ctx := context.Background()

	startAt := fx.dayAgo.Add(-3 * time.Hour)
	endAt := startAt.Add(time.Hour)

	tripID := fx.ended(
		"T1",
		startAt.Add(-time.Hour),
		endAt.Add(time.Hour),
	)

	samples := []arrivals.ForecastSample{
		{
			TripID:             tripID,
			StopID:             "BEFORE",
			StopSequence:       1,
			HorizonBucket:      0,
			ForecastedAt:       startAt.Add(-time.Second),
			PredictedArrivalAt: startAt.Add(5 * time.Minute),
			HorizonSeconds:     300,
		},
		{
			// start_at is inclusive.
			TripID:             tripID,
			StopID:             "START",
			StopSequence:       2,
			HorizonBucket:      0,
			ForecastedAt:       startAt,
			PredictedArrivalAt: startAt.Add(5 * time.Minute),
			HorizonSeconds:     300,
		},
		{
			// A forecast immediately before end_at is included.
			TripID:             tripID,
			StopID:             "INSIDE",
			StopSequence:       3,
			HorizonBucket:      0,
			ForecastedAt:       endAt.Add(-time.Second),
			PredictedArrivalAt: endAt.Add(5 * time.Minute),
			HorizonSeconds:     300,
		},
		{
			// end_at is exclusive.
			TripID:             tripID,
			StopID:             "END",
			StopSequence:       4,
			HorizonBucket:      0,
			ForecastedAt:       endAt,
			PredictedArrivalAt: endAt.Add(5 * time.Minute),
			HorizonSeconds:     300,
		},
	}

	require.NoError(t, fx.store.SaveArrivalForecasts(ctx, samples))

	report, err := fx.store.ListArrivalForecastAccuracy(ctx, startAt, endAt)
	require.NoError(t, err)
	require.Len(t, report.Buckets, 5)

	// Only the forecasts at start_at and end_at - 1 second are counted.
	require.EqualValues(t, 2, report.Buckets[0].TotalForecasts)
	require.EqualValues(t, 2, report.Buckets[0].PendingForecasts)
	require.Zero(t, report.Buckets[0].ObservedForecasts)
	require.Zero(t, report.Buckets[0].UnobservedForecasts)

	for _, bucket := range report.Buckets[1:] {
		require.Zero(t, bucket.TotalForecasts)
	}
}

func markForecastObserved(
	t *testing.T,
	fx learnFixture,
	tripID int64,
	stopSequence int32,
	horizonBucket int16,
	actualAt time.Time,
) {
	t.Helper()

	tag, err := fx.store.Pool().Exec(
		context.Background(),
		`
		UPDATE arrival_forecasts
		SET outcome_status = 'observed',
		    actual_arrival_at = $4,
		    outcome_checked_at = now()
		WHERE trip_id = $1
		  AND stop_sequence = $2
		  AND horizon_bucket = $3
		`,
		tripID,
		stopSequence,
		horizonBucket,
		actualAt,
	)
	require.NoError(t, err)
	require.EqualValues(t, 1, tag.RowsAffected())
}

func markForecastUnobserved(
	t *testing.T,
	fx learnFixture,
	tripID int64,
	stopSequence int32,
	horizonBucket int16,
) {
	t.Helper()

	tag, err := fx.store.Pool().Exec(
		context.Background(),
		`
		UPDATE arrival_forecasts
		SET outcome_status = 'unobserved',
		    outcome_checked_at = now()
		WHERE trip_id = $1
		  AND stop_sequence = $2
		  AND horizon_bucket = $3
		`,
		tripID,
		stopSequence,
		horizonBucket,
	)
	require.NoError(t, err)
	require.EqualValues(t, 1, tag.RowsAffected())
}
