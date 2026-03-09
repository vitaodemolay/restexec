package http_test

import (
	"bytes"
	"io"
	"os"
	"testing"

	httpadapter "github.com/vitaodemolay/restexec/internal/adapter/http"
)

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stderr
	os.Stderr = w
	fn()
	w.Close()
	os.Stderr = orig
	var buf bytes.Buffer
	io.Copy(&buf, r) //nolint:errcheck
	return buf.String()
}

func TestSubstituteVars_SingleVariable(t *testing.T) {
	result := httpadapter.SubstituteVars("/users/{{id}}", map[string]any{"id": "42"})
	if result != "/users/42" {
		t.Errorf("got %q", result)
	}
}

func TestSubstituteVars_MultipleVariables(t *testing.T) {
	result := httpadapter.SubstituteVars("/{{a}}/{{b}}", map[string]any{"a": "foo", "b": "bar"})
	if result != "/foo/bar" {
		t.Errorf("got %q", result)
	}
}

func TestSubstituteVars_MissingVariable_EmitsWarning(t *testing.T) {
	var got string
	captured := captureStderr(t, func() {
		got = httpadapter.SubstituteVars("/users/{{missing}}", nil)
	})
	if got != "/users/{{missing}}" {
		t.Errorf("placeholder should remain, got %q", got)
	}
	if captured == "" {
		t.Error("expected warning on stderr")
	}
}

func TestSubstituteVars_NoVariables(t *testing.T) {
	result := httpadapter.SubstituteVars("/static/path", map[string]any{"x": "y"})
	if result != "/static/path" {
		t.Errorf("got %q", result)
	}
}

func TestSubstituteBody_Map(t *testing.T) {
	body := map[string]any{"name": "{{name}}", "age": 30}
	result := httpadapter.SubstituteBody(body, map[string]any{"name": "alice"})
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatal("expected map")
	}
	if m["name"] != "alice" {
		t.Errorf("got %q", m["name"])
	}
	if m["age"] != 30 {
		t.Errorf("age should be unchanged, got %v", m["age"])
	}
}

func TestSubstituteBody_Slice(t *testing.T) {
	body := []any{"{{x}}", "static"}
	result := httpadapter.SubstituteBody(body, map[string]any{"x": "replaced"})
	s, ok := result.([]any)
	if !ok {
		t.Fatal("expected slice")
	}
	if s[0] != "replaced" {
		t.Errorf("got %q", s[0])
	}
	if s[1] != "static" {
		t.Errorf("got %q", s[1])
	}
}

func TestSubstituteBody_NonString(t *testing.T) {
	result := httpadapter.SubstituteBody(42, map[string]any{"x": "y"})
	if result != 42 {
		t.Errorf("expected passthrough, got %v", result)
	}
}

func TestSubstituteVars_UnclosedBrace_NoWarning(t *testing.T) {
	// "{{unclosed" has {{ but no }}, should return as-is without looping forever
	var got string
	captured := captureStderr(t, func() {
		got = httpadapter.SubstituteVars("prefix{{unclosed", nil)
	})
	if got != "prefix{{unclosed" {
		t.Errorf("expected passthrough, got %q", got)
	}
	// No warning should be emitted (unclosed brace)
	if captured != "" {
		t.Errorf("expected no warning, got %q", captured)
	}
}

func TestSubstituteBody_ExactVarWithMap(t *testing.T) {
	payload := map[string]any{"x": 1, "y": "hello"}
	result := httpadapter.SubstituteBody("{{payload}}", map[string]any{"payload": payload})
	m, ok := result.(map[string]any)
	if !ok {
		t.Fatalf("expected map[string]any, got %T", result)
	}
	if m["x"] != 1 {
		t.Errorf("expected x=1, got %v", m["x"])
	}
}

func TestSubstituteBody_ExactVarWithSlice(t *testing.T) {
	items := []any{1, 2, 3}
	result := httpadapter.SubstituteBody("{{items}}", map[string]any{"items": items})
	s, ok := result.([]any)
	if !ok {
		t.Fatalf("expected []any, got %T", result)
	}
	if len(s) != 3 {
		t.Errorf("expected 3 items, got %d", len(s))
	}
}

func TestSubstituteBody_PartialStringWithComplexVar(t *testing.T) {
	payload := map[string]any{"x": 1}
	result := httpadapter.SubstituteBody("prefix {{key}}", map[string]any{"key": payload})
	s, ok := result.(string)
	if !ok {
		t.Fatalf("expected string (fallback), got %T", result)
	}
	// Should fall back to fmt.Sprintf since it's not an exact placeholder
	if s == "" {
		t.Error("expected non-empty string result")
	}
}

func TestSubstituteVars_NonStringValue(t *testing.T) {
	result := httpadapter.SubstituteVars("/items/{{active}}/{{count}}", map[string]any{
		"active": true,
		"count":  float64(42),
	})
	if result != "/items/true/42" {
		t.Errorf("got %q", result)
	}
}
