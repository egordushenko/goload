package scenario

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/tidwall/gjson"
)

func ExtractValue(expr string, body []byte, headers http.Header) (string, error) {
	switch {
	case strings.HasPrefix(expr, "json:"):
		path := strings.TrimPrefix(expr, "json:")
		path = strings.TrimPrefix(path, "$.")
		result := gjson.GetBytes(body, path)
		if !result.Exists() {
			return "", fmt.Errorf("json path %q not found", path)
		}
		return result.String(), nil
	case strings.HasPrefix(expr, "header:"):
		name := strings.TrimSpace(strings.TrimPrefix(expr, "header:"))
		if name == "" {
			return "", fmt.Errorf("header extract name is empty")
		}
		value := headers.Get(name)
		if value == "" {
			return "", fmt.Errorf("header %q not found", name)
		}
		return value, nil
	default:
		return "", fmt.Errorf("unsupported extract expression %q", expr)
	}
}
