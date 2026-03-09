package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	httpadapter "github.com/vitaodemolay/restexec/internal/adapter/http"
	"github.com/vitaodemolay/restexec/internal/domain"
)

func makeConfig(envName, baseURL string) *domain.Config {
	return &domain.Config{
		Name: "test",
		Environments: map[string]domain.Environment{
			envName: {BaseURL: baseURL},
		},
	}
}

func TestNew_ValidEnvironment(t *testing.T) {
	cfg := makeConfig("dev", "http://localhost")
	exec, err := httpadapter.New(cfg, "dev", 5*time.Second)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if exec == nil {
		t.Fatal("expected non-nil executor")
	}
}

func TestNew_InvalidEnvironment(t *testing.T) {
	cfg := makeConfig("dev", "http://localhost")
	_, err := httpadapter.New(cfg, "prod", 5*time.Second)
	if err == nil {
		t.Fatal("expected error for unknown environment")
	}
}

func TestExecuteStep_GET(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`)) //nolint:errcheck
	}))
	defer srv.Close()

	cfg := makeConfig("test", srv.URL)
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	step := domain.Step{Name: "get", Method: "GET", Path: "/ping"}
	result := exec.ExecuteStep(step, nil)

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.StatusCode != 200 {
		t.Errorf("expected 200, got %d", result.StatusCode)
	}
	if result.ResponseBody != `{"ok":true}` {
		t.Errorf("unexpected body: %q", result.ResponseBody)
	}
}

func TestExecuteStep_POST_WithBody(t *testing.T) {
	var received map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		json.NewDecoder(r.Body).Decode(&received) //nolint:errcheck
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	cfg := makeConfig("test", srv.URL)
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	step := domain.Step{
		Name:   "create",
		Method: "POST",
		Path:   "/items",
		Body:   map[string]any{"name": "widget"},
	}
	result := exec.ExecuteStep(step, nil)

	if result.Error != nil {
		t.Fatalf("unexpected error: %v", result.Error)
	}
	if result.StatusCode != 201 {
		t.Errorf("expected 201, got %d", result.StatusCode)
	}
	if received["name"] != "widget" {
		t.Errorf("unexpected body received: %v", received)
	}
}

func TestExecuteStep_CustomHeaders(t *testing.T) {
	var receivedHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedHeader = r.Header.Get("X-Custom")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := &domain.Config{
		Name: "test",
		Environments: map[string]domain.Environment{
			"test": {BaseURL: srv.URL},
		},
		DefaultHeaders: map[string]string{"X-Default": "default-value"},
	}
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	step := domain.Step{
		Name:    "get",
		Method:  "GET",
		Path:    "/",
		Headers: map[string]string{"X-Custom": "my-value"},
	}
	exec.ExecuteStep(step, nil)

	if receivedHeader != "my-value" {
		t.Errorf("expected header %q, got %q", "my-value", receivedHeader)
	}
}

func TestExecuteStep_VarsSubstitutedInURL(t *testing.T) {
	var receivedPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cfg := makeConfig("test", srv.URL)
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	step := domain.Step{Name: "get", Method: "GET", Path: "/users/{{user_id}}"}
	exec.ExecuteStep(step, map[string]any{"user_id": "99"})

	if receivedPath != "/users/99" {
		t.Errorf("expected /users/99, got %q", receivedPath)
	}
}

func TestExecuteStep_InvalidURL(t *testing.T) {
	cfg := makeConfig("test", "://bad-url")
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	step := domain.Step{Name: "fail", Method: "GET", Path: "/"}
	result := exec.ExecuteStep(step, nil)

	if result.Error == nil {
		t.Fatal("expected error for invalid URL")
	}
}

func TestExecuteStep_InvalidMethod_RequestError(t *testing.T) {
	cfg := makeConfig("test", "http://localhost")
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	// method with space is invalid for http.NewRequest
	step := domain.Step{Name: "bad", Method: "GET /extra", Path: "/"}
	result := exec.ExecuteStep(step, nil)

	if result.Error == nil {
		t.Fatal("expected error for invalid method")
	}
}

func TestExecuteStep_MarshalError(t *testing.T) {
	cfg := makeConfig("test", "http://localhost")
	exec, _ := httpadapter.New(cfg, "test", 5*time.Second)

	// channels cannot be marshaled to JSON
	step := domain.Step{Name: "bad", Method: "POST", Path: "/", Body: make(chan int)}
	result := exec.ExecuteStep(step, nil)

	if result.Error == nil {
		t.Fatal("expected error for unmarshalable body")
	}
}
