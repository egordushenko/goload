package report_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/egordushenko/goload/internal/metrics"
	"github.com/egordushenko/goload/internal/report"
)

func sampleDocument() report.Document {
	return report.Document{
		Config: report.Config{
			Target:      "http://example.test",
			Mode:        "simple",
			Concurrency: 2,
			Requests:    5,
			StartedAt:   time.Date(2026, 6, 26, 12, 0, 0, 0, time.UTC),
			Duration:    time.Second,
		},
		Summary: metrics.Summary{
			StepSummary: metrics.StepSummary{
				Total:       5,
				Success:     5,
				RPS:         5,
				P50:         10 * time.Millisecond,
				P95:         20 * time.Millisecond,
				P99:         30 * time.Millisecond,
				StatusCodes: map[int]int64{200: 5},
			},
			Steps: map[string]metrics.StepSummary{},
		},
	}
}

func TestWriteJSONUsesStableTopLevelFields(t *testing.T) {
	var buf bytes.Buffer
	if err := report.WriteJSON(&buf, sampleDocument()); err != nil {
		t.Fatalf("WriteJSON returned error: %v", err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	for _, key := range []string{"config", "summary"} {
		if _, ok := decoded[key]; !ok {
			t.Fatalf("missing key %q in %s", key, buf.String())
		}
	}
}

func TestWriteHTMLGeneratesStandaloneDocument(t *testing.T) {
	var buf bytes.Buffer
	if err := report.WriteHTML(&buf, sampleDocument()); err != nil {
		t.Fatalf("WriteHTML returned error: %v", err)
	}
	html := buf.String()
	for _, want := range []string{"<!doctype html>", "application/json", "goload report", "Total requests", "Status codes"} {
		if !strings.Contains(html, want) {
			t.Fatalf("HTML missing %q:\n%s", want, html)
		}
	}
}
