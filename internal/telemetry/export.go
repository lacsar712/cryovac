package telemetry

import (
	"encoding/json"
	"time"

	"github.com/lacsar712/cryovac/internal/model"
)

// ExportBatch serializes telemetry points for archival or external historians.
func ExportBatch(points []model.TelemetryPoint) ([]byte, error) {
	type row struct {
		Name      string    `json:"name"`
		Value     float64   `json:"value"`
		Unit      string    `json:"unit"`
		Timestamp time.Time `json:"timestamp"`
	}
	out := make([]row, len(points))
	for i, p := range points {
		out[i] = row{Name: p.Name, Value: p.Value, Unit: p.Unit, Timestamp: p.Timestamp}
	}
	return json.Marshal(out)
}

// Summarize returns min/max/mean for a named metric within a batch.
func Summarize(points []model.TelemetryPoint, name string) (min, max, mean float64, ok bool) {
	var count int
	for _, p := range points {
		if p.Name != name {
			continue
		}
		if !ok {
			min, max = p.Value, p.Value
			ok = true
		} else {
			if p.Value < min {
				min = p.Value
			}
			if p.Value > max {
				max = p.Value
			}
		}
		mean += p.Value
		count++
	}
	if count == 0 {
		return 0, 0, 0, false
	}
	mean /= float64(count)
	return min, max, mean, true
}

// FilterByName returns only points matching the provided metric name.
func FilterByName(points []model.TelemetryPoint, name string) []model.TelemetryPoint {
	out := make([]model.TelemetryPoint, 0)
	for _, p := range points {
		if p.Name == name {
			out = append(out, p)
		}
	}
	return out
}

// Latest returns the most recent point for a metric or false if none exist.
func Latest(points []model.TelemetryPoint, name string) (model.TelemetryPoint, bool) {
	var latest model.TelemetryPoint
	found := false
	for _, p := range points {
		if p.Name != name {
			continue
		}
		if !found || p.Timestamp.After(latest.Timestamp) {
			latest = p
			found = true
		}
	}
	return latest, found
}

// PointNames returns unique metric names in encounter order.
func PointNames(points []model.TelemetryPoint) []string {
	seen := make(map[string]struct{})
	out := make([]string, 0)
	for _, p := range points {
		if _, ok := seen[p.Name]; ok {
			continue
		}
		seen[p.Name] = struct{}{}
		out = append(out, p.Name)
	}
	return out
}

// Age returns time since the newest point in the batch.
func Age(points []model.TelemetryPoint, now time.Time) time.Duration {
	if len(points) == 0 {
		return 0
	}
	newest := points[0].Timestamp
	for _, p := range points[1:] {
		if p.Timestamp.After(newest) {
			newest = p.Timestamp
		}
	}
	return now.Sub(newest)
}

// TrimOlderThan drops points older than the cutoff.
func TrimOlderThan(points []model.TelemetryPoint, cutoff time.Time) []model.TelemetryPoint {
	out := make([]model.TelemetryPoint, 0, len(points))
	for _, p := range points {
		if p.Timestamp.Before(cutoff) {
			continue
		}
		out = append(out, p)
	}
	return out
}

// Merge concatenates two telemetry batches sorted by timestamp.
func Merge(a, b []model.TelemetryPoint) []model.TelemetryPoint {
	out := make([]model.TelemetryPoint, 0, len(a)+len(b))
	out = append(out, a...)
	out = append(out, b...)
	return out
}
