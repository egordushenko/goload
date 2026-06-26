package runner_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egordushenko/goload/internal/runner"
	"github.com/egordushenko/goload/internal/scenario"
)

func TestRunSimpleModeSendsRequestedCount(t *testing.T) {
	var hits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		atomic.AddInt64(&hits, 1)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	summary, err := runner.Run(context.Background(), runner.Config{
		Mode:        runner.ModeSimple,
		Request:     runner.Request{Method: http.MethodGet, URL: srv.URL},
		Requests:    5,
		Concurrency: 2,
		Timeout:     time.Second,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if hits != 5 || summary.Total != 5 || summary.Errors != 0 {
		t.Fatalf("unexpected hits/summary: hits=%d summary=%+v", hits, summary)
	}
}

func TestRunSimpleModeHonorsRPSLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	start := time.Now()
	_, err := runner.Run(context.Background(), runner.Config{
		Mode:        runner.ModeSimple,
		Request:     runner.Request{Method: http.MethodGet, URL: srv.URL},
		Requests:    4,
		Concurrency: 4,
		RPS:         2,
		Timeout:     time.Second,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if elapsed := time.Since(start); elapsed < 1500*time.Millisecond {
		t.Fatalf("RPS limit did not throttle enough: %s", elapsed)
	}
}

func TestRunStopsOnContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(5 * time.Millisecond)
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	summary, err := runner.Run(ctx, runner.Config{
		Mode:        runner.ModeSimple,
		Request:     runner.Request{Method: http.MethodGet, URL: srv.URL},
		Concurrency: 2,
		Timeout:     time.Second,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if summary.Total == 0 {
		t.Fatalf("expected some results before cancellation")
	}
}

func TestRunScenarioModeEmitsStepResults(t *testing.T) {
	var loginHits int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/login":
			atomic.AddInt64(&loginHits, 1)
			_, _ = w.Write([]byte(`{"access_token":"abc"}`))
		case "/profile":
			if r.Header.Get("Authorization") != "Bearer abc" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte("ok"))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	flow := scenario.Scenario{
		Name:      "flow",
		Variables: map[string]string{"base_url": srv.URL},
		Steps: []scenario.Step{
			{Name: "login", Request: &scenario.Request{Method: http.MethodGet, URL: "{{base_url}}/login"}, Extract: map[string]string{"token": "json:$.access_token"}, Expect: scenario.Expect{Status: http.StatusOK}},
			{Name: "profile", Request: &scenario.Request{Method: http.MethodGet, URL: "{{base_url}}/profile", Headers: map[string]string{"Authorization": "Bearer {{token}}"}}, Expect: scenario.Expect{Status: http.StatusOK}},
		},
	}

	summary, err := runner.Run(context.Background(), runner.Config{
		Mode:        runner.ModeScenario,
		Scenario:    flow,
		Requests:    2,
		Concurrency: 1,
		Timeout:     time.Second,
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if loginHits != 2 || summary.Steps["login"].Total != 2 || summary.Steps["profile"].Total != 2 {
		t.Fatalf("unexpected scenario summary: hits=%d summary=%+v", loginHits, summary)
	}
}
