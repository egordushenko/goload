package scenario

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func LoadFile(path string) (Scenario, error) {
	file, err := os.Open(path)
	if err != nil {
		return Scenario{}, fmt.Errorf("open scenario: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()
	return Load(file)
}

func Load(r io.Reader) (Scenario, error) {
	var s Scenario
	dec := yaml.NewDecoder(r)
	dec.KnownFields(true)
	if err := dec.Decode(&s); err != nil {
		return Scenario{}, fmt.Errorf("decode scenario: %w", err)
	}
	s.Variables = ExpandVariables(s.Variables)
	if err := Validate(s); err != nil {
		return Scenario{}, err
	}
	return s, nil
}

func Validate(s Scenario) error {
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("scenario name is required")
	}
	if len(s.Steps) == 0 {
		return fmt.Errorf("scenario must contain at least one step")
	}
	vars := copyVars(s.Variables)
	for _, step := range s.Steps {
		if err := validateStep(step, vars); err != nil {
			return err
		}
	}
	return nil
}

func validateStep(step Step, vars map[string]string) error {
	if strings.TrimSpace(step.Name) == "" {
		return fmt.Errorf("step name is required")
	}
	hasRequest := step.Request != nil
	hasParallel := len(step.Parallel) > 0
	if hasRequest == hasParallel {
		return fmt.Errorf("step %q must define exactly one of request or parallel", step.Name)
	}
	if hasRequest {
		if err := validateRequest(step.Name, *step.Request, vars); err != nil {
			return err
		}
	}
	if hasParallel {
		for _, child := range step.Parallel {
			if err := validateStep(child, vars); err != nil {
				return fmt.Errorf("parallel step %q: %w", step.Name, err)
			}
		}
	}
	for name, expr := range step.Extract {
		if strings.TrimSpace(name) == "" {
			return fmt.Errorf("step %q contains empty extract target", step.Name)
		}
		if !strings.HasPrefix(expr, "json:") && !strings.HasPrefix(expr, "header:") {
			return fmt.Errorf("step %q extract %q uses unsupported expression %q", step.Name, name, expr)
		}
		vars[name] = ""
	}
	return nil
}

func validateRequest(stepName string, req Request, vars map[string]string) error {
	if strings.TrimSpace(req.URL) == "" {
		return fmt.Errorf("step %q request url is required", stepName)
	}
	method := strings.ToUpper(strings.TrimSpace(req.Method))
	if method == "" {
		method = http.MethodGet
	}
	if !validMethod(method) {
		return fmt.Errorf("step %q uses invalid method %q", stepName, req.Method)
	}
	for _, value := range append([]string{req.URL, req.Body}, headerValues(req.Headers)...) {
		if err := validateTemplateReferences(value, vars); err != nil {
			return fmt.Errorf("step %q: %w", stepName, err)
		}
	}
	return nil
}

func validMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		return true
	default:
		return false
	}
}

func headerValues(headers map[string]string) []string {
	values := make([]string, 0, len(headers))
	for _, value := range headers {
		values = append(values, value)
	}
	return values
}

func copyVars(vars map[string]string) map[string]string {
	out := make(map[string]string, len(vars))
	for key, value := range vars {
		out[key] = value
	}
	return out
}
