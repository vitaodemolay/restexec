package http

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/vitaodemolay/restexec/internal/domain"
)

// Executor runs API steps against a target environment.
type Executor struct {
	Client         *http.Client
	BaseURL        string
	DefaultHeaders map[string]string
}

// New creates an Executor for the given environment and config.
func New(cfg *domain.Config, envName string, timeout time.Duration) (*Executor, error) {
	env, ok := cfg.Environments[envName]
	if !ok {
		available := make([]string, 0, len(cfg.Environments))
		for k := range cfg.Environments {
			available = append(available, k)
		}
		return nil, fmt.Errorf("environment %q not found (available: %v)", envName, available)
	}

	return &Executor{
		Client:         &http.Client{Timeout: timeout},
		BaseURL:        env.BaseURL,
		DefaultHeaders: cfg.DefaultHeaders,
	}, nil
}

// ExecuteStep runs a single API step and returns the result.
func (e *Executor) ExecuteStep(step domain.Step, vars map[string]any) domain.StepResult {
	result := domain.StepResult{
		StepName: step.Name,
		Method:   step.Method,
	}

	path := SubstituteVars(step.Path, vars)
	url := e.BaseURL + path
	result.URL = url

	var bodyReader io.Reader
	if step.Body != nil {
		substituted := SubstituteBody(step.Body, vars)
		bodyBytes, err := json.Marshal(substituted)
		if err != nil {
			result.Error = fmt.Errorf("marshaling request body: %w", err)
			return result
		}
		bodyReader = bytes.NewReader(bodyBytes)
	}

	req, err := http.NewRequest(step.Method, url, bodyReader)
	if err != nil {
		result.Error = fmt.Errorf("creating request: %w", err)
		return result
	}

	for k, v := range e.DefaultHeaders {
		req.Header.Set(k, SubstituteVars(v, vars))
	}
	for k, v := range step.Headers {
		req.Header.Set(k, SubstituteVars(v, vars))
	}

	start := time.Now()
	resp, err := e.Client.Do(req)
	result.ResponseTime = time.Since(start)

	if err != nil {
		result.Error = fmt.Errorf("executing request: %w", err)
		return result
	}
	defer resp.Body.Close()

	result.StatusCode = resp.StatusCode

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		result.Error = fmt.Errorf("reading response body: %w", err)
		return result
	}
	result.ResponseBody = string(respBody)

	return result
}
