package cli_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egordushenko/goload/internal/cli"
)

func TestRunRequiresExactlyOneTarget(t *testing.T) {
	cmd := cli.NewRootCommand("test", &bytes.Buffer{}, &bytes.Buffer{})
	cmd.SetArgs([]string{"run", "--requests", "1", "--url", "http://example.test", "--scenario", "flow.yaml"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("expected exactly one target error, got %v", err)
	}
}

func TestRunRequiresRequestsOrDuration(t *testing.T) {
	cmd := cli.NewRootCommand("test", &bytes.Buffer{}, &bytes.Buffer{})
	cmd.SetArgs([]string{"run", "--url", "http://example.test"})
	err := cmd.Execute()
	if err == nil || !strings.Contains(err.Error(), "requests or duration") {
		t.Fatalf("expected limit error, got %v", err)
	}
}

func TestParseHeaders(t *testing.T) {
	headers, err := cli.ParseHeaders([]string{"Authorization: Bearer abc", "X-Test:value"})
	if err != nil {
		t.Fatalf("ParseHeaders returned error: %v", err)
	}
	if headers["Authorization"] != "Bearer abc" || headers["X-Test"] != "value" {
		t.Fatalf("unexpected headers: %+v", headers)
	}
}

func TestReadBodySupportsAtFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "body.json")
	if err := os.WriteFile(path, []byte(`{"ok":true}`), 0o600); err != nil {
		t.Fatalf("write body fixture: %v", err)
	}
	body, err := cli.ReadBody("@" + path)
	if err != nil {
		t.Fatalf("ReadBody returned error: %v", err)
	}
	if string(body) != `{"ok":true}` {
		t.Fatalf("unexpected body: %s", body)
	}
}

func TestVersionCommandPrintsVersion(t *testing.T) {
	var out bytes.Buffer
	cmd := cli.NewRootCommand("v1.2.3", &out, &bytes.Buffer{})
	cmd.SetArgs([]string{"version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute returned error: %v", err)
	}
	if strings.TrimSpace(out.String()) != "v1.2.3" {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}
