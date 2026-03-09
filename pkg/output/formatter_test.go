package output_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/vitaodemolay/restexec/internal/domain"
	"github.com/vitaodemolay/restexec/pkg/output"
)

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

func TestPrintResult_Success(t *testing.T) {
	r := domain.StepResult{
		Method:       "GET",
		URL:          "http://example.com/ping",
		StatusCode:   200,
		ResponseTime: 50 * time.Millisecond,
	}
	out := captureStdout(t, func() {
		output.PrintResult(r, false, "")
	})
	if !strings.Contains(out, "GET") || !strings.Contains(out, "200") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestPrintResult_Error(t *testing.T) {
	r := domain.StepResult{
		Method: "POST",
		URL:    "http://example.com/items",
		Error:  errors.New("connection refused"),
	}
	out := captureStdout(t, func() {
		output.PrintResult(r, false, "")
	})
	if !strings.Contains(out, "ERROR") || !strings.Contains(out, "connection refused") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestPrintResult_VerboseTrue_PrintsBody(t *testing.T) {
	r := domain.StepResult{
		Method:       "GET",
		URL:          "http://example.com",
		StatusCode:   200,
		ResponseBody: `{"hello":"world"}`,
	}
	out := captureStdout(t, func() {
		output.PrintResult(r, true, "")
	})
	if !strings.Contains(out, `{"hello":"world"}`) {
		t.Errorf("expected body in output, got: %q", out)
	}
}

func TestPrintResult_VerboseFalse_NoBody(t *testing.T) {
	r := domain.StepResult{
		Method:       "GET",
		URL:          "http://example.com",
		StatusCode:   200,
		ResponseBody: `{"hello":"world"}`,
	}
	out := captureStdout(t, func() {
		output.PrintResult(r, false, "")
	})
	if strings.Contains(out, `{"hello":"world"}`) {
		t.Errorf("body should not appear in non-verbose output, got: %q", out)
	}
}

func TestPrintResult_WithRowLabel(t *testing.T) {
	r := domain.StepResult{
		Method:     "GET",
		URL:        "http://example.com",
		StatusCode: 200,
	}
	out := captureStdout(t, func() {
		output.PrintResult(r, false, "row 1")
	})
	if !strings.Contains(out, "[row 1]") {
		t.Errorf("expected row label in output, got: %q", out)
	}
}

func TestPrintResult_NoRowLabel(t *testing.T) {
	r := domain.StepResult{
		Method:     "GET",
		URL:        "http://example.com",
		StatusCode: 200,
	}
	out := captureStdout(t, func() {
		output.PrintResult(r, false, "")
	})
	if strings.HasPrefix(out, "[") {
		t.Errorf("unexpected prefix in output: %q", out)
	}
}
