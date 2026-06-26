package runner

import (
	"time"

	"github.com/egordushenko/goload/internal/metrics"
	"github.com/egordushenko/goload/internal/scenario"
)

type Mode string

const (
	ModeSimple   Mode = "simple"
	ModeScenario Mode = "scenario"
)

type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
}

type Config struct {
	Mode        Mode
	Request     Request
	Scenario    scenario.Scenario
	Requests    int
	Duration    time.Duration
	Concurrency int
	RPS         int
	Timeout     time.Duration
	Insecure    bool
	StopOnError bool
	OnProgress  func(metrics.Summary)
}
