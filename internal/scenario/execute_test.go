package scenario_test

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/egordushenko/goload/internal/scenario"
)

type fakeDoer struct {
	mu       sync.Mutex
	requests []scenario.Request
}

func (f *fakeDoer) Do(_ context.Context, req scenario.Request) scenario.Result {
	f.mu.Lock()
	f.requests = append(f.requests, req)
	f.mu.Unlock()

	switch req.URL {
	case "http://example.test/auth/login":
		return scenario.Result{
			StepName:   req.StepName,
			StatusCode: http.StatusOK,
			Body:       []byte(`{"access_token":"abc"}`),
			Headers:    http.Header{"X-Trace": []string{"trace-1"}},
			Latency:    time.Millisecond,
			Timestamp:  time.Now(),
		}
	case "http://example.test/profile":
		if req.Headers["Authorization"] != "Bearer abc" {
			return scenario.Result{
				StepName:   req.StepName,
				StatusCode: http.StatusUnauthorized,
				Err:        fmt.Errorf("missing token"),
				Timestamp:  time.Now(),
			}
		}
		return scenario.Result{StepName: req.StepName, StatusCode: http.StatusOK, Latency: time.Millisecond, Timestamp: time.Now()}
	default:
		return scenario.Result{StepName: req.StepName, StatusCode: http.StatusOK, Latency: time.Millisecond, Timestamp: time.Now()}
	}
}

func TestExecuteScenarioExtractsAndRunsParallelSteps(t *testing.T) {
	s := scenario.Scenario{
		Name:      "flow",
		Variables: map[string]string{"base_url": "http://example.test"},
		Steps: []scenario.Step{
			{
				Name:    "login",
				Request: &scenario.Request{Method: http.MethodPost, URL: "{{base_url}}/auth/login"},
				Extract: map[string]string{
					"token": "json:$.access_token",
				},
				Expect: scenario.Expect{Status: http.StatusOK},
			},
			{
				Name: "profile",
				Request: &scenario.Request{
					Method:  http.MethodGet,
					URL:     "{{base_url}}/profile",
					Headers: map[string]string{"Authorization": "Bearer {{token}}"},
				},
				Expect: scenario.Expect{Status: http.StatusOK},
			},
			{
				Name: "widgets",
				Parallel: []scenario.Step{
					{Name: "widget_a", Request: &scenario.Request{Method: http.MethodGet, URL: "{{base_url}}/widgets/a"}},
					{Name: "widget_b", Request: &scenario.Request{Method: http.MethodGet, URL: "{{base_url}}/widgets/b"}},
				},
			},
		},
	}

	client := &fakeDoer{}
	var results []scenario.Result
	err := scenario.Execute(context.Background(), s, client, scenario.ExecuteOptions{}, func(r scenario.Result) {
		results = append(results, r)
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(results) != 4 {
		t.Fatalf("expected 4 results, got %d", len(results))
	}
	seen := map[string]bool{}
	for _, result := range results {
		seen[result.StepName] = true
	}
	for _, name := range []string{"login", "profile", "widget_a", "widget_b"} {
		if !seen[name] {
			t.Fatalf("missing result for %s in %+v", name, results)
		}
	}
}

func TestExecuteScenarioStopOnErrorStopsSequentialSteps(t *testing.T) {
	s := scenario.Scenario{
		Name:      "flow",
		Variables: map[string]string{"base_url": "http://example.test"},
		Steps: []scenario.Step{
			{
				Name:    "login",
				Request: &scenario.Request{Method: http.MethodPost, URL: "{{base_url}}/auth/login"},
				Expect:  scenario.Expect{Status: http.StatusCreated},
			},
			{Name: "profile", Request: &scenario.Request{Method: http.MethodGet, URL: "{{base_url}}/profile"}},
		},
	}
	client := &fakeDoer{}
	var results []scenario.Result
	err := scenario.Execute(context.Background(), s, client, scenario.ExecuteOptions{StopOnError: true}, func(r scenario.Result) {
		results = append(results, r)
	})
	if err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if len(results) != 1 {
		t.Fatalf("expected one result after stop-on-error, got %d", len(results))
	}
	if results[0].Err == nil {
		t.Fatalf("expected expectation error result")
	}
}
