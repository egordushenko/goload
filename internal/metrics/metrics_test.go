package metrics_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/egordushenko/goload/internal/metrics"
)

func TestCollectorSummaryPercentilesAndRates(t *testing.T) {
	base := time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC)
	c := metrics.NewCollector(base)

	for i, latency := range []time.Duration{10, 20, 30, 40, 50} {
		c.Add(metrics.Result{
			StatusCode: 200,
			Latency:    latency * time.Millisecond,
			BytesIn:    100,
			Timestamp:  base.Add(time.Duration(i) * time.Second),
		})
	}
	c.Add(metrics.Result{
		StatusCode: 500,
		Latency:    100 * time.Millisecond,
		Timestamp:  base.Add(5 * time.Second),
		Err:        errors.New("boom"),
	})

	s := c.Summary(base.Add(6 * time.Second))
	if s.Total != 6 || s.Success != 5 || s.Errors != 1 {
		t.Fatalf("unexpected counts: %+v", s)
	}
	if math.Abs(s.ErrorRate-16.666) > 0.01 {
		t.Fatalf("unexpected error rate: %f", s.ErrorRate)
	}
	if s.P50 != 30*time.Millisecond || s.P99 != 100*time.Millisecond {
		t.Fatalf("unexpected percentiles: p50=%s p99=%s", s.P50, s.P99)
	}
	if s.BytesIn != 500 || s.StatusCodes[200] != 5 || s.StatusCodes[500] != 1 {
		t.Fatalf("unexpected bytes/statuses: %+v", s)
	}
	if s.RPS <= 0 || s.BytesPerSec <= 0 {
		t.Fatalf("expected positive rates: %+v", s)
	}
}

func TestCollectorGroupsByStep(t *testing.T) {
	base := time.Now()
	c := metrics.NewCollector(base)
	c.Add(metrics.Result{StepName: "login", StatusCode: 200, Latency: 10 * time.Millisecond, Timestamp: base})
	c.Add(metrics.Result{StepName: "profile", StatusCode: 404, Latency: 20 * time.Millisecond, Timestamp: base})

	s := c.Summary(base.Add(time.Second))
	if s.Steps["login"].Total != 1 {
		t.Fatalf("login step total = %d", s.Steps["login"].Total)
	}
	if s.Steps["profile"].Errors != 1 {
		t.Fatalf("profile step errors = %d", s.Steps["profile"].Errors)
	}
	if s.Total != 2 || s.Errors != 1 {
		t.Fatalf("unexpected overall summary: %+v", s)
	}
}
