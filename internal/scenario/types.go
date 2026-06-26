package scenario

import (
	"net/http"
	"time"
)

type Scenario struct {
	Name      string            `yaml:"name"`
	Variables map[string]string `yaml:"variables"`
	Steps     []Step            `yaml:"steps"`
}

type Step struct {
	Name     string            `yaml:"name"`
	Request  *Request          `yaml:"request"`
	Extract  map[string]string `yaml:"extract"`
	Expect   Expect            `yaml:"expect"`
	Parallel []Step            `yaml:"parallel"`
}

type Request struct {
	StepName string            `yaml:"-"`
	Method   string            `yaml:"method"`
	URL      string            `yaml:"url"`
	Headers  map[string]string `yaml:"headers"`
	Body     string            `yaml:"body"`
}

type Expect struct {
	Status int `yaml:"status"`
}

type RuntimeRequest struct {
	StepName string
	Method   string
	URL      string
	Headers  map[string]string
	Body     []byte
}

type Result struct {
	StepName   string
	StatusCode int
	Latency    time.Duration
	BytesIn    int64
	Body       []byte
	Headers    http.Header
	Err        error
	Timestamp  time.Time
}
