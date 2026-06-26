package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/egordushenko/goload/internal/metrics"
	"github.com/egordushenko/goload/internal/report"
	"github.com/egordushenko/goload/internal/runner"
	"github.com/egordushenko/goload/internal/scenario"
	"github.com/spf13/cobra"
)

type runOptions struct {
	url         string
	scenario    string
	method      string
	headers     []string
	body        string
	requests    int
	duration    time.Duration
	concurrency int
	rps         int
	timeout     time.Duration
	reportPath  string
	jsonPath    string
	insecure    bool
	stopOnError bool
}

func newRunCommand(out io.Writer) *cobra.Command {
	opts := runOptions{method: "GET", concurrency: 10, timeout: 30 * time.Second}
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run a load test",
		RunE: func(_ *cobra.Command, _ []string) error {
			return run(out, opts)
		},
	}
	cmd.Flags().StringVar(&opts.url, "url", "", "target URL")
	cmd.Flags().StringVar(&opts.scenario, "scenario", "", "path to YAML scenario")
	cmd.Flags().StringVar(&opts.method, "method", "GET", "HTTP method")
	cmd.Flags().StringArrayVarP(&opts.headers, "header", "H", nil, "request header")
	cmd.Flags().StringVar(&opts.body, "body", "", "request body or @file")
	cmd.Flags().IntVarP(&opts.requests, "requests", "n", 0, "total requests")
	cmd.Flags().DurationVarP(&opts.duration, "duration", "d", 0, "test duration")
	cmd.Flags().IntVarP(&opts.concurrency, "concurrency", "c", 10, "worker concurrency")
	cmd.Flags().IntVar(&opts.rps, "rps", 0, "requests per second limit")
	cmd.Flags().DurationVar(&opts.timeout, "timeout", 30*time.Second, "single request timeout")
	cmd.Flags().StringVar(&opts.reportPath, "report", "", "HTML report path")
	cmd.Flags().StringVar(&opts.jsonPath, "json", "", "JSON report path")
	cmd.Flags().BoolVar(&opts.insecure, "insecure", false, "skip TLS certificate verification")
	cmd.Flags().BoolVar(&opts.stopOnError, "stop-on-error", false, "stop scenario session on first failed step")
	return cmd
}

func run(out io.Writer, opts runOptions) error {
	if err := validateRunOptions(opts); err != nil {
		return err
	}
	headers, err := ParseHeaders(opts.headers)
	if err != nil {
		return err
	}
	body, err := ReadBody(opts.body)
	if err != nil {
		return err
	}

	cfg := runner.Config{
		Requests:    opts.requests,
		Duration:    opts.duration,
		Concurrency: opts.concurrency,
		RPS:         opts.rps,
		Timeout:     opts.timeout,
		Insecure:    opts.insecure,
		StopOnError: opts.stopOnError,
		OnProgress: func(summary metrics.Summary) {
			printProgress(out, summary)
		},
	}
	target := opts.url
	if opts.url != "" {
		cfg.Mode = runner.ModeSimple
		cfg.Request = runner.Request{Method: opts.method, URL: opts.url, Headers: headers, Body: body}
	} else {
		loaded, err := scenario.LoadFile(opts.scenario)
		if err != nil {
			return err
		}
		cfg.Mode = runner.ModeScenario
		cfg.Scenario = loaded
		target = loaded.Name
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	started := time.Now()
	summary, err := runner.Run(ctx, cfg)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(out); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "Requests: %d | RPS: %.2f | Errors: %.2f%% | p95: %s\n", summary.Total, summary.RPS, summary.ErrorRate, summary.P95); err != nil {
		return err
	}

	doc := report.Document{
		Config: report.Config{
			Target:      target,
			Mode:        string(cfg.Mode),
			Concurrency: opts.concurrency,
			Requests:    opts.requests,
			Duration:    opts.duration,
			RPS:         opts.rps,
			StartedAt:   started,
		},
		Summary: summary,
	}
	if opts.jsonPath != "" {
		if err := writeFile(opts.jsonPath, func(w io.Writer) error { return report.WriteJSON(w, doc) }); err != nil {
			return err
		}
	}
	if opts.reportPath != "" {
		if err := writeFile(opts.reportPath, func(w io.Writer) error { return report.WriteHTML(w, doc) }); err != nil {
			return err
		}
	}
	return nil
}

func validateRunOptions(opts runOptions) error {
	if (opts.url == "") == (opts.scenario == "") {
		return fmt.Errorf("specify exactly one of --url or --scenario")
	}
	if opts.requests == 0 && opts.duration == 0 {
		return fmt.Errorf("specify --requests or duration")
	}
	if opts.concurrency <= 0 {
		return fmt.Errorf("--concurrency must be greater than zero")
	}
	if opts.rps < 0 {
		return fmt.Errorf("--rps cannot be negative")
	}
	return nil
}

func printProgress(out io.Writer, summary metrics.Summary) {
	_, _ = fmt.Fprintf(out, "\rreqs: %d | rps: %.2f | p95: %s | errors: %.2f%%", summary.Total, summary.RPS, summary.P95, summary.ErrorRate)
}

func writeFile(path string, write func(io.Writer) error) error {
	file, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	defer func() {
		_ = file.Close()
	}()
	if err := write(file); err != nil {
		return err
	}
	return nil
}
