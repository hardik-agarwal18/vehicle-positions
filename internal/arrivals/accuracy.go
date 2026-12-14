package arrivals

import "time"

// ForecastAccuracyReport summarizes captured forecasts created during the
// half-open interval [StartAt, EndAt).
type ForecastAccuracyReport struct {
	StartAt time.Time                `json:"start_at"`
	EndAt   time.Time                `json:"end_at"`
	Buckets []ForecastAccuracyBucket `json:"buckets"`
}

// ForecastAccuracyBucket contains outcome counts and error statistics for one
// of the five prediction-horizon buckets. Error statistics are nil when the
// bucket has no observed forecasts.
type ForecastAccuracyBucket struct {
	HorizonBucket              int16    `json:"horizon_bucket"`
	HorizonLabel               string   `json:"horizon_label"`
	TotalForecasts             int64    `json:"total_forecasts"`
	ObservedForecasts          int64    `json:"observed_forecasts"`
	PendingForecasts           int64    `json:"pending_forecasts"`
	UnobservedForecasts        int64    `json:"unobserved_forecasts"`
	MAESeconds                 *float64 `json:"mae_seconds"`
	MedianAbsoluteErrorSeconds *float64 `json:"median_absolute_error_seconds"`
	P90AbsoluteErrorSeconds    *float64 `json:"p90_absolute_error_seconds"`
	MeanSignedBiasSeconds      *float64 `json:"mean_signed_bias_seconds"`
}

// ForecastHorizonLabel is the stable display label for a captured forecast
// horizon bucket.
func ForecastHorizonLabel(bucket int16) string {
	switch bucket {
	case 0:
		return "<5m"
	case 1:
		return "5–10m"
	case 2:
		return "10–20m"
	case 3:
		return "20–40m"
	case 4:
		return "≥40m"
	default:
		return "unknown"
	}
}
