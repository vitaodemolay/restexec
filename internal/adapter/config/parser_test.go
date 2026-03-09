package config_test

import (
	"os"
	"path/filepath"
	"testing"

	configadapter "github.com/vitaodemolay/restexec/internal/adapter/config"
)

func newParser() *configadapter.Parser {
	return configadapter.New()
}

func writeTempFile(t *testing.T, ext, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "cfg*"+ext)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func TestLoad_ValidYAML(t *testing.T) {
	yaml := `
name: test-api
version: "1"
environments:
  dev:
    base_url: http://localhost:8080
steps:
  - name: ping
    method: GET
    path: /ping
`
	path := writeTempFile(t, ".yaml", yaml)
	cfg, err := newParser().Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "test-api" {
		t.Errorf("expected name %q, got %q", "test-api", cfg.Name)
	}
	if cfg.Environments["dev"].BaseURL != "http://localhost:8080" {
		t.Error("unexpected base_url")
	}
	if len(cfg.Steps) != 1 || cfg.Steps[0].Name != "ping" {
		t.Error("unexpected steps")
	}
}

func TestLoad_ValidYML(t *testing.T) {
	yaml := `name: yml-test
environments:
  prod:
    base_url: https://api.example.com
steps: []`
	path := writeTempFile(t, ".yml", yaml)
	cfg, err := newParser().Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "yml-test" {
		t.Errorf("got %q", cfg.Name)
	}
}

func TestLoad_ValidJSON(t *testing.T) {
	jsonContent := `{"name":"json-api","environments":{"prod":{"base_url":"https://api.example.com"}},"steps":[]}`
	path := writeTempFile(t, ".json", jsonContent)
	cfg, err := newParser().Load(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.Name != "json-api" {
		t.Errorf("got %q", cfg.Name)
	}
}

func TestLoad_InvalidExtension(t *testing.T) {
	path := writeTempFile(t, ".txt", "name: x")
	_, err := newParser().Load(path)
	if err == nil {
		t.Fatal("expected error for unsupported extension")
	}
}

func TestLoad_FileNotFound(t *testing.T) {
	_, err := newParser().Load(filepath.Join(t.TempDir(), "nonexistent.yaml"))
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoad_MalformedYAML(t *testing.T) {
	path := writeTempFile(t, ".yaml", ":\n  bad: [unclosed")
	_, err := newParser().Load(path)
	if err == nil {
		t.Fatal("expected error for malformed YAML")
	}
}

func TestLoad_MalformedJSON(t *testing.T) {
	path := writeTempFile(t, ".json", `{"name": "bad"`)
	_, err := newParser().Load(path)
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}
