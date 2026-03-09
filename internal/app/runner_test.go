package app_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/vitaodemolay/restexec/internal/app"
	"github.com/vitaodemolay/restexec/internal/domain"
)

// --- mocks ---

type mockExecutor struct {
	results []domain.StepResult
	calls   int
}

func (m *mockExecutor) ExecuteStep(_ domain.Step, _ map[string]any) domain.StepResult {
	r := m.results[m.calls%len(m.results)]
	m.calls++
	return r
}

type mockDatasetLoader struct {
	rows []map[string]any
	err  error
}

func (m *mockDatasetLoader) Load(_ string) ([]map[string]any, error) {
	return m.rows, m.err
}

// --- helpers ---

func successResult() domain.StepResult {
	return domain.StepResult{
		StepName:   "ping",
		Method:     "GET",
		URL:        "http://example.com/ping",
		StatusCode: 200,
	}
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = w
	fn()
	w.Close()
	os.Stdout = orig
	var buf bytes.Buffer
	io.Copy(&buf, r) //nolint:errcheck
	return buf.String()
}

func makeConfig(steps int) *domain.Config {
	cfg := &domain.Config{
		Name: "test",
		Environments: map[string]domain.Environment{
			"dev": {BaseURL: "http://example.com"},
		},
	}
	for range steps {
		cfg.Steps = append(cfg.Steps, domain.Step{Name: "step", Method: "GET", Path: "/ping"})
	}
	return cfg
}

// --- tests ---

func TestRunOnce_CallsExecutorOncePerStep(t *testing.T) {
	exec := &mockExecutor{results: []domain.StepResult{successResult()}}
	cfg := makeConfig(1)

	captureStdout(t, func() {
		app.RunOnce(exec, cfg, false)
	})

	if exec.calls != 1 {
		t.Errorf("expected 1 call, got %d", exec.calls)
	}
}

func TestRunOnce_MultipleSteps(t *testing.T) {
	exec := &mockExecutor{results: []domain.StepResult{successResult(), successResult(), successResult()}}
	cfg := makeConfig(3)

	captureStdout(t, func() {
		app.RunOnce(exec, cfg, false)
	})

	if exec.calls != 3 {
		t.Errorf("expected 3 calls, got %d", exec.calls)
	}
}

func TestRunOnce_ReturnsTrue_OnError(t *testing.T) {
	errResult := domain.StepResult{Error: errors.New("fail")}
	exec := &mockExecutor{results: []domain.StepResult{errResult}}
	cfg := makeConfig(1)

	var hasError bool
	captureStdout(t, func() {
		hasError = app.RunOnce(exec, cfg, false)
	})

	if !hasError {
		t.Error("expected hasError=true")
	}
}

func TestRunWithDataset_CallsExecutorPerRowPerStep(t *testing.T) {
	exec := &mockExecutor{results: []domain.StepResult{successResult()}}
	cfg := makeConfig(1)
	loader := &mockDatasetLoader{
		rows: []map[string]any{
			{"id": "1"},
			{"id": "2"},
			{"id": "3"},
		},
	}

	captureStdout(t, func() {
		app.RunWithDataset(exec, cfg, loader, "fake.csv", false)
	})

	if exec.calls != 3 {
		t.Errorf("expected 3 calls, got %d", exec.calls)
	}
}

func TestRunWithDataset_LoaderError_ReturnsTrue(t *testing.T) {
	exec := &mockExecutor{results: []domain.StepResult{successResult()}}
	cfg := makeConfig(1)
	loader := &mockDatasetLoader{err: errors.New("load failed")}

	hasError := app.RunWithDataset(exec, cfg, loader, "bad.csv", false)
	if !hasError {
		t.Error("expected hasError=true when loader fails")
	}
}

func TestPrintDryRun_NoDataset(t *testing.T) {
	cfg := makeConfig(1)
	loader := &mockDatasetLoader{}

	out := captureStdout(t, func() {
		app.PrintDryRun(cfg, "dev", loader, "")
	})

	if !strings.Contains(out, "DRY RUN") {
		t.Errorf("expected DRY RUN in output, got: %q", out)
	}
	if !strings.Contains(out, "GET") {
		t.Errorf("expected step method in output, got: %q", out)
	}
}

func TestPrintDryRun_WithDataset(t *testing.T) {
	cfg := makeConfig(1)
	loader := &mockDatasetLoader{
		rows: []map[string]any{{"id": "1"}, {"id": "2"}},
	}

	out := captureStdout(t, func() {
		app.PrintDryRun(cfg, "dev", loader, "dataset.csv")
	})

	if !strings.Contains(out, "Row 1") || !strings.Contains(out, "Row 2") {
		t.Errorf("expected row labels in output, got: %q", out)
	}
}

func TestPrintDryRun_UnknownEnv_ReturnsTrue(t *testing.T) {
	cfg := makeConfig(1)
	loader := &mockDatasetLoader{}

	hasError := app.PrintDryRun(cfg, "nonexistent", loader, "")
	if !hasError {
		t.Error("expected hasError=true for unknown environment")
	}
}

func TestRunWithDataset_TypedRow(t *testing.T) {
	exec := &mockExecutor{results: []domain.StepResult{successResult()}}
	cfg := makeConfig(1)
	loader := &mockDatasetLoader{
		rows: []map[string]any{
			{
				"field_id": "order_id",
				"payload":  map[string]any{"type": "TEXT", "required": true},
				"__item__": map[string]any{"field_id": "order_id"},
			},
		},
	}

	captureStdout(t, func() {
		app.RunWithDataset(exec, cfg, loader, "fake.json", false)
	})

	if exec.calls != 1 {
		t.Errorf("expected 1 call, got %d", exec.calls)
	}
}

func TestPrintDryRun_WithTypedDataset(t *testing.T) {
	cfg := &domain.Config{
		Name:         "test",
		Environments: map[string]domain.Environment{"dev": {BaseURL: "http://example.com"}},
		Steps:        []domain.Step{{Name: "s", Method: "POST", Path: "/fields/{{field_id}}"}},
	}
	loader := &mockDatasetLoader{
		rows: []map[string]any{
			{"field_id": "order_id", "__item__": map[string]any{"field_id": "order_id"}},
		},
	}

	out := captureStdout(t, func() {
		app.PrintDryRun(cfg, "dev", loader, "dataset.json")
	})

	if !strings.Contains(out, "/fields/order_id") {
		t.Errorf("expected substituted path in dry-run, got: %q", out)
	}
}
