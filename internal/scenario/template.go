package scenario

import (
	"fmt"
	"os"
	"regexp"
)

var templateReferenceRE = regexp.MustCompile(`{{\s*([a-zA-Z_][a-zA-Z0-9_]*)\s*}}`)

func ExpandVariables(vars map[string]string) map[string]string {
	out := make(map[string]string, len(vars))
	for key, value := range vars {
		out[key] = os.ExpandEnv(value)
	}
	return out
}

func RenderString(input string, vars map[string]string) (string, error) {
	var renderErr error
	out := templateReferenceRE.ReplaceAllStringFunc(input, func(token string) string {
		if renderErr != nil {
			return token
		}
		match := templateReferenceRE.FindStringSubmatch(token)
		if len(match) != 2 {
			renderErr = fmt.Errorf("invalid template token %q", token)
			return token
		}
		value, ok := vars[match[1]]
		if !ok {
			renderErr = fmt.Errorf("template references unknown variable %q", match[1])
			return token
		}
		return value
	})
	if renderErr != nil {
		return "", renderErr
	}
	return out, nil
}

func validateTemplateReferences(input string, vars map[string]string) error {
	for _, match := range templateReferenceRE.FindAllStringSubmatch(input, -1) {
		if _, ok := vars[match[1]]; !ok {
			return fmt.Errorf("template references unknown variable %q", match[1])
		}
	}
	return nil
}
