package scenario

import (
	"context"
	"fmt"
	"net/http"
	"sync"

	"golang.org/x/sync/errgroup"
)

type HTTPDoer interface {
	Do(ctx context.Context, req Request) Result
}

type ExecuteOptions struct {
	StopOnError bool
}

func Execute(ctx context.Context, s Scenario, client HTTPDoer, opts ExecuteOptions, emit func(Result)) error {
	vars := copyVars(s.Variables)
	for _, step := range s.Steps {
		stop, err := executeStep(ctx, step, vars, client, opts, emit)
		if err != nil {
			return err
		}
		if stop {
			return nil
		}
	}
	return nil
}

func executeStep(ctx context.Context, step Step, vars map[string]string, client HTTPDoer, opts ExecuteOptions, emit func(Result)) (bool, error) {
	if step.Request != nil {
		result, err := executeRequest(ctx, step.Name, *step.Request, vars, client)
		if err != nil {
			return false, err
		}
		applyExpectation(&result, step.Expect)
		emit(result)
		if result.Err == nil {
			for key, expr := range step.Extract {
				value, err := ExtractValue(expr, result.Body, result.Headers)
				if err != nil {
					if opts.StopOnError {
						result.Err = fmt.Errorf("extract %s: %w", key, err)
						return true, nil
					}
					continue
				}
				vars[key] = value
			}
		}
		return opts.StopOnError && result.Err != nil, nil
	}

	snapshot := copyVars(vars)
	var mu errResultCollector
	group, groupCtx := errgroup.WithContext(ctx)
	for _, child := range step.Parallel {
		child := child
		group.Go(func() error {
			result, err := executeRequest(groupCtx, child.Name, *child.Request, snapshot, client)
			if err != nil {
				return err
			}
			applyExpectation(&result, child.Expect)
			extracted := make(map[string]string)
			if result.Err == nil {
				for key, expr := range child.Extract {
					value, err := ExtractValue(expr, result.Body, result.Headers)
					if err != nil {
						if opts.StopOnError {
							result.Err = fmt.Errorf("extract %s: %w", key, err)
							break
						}
						continue
					}
					extracted[key] = value
				}
			}
			mu.add(result, extracted)
			return nil
		})
	}
	if err := group.Wait(); err != nil {
		return false, err
	}
	stop := false
	for _, result := range mu.results {
		emit(result)
		if result.Err != nil {
			stop = true
		}
	}
	for key, value := range mu.extracted {
		vars[key] = value
	}
	return opts.StopOnError && stop, nil
}

func executeRequest(ctx context.Context, stepName string, req Request, vars map[string]string, client HTTPDoer) (Result, error) {
	renderedURL, err := RenderString(req.URL, vars)
	if err != nil {
		return Result{}, err
	}
	renderedBody, err := RenderString(req.Body, vars)
	if err != nil {
		return Result{}, err
	}
	headers := make(map[string]string, len(req.Headers))
	for key, value := range req.Headers {
		rendered, err := RenderString(value, vars)
		if err != nil {
			return Result{}, err
		}
		headers[key] = rendered
	}
	runtimeReq := req
	runtimeReq.StepName = stepName
	runtimeReq.URL = renderedURL
	runtimeReq.Body = renderedBody
	runtimeReq.Headers = headers
	return client.Do(ctx, runtimeReq), nil
}

func applyExpectation(result *Result, expect Expect) {
	if expect.Status == 0 {
		return
	}
	if result.StatusCode != expect.Status {
		result.Err = fmt.Errorf("expected status %d, got %d", expect.Status, result.StatusCode)
	}
}

type errResultCollector struct {
	mu        sync.Mutex
	results   []Result
	extracted map[string]string
}

func (c *errResultCollector) add(result Result, extracted map[string]string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.results = append(c.results, result)
	if len(extracted) == 0 {
		return
	}
	if c.extracted == nil {
		c.extracted = make(map[string]string)
	}
	for key, value := range extracted {
		c.extracted[key] = value
	}
}

func NewSimpleScenario(name string, req Request) Scenario {
	if req.Method == "" {
		req.Method = http.MethodGet
	}
	return Scenario{
		Name: name,
		Steps: []Step{{
			Name:    name,
			Request: &req,
		}},
	}
}
