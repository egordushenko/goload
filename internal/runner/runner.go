package runner

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/egordushenko/goload/internal/httpclient"
	"github.com/egordushenko/goload/internal/metrics"
	"github.com/egordushenko/goload/internal/scenario"
)

type job struct {
	id int
}

func Run(parent context.Context, cfg Config) (metrics.Summary, error) {
	if err := validateConfig(cfg); err != nil {
		return metrics.Summary{}, err
	}
	ctx := parent
	cancel := func() {}
	if cfg.Duration > 0 {
		ctx, cancel = context.WithTimeout(parent, cfg.Duration)
	}
	defer cancel()

	start := time.Now()
	collector := metrics.NewCollector(start)
	jobs := make(chan job)
	results := make(chan metrics.Result, cfg.Concurrency)

	client := httpclient.New(httpclient.Config{Timeout: cfg.Timeout, Insecure: cfg.Insecure})

	var workers sync.WaitGroup
	for i := 0; i < cfg.Concurrency; i++ {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range jobs {
				switch cfg.Mode {
				case ModeSimple:
					result := client.Do(ctx, httpclient.Request{
						Method:  cfg.Request.Method,
						URL:     cfg.Request.URL,
						Headers: cfg.Request.Headers,
						Body:    cfg.Request.Body,
					})
					sendResult(ctx, results, fromHTTPResult(result))
				case ModeScenario:
					adapter := scenarioClient{client: client}
					_ = scenario.Execute(ctx, cfg.Scenario, adapter, scenario.ExecuteOptions{StopOnError: cfg.StopOnError}, func(result scenario.Result) {
						sendResult(ctx, results, fromScenarioResult(result))
					})
				}
			}
		}()
	}

	doneCollecting := make(chan struct{})
	go func() {
		defer close(doneCollecting)
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case result, ok := <-results:
				if !ok {
					collector.Snapshot(time.Now())
					return
				}
				collector.Add(result)
			case <-ticker.C:
				collector.Snapshot(time.Now())
				if cfg.OnProgress != nil {
					cfg.OnProgress(collector.Summary(time.Now()))
				}
			}
		}
	}()

	produce(ctx, jobs, cfg)
	workers.Wait()
	close(results)
	<-doneCollecting
	return collector.Summary(time.Now()), nil
}

func validateConfig(cfg Config) error {
	if cfg.Concurrency <= 0 {
		return fmt.Errorf("concurrency must be greater than zero")
	}
	if cfg.Mode != ModeSimple && cfg.Mode != ModeScenario {
		return fmt.Errorf("unsupported runner mode %q", cfg.Mode)
	}
	if cfg.Mode == ModeSimple && cfg.Request.URL == "" {
		return fmt.Errorf("request url is required")
	}
	if cfg.Mode == ModeScenario && len(cfg.Scenario.Steps) == 0 {
		return fmt.Errorf("scenario steps are required")
	}
	return nil
}

func produce(ctx context.Context, jobs chan<- job, cfg Config) {
	defer close(jobs)
	var throttle <-chan time.Time
	var ticker *time.Ticker
	if cfg.RPS > 0 {
		interval := time.Second / time.Duration(cfg.RPS)
		if interval <= 0 {
			interval = time.Nanosecond
		}
		ticker = time.NewTicker(interval)
		defer ticker.Stop()
		throttle = ticker.C
	}
	for i := 0; cfg.Requests == 0 || i < cfg.Requests; i++ {
		if throttle != nil {
			select {
			case <-ctx.Done():
				return
			case <-throttle:
			}
		}
		select {
		case <-ctx.Done():
			return
		case jobs <- job{id: i}:
		}
	}
}

func sendResult(ctx context.Context, results chan<- metrics.Result, result metrics.Result) {
	select {
	case <-ctx.Done():
	case results <- result:
	}
}

func fromHTTPResult(result httpclient.Result) metrics.Result {
	return metrics.Result{
		StepName:   result.StepName,
		StatusCode: result.StatusCode,
		Latency:    result.Latency,
		BytesIn:    result.BytesIn,
		Err:        result.Err,
		Timestamp:  result.Timestamp,
	}
}

func fromScenarioResult(result scenario.Result) metrics.Result {
	return metrics.Result{
		StepName:   result.StepName,
		StatusCode: result.StatusCode,
		Latency:    result.Latency,
		BytesIn:    result.BytesIn,
		Err:        result.Err,
		Timestamp:  result.Timestamp,
	}
}

type scenarioClient struct {
	client *httpclient.Client
}

func (c scenarioClient) Do(ctx context.Context, req scenario.Request) scenario.Result {
	result := c.client.Do(ctx, httpclient.Request{
		StepName: req.StepName,
		Method:   req.Method,
		URL:      req.URL,
		Headers:  req.Headers,
		Body:     []byte(req.Body),
	})
	return scenario.Result{
		StepName:   result.StepName,
		StatusCode: result.StatusCode,
		Latency:    result.Latency,
		BytesIn:    result.BytesIn,
		Body:       result.Body,
		Headers:    result.Headers,
		Err:        result.Err,
		Timestamp:  result.Timestamp,
	}
}
