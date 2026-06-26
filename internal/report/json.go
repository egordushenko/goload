package report

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/egordushenko/goload/internal/metrics"
)

type Config struct {
	Target      string        `json:"target"`
	Mode        string        `json:"mode"`
	Concurrency int           `json:"concurrency"`
	Requests    int           `json:"requests,omitempty"`
	Duration    time.Duration `json:"duration,omitempty"`
	RPS         int           `json:"rps,omitempty"`
	StartedAt   time.Time     `json:"started_at"`
}

type Document struct {
	Config  Config          `json:"config"`
	Summary metrics.Summary `json:"summary"`
}

func WriteJSON(w io.Writer, doc Document) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(doc); err != nil {
		return fmt.Errorf("encode json report: %w", err)
	}
	return nil
}
