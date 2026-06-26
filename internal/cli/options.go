package cli

import (
	"fmt"
	"os"
	"strings"
)

func ParseHeaders(values []string) (map[string]string, error) {
	headers := make(map[string]string, len(values))
	for _, value := range values {
		name, val, ok := strings.Cut(value, ":")
		if !ok || strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("invalid header %q, expected Name: value", value)
		}
		headers[strings.TrimSpace(name)] = strings.TrimSpace(val)
	}
	return headers, nil
}

func ReadBody(value string) ([]byte, error) {
	if value == "" {
		return nil, nil
	}
	if strings.HasPrefix(value, "@") {
		body, err := os.ReadFile(strings.TrimPrefix(value, "@"))
		if err != nil {
			return nil, fmt.Errorf("read body file: %w", err)
		}
		return body, nil
	}
	return []byte(value), nil
}
