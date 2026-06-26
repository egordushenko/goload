package scenario_test

import (
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egordushenko/goload/internal/scenario"
)

func TestLoadValidScenario(t *testing.T) {
	s, err := scenario.LoadFile(filepath.Join("..", "..", "testdata", "scenario.yaml"))
	if err != nil {
		t.Fatalf("LoadFile returned error: %v", err)
	}
	if s.Name != "User checkout flow" || len(s.Steps) != 3 || len(s.Steps[2].Parallel) != 2 {
		t.Fatalf("unexpected scenario: %+v", s)
	}
}

func TestLoadRejectsUnknownField(t *testing.T) {
	_, err := scenario.Load(strings.NewReader("name: bad\nunknown: true\nsteps: []\n"))
	if err == nil || !strings.Contains(err.Error(), "field unknown") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

func TestRenderStringUsesVariables(t *testing.T) {
	vars := map[string]string{"base_url": "https://api.example.com", "token": "abc"}
	got, err := scenario.RenderString("Bearer {{token}} at {{base_url}}", vars)
	if err != nil {
		t.Fatalf("RenderString returned error: %v", err)
	}
	if got != "Bearer abc at https://api.example.com" {
		t.Fatalf("unexpected rendered string: %q", got)
	}
}

func TestExtractJSONAndHeader(t *testing.T) {
	body := []byte(`{"access_token":"abc"}`)
	headers := http.Header{"X-Trace": []string{"trace-1"}}
	token, err := scenario.ExtractValue("json:$.access_token", body, headers)
	if err != nil || token != "abc" {
		t.Fatalf("unexpected json extraction: value=%q err=%v", token, err)
	}
	trace, err := scenario.ExtractValue("header:X-Trace", body, headers)
	if err != nil || trace != "trace-1" {
		t.Fatalf("unexpected header extraction: value=%q err=%v", trace, err)
	}
}

func TestExpandVariablesUsesEnvironment(t *testing.T) {
	t.Setenv("API_KEY", "secret")
	got := scenario.ExpandVariables(map[string]string{
		"api_key":  "${API_KEY}",
		"base_url": "http://example.test",
	})
	if got["api_key"] != "secret" || got["base_url"] != "http://example.test" {
		t.Fatalf("unexpected variables: %+v", got)
	}
}
