package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Config struct {
	Timeout  time.Duration
	Insecure bool
}

type Request struct {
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

type Client struct {
	client *http.Client
}

func New(cfg Config) *Client {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.Insecure {
		transport.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:gosec
	}
	return &Client{
		client: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
	}
}

func (c *Client) Do(ctx context.Context, req Request) Result {
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	start := time.Now()
	httpReq, err := http.NewRequestWithContext(ctx, method, req.URL, bytes.NewReader(req.Body))
	if err != nil {
		return Result{StepName: req.StepName, Err: fmt.Errorf("build request: %w", err), Timestamp: start}
	}
	for name, value := range req.Headers {
		httpReq.Header.Set(name, value)
	}

	resp, err := c.client.Do(httpReq)
	latency := time.Since(start)
	if latency == 0 {
		latency = time.Nanosecond
	}
	if err != nil {
		return Result{StepName: req.StepName, Latency: latency, Err: err, Timestamp: start}
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	body, readErr := io.ReadAll(resp.Body)
	result := Result{
		StepName:   req.StepName,
		StatusCode: resp.StatusCode,
		Latency:    latency,
		BytesIn:    int64(len(body)),
		Body:       body,
		Headers:    resp.Header.Clone(),
		Timestamp:  start,
	}
	if readErr != nil {
		result.Err = fmt.Errorf("read response body: %w", readErr)
	}
	return result
}
