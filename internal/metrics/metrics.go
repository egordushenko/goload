package metrics

import (
	"sort"
	"time"
)

type Result struct {
	StepName   string
	StatusCode int
	Latency    time.Duration
	BytesIn    int64
	Err        error
	Timestamp  time.Time
}

type Sample struct {
	ElapsedMillis int64         `json:"elapsed_ms"`
	Total         int64         `json:"total"`
	RPS           float64       `json:"rps"`
	P95           time.Duration `json:"p95"`
	ErrorRate     float64       `json:"error_rate"`
}

type StepSummary struct {
	Total       int64         `json:"total"`
	Success     int64         `json:"success"`
	Errors      int64         `json:"errors"`
	ErrorRate   float64       `json:"error_rate"`
	RPS         float64       `json:"rps"`
	BytesIn     int64         `json:"bytes_in"`
	BytesPerSec float64       `json:"bytes_per_sec"`
	Min         time.Duration `json:"min"`
	Max         time.Duration `json:"max"`
	Mean        time.Duration `json:"mean"`
	P50         time.Duration `json:"p50"`
	P90         time.Duration `json:"p90"`
	P95         time.Duration `json:"p95"`
	P99         time.Duration `json:"p99"`
	StatusCodes map[int]int64 `json:"status_codes"`
	Series      []Sample      `json:"series,omitempty"`
}

type Summary struct {
	StepSummary
	Steps map[string]StepSummary `json:"steps"`
}

type Collector struct {
	start   time.Time
	overall bucket
	steps   map[string]*bucket
	series  []Sample
}

type bucket struct {
	total       int64
	success     int64
	errors      int64
	bytesIn     int64
	statusCodes map[int]int64
	latencies   []time.Duration
	first       time.Time
	last        time.Time
}

func NewCollector(start time.Time) *Collector {
	return &Collector{
		start: start,
		overall: bucket{
			statusCodes: make(map[int]int64),
		},
		steps: make(map[string]*bucket),
	}
}

func (c *Collector) Add(r Result) {
	c.overall.add(r)
	if r.StepName == "" {
		return
	}
	step := c.steps[r.StepName]
	if step == nil {
		step = &bucket{statusCodes: make(map[int]int64)}
		c.steps[r.StepName] = step
	}
	step.add(r)
}

// Snapshot records a point-in-time sample of overall progress. The runner calls
// it on each progress tick so the report can render latency over the whole run
// instead of a single final point.
func (c *Collector) Snapshot(now time.Time) {
	c.series = append(c.series, c.overall.sample(c.start, now))
}

func (c *Collector) Summary(end time.Time) Summary {
	steps := make(map[string]StepSummary, len(c.steps))
	for name, b := range c.steps {
		steps[name] = b.summary(c.start, end)
	}
	overall := c.overall.summary(c.start, end)
	overall.Series = c.series
	return Summary{
		StepSummary: overall,
		Steps:       steps,
	}
}

func (b *bucket) add(r Result) {
	b.total++
	if b.first.IsZero() || r.Timestamp.Before(b.first) {
		b.first = r.Timestamp
	}
	if r.Timestamp.After(b.last) {
		b.last = r.Timestamp
	}
	if r.StatusCode != 0 {
		b.statusCodes[r.StatusCode]++
	}
	if r.Err != nil || r.StatusCode < 200 || r.StatusCode >= 400 {
		b.errors++
	} else {
		b.success++
	}
	b.bytesIn += r.BytesIn
	if r.Latency > 0 {
		b.latencies = append(b.latencies, r.Latency)
	}
}

// sample computes a lightweight progress point (total, rps, p95, error rate) for
// the time series without the full per-step breakdown of summary.
func (b *bucket) sample(start, now time.Time) Sample {
	elapsed := now.Sub(start).Seconds()
	if elapsed <= 0 {
		elapsed = 1
	}
	s := Sample{
		ElapsedMillis: now.Sub(start).Milliseconds(),
		Total:         b.total,
		RPS:           float64(b.total) / elapsed,
	}
	if b.total > 0 {
		s.ErrorRate = float64(b.errors) / float64(b.total) * 100
	}
	if len(b.latencies) > 0 {
		latencies := append([]time.Duration(nil), b.latencies...)
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		s.P95 = percentile(latencies, 95)
	}
	return s
}

func (b *bucket) summary(start, end time.Time) StepSummary {
	elapsed := end.Sub(start).Seconds()
	if elapsed <= 0 {
		elapsed = 1
	}

	statusCodes := make(map[int]int64, len(b.statusCodes))
	for code, count := range b.statusCodes {
		statusCodes[code] = count
	}

	out := StepSummary{
		Total:       b.total,
		Success:     b.success,
		Errors:      b.errors,
		BytesIn:     b.bytesIn,
		RPS:         float64(b.total) / elapsed,
		BytesPerSec: float64(b.bytesIn) / elapsed,
		StatusCodes: statusCodes,
	}
	if b.total > 0 {
		out.ErrorRate = float64(b.errors) / float64(b.total) * 100
	}
	if len(b.latencies) > 0 {
		latencies := append([]time.Duration(nil), b.latencies...)
		sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
		out.Min = latencies[0]
		out.Max = latencies[len(latencies)-1]
		var total time.Duration
		for _, latency := range latencies {
			total += latency
		}
		out.Mean = total / time.Duration(len(latencies))
		out.P50 = percentile(latencies, 50)
		out.P90 = percentile(latencies, 90)
		out.P95 = percentile(latencies, 95)
		out.P99 = percentile(latencies, 99)
	}
	return out
}

func percentile(sorted []time.Duration, p int) time.Duration {
	if len(sorted) == 0 {
		return 0
	}
	if len(sorted) == 1 {
		return sorted[0]
	}
	index := (p*len(sorted) + 99) / 100
	if index < 1 {
		index = 1
	}
	if index > len(sorted) {
		index = len(sorted)
	}
	return sorted[index-1]
}
