package http

import (
	"fmt"
	"os"
	"strings"
)

// SubstituteVars replaces {{key}} placeholders in a string with values from the provided map.
// String values are substituted directly; non-string values are formatted via fmt.Sprintf.
// Unreplaced variables are left as-is and a warning is printed to stderr.
func SubstituteVars(input string, vars map[string]any) string {
	result := input
	for key, val := range vars {
		var strVal string
		if s, ok := val.(string); ok {
			strVal = s
		} else {
			strVal = fmt.Sprintf("%v", val)
		}
		result = strings.ReplaceAll(result, "{{"+key+"}}", strVal)
	}

	// Warn about unreplaced variables
	remaining := result
	for {
		start := strings.Index(remaining, "{{")
		if start == -1 {
			break
		}
		end := strings.Index(remaining[start:], "}}")
		if end == -1 {
			break
		}
		varName := remaining[start+2 : start+end]
		fmt.Fprintf(os.Stderr, "warning: unreplaced variable {{%s}}\n", varName)
		remaining = remaining[start+end+2:]
	}

	return result
}

// SubstituteBody recursively replaces {{key}} placeholders in body fields (maps and slices).
// When the entire string is a single "{{key}}" placeholder and the value is a non-string
// (map, slice, etc.), the value is returned directly as its native type.
func SubstituteBody(body any, vars map[string]any) any {
	switch v := body.(type) {
	case string:
		// Exact placeholder pattern: entire string is "{{key}}" with no other content
		if strings.HasPrefix(v, "{{") && strings.HasSuffix(v, "}}") && strings.Count(v, "{{") == 1 {
			key := v[2 : len(v)-2]
			if val, ok := vars[key]; ok {
				if _, isStr := val.(string); !isStr {
					return val
				}
			}
		}
		return SubstituteVars(v, vars)
	case map[string]any:
		result := make(map[string]any, len(v))
		for key, val := range v {
			result[key] = SubstituteBody(val, vars)
		}
		return result
	case []any:
		result := make([]any, len(v))
		for i, val := range v {
			result[i] = SubstituteBody(val, vars)
		}
		return result
	default:
		return body
	}
}
