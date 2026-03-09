package domain

import "time"

// Config represents the top-level configuration for a REST API script.
type Config struct {
	Name           string                 `yaml:"name" json:"name"`
	Version        string                 `yaml:"version" json:"version"`
	Environments   map[string]Environment `yaml:"environments" json:"environments"`
	DefaultHeaders map[string]string      `yaml:"default_headers" json:"default_headers"`
	Steps          []Step                 `yaml:"steps" json:"steps"`
}

// Environment defines connection details for a target environment.
type Environment struct {
	BaseURL string `yaml:"base_url" json:"base_url"`
}

// Step represents a single API call to execute.
type Step struct {
	Name    string            `yaml:"name" json:"name"`
	Method  string            `yaml:"method" json:"method"`
	Path    string            `yaml:"path" json:"path"`
	Headers map[string]string `yaml:"headers" json:"headers"`
	Body    any               `yaml:"body" json:"body"`
}

// StepResult holds the outcome of executing a single Step.
type StepResult struct {
	StepName     string
	Method       string
	URL          string
	StatusCode   int
	ResponseTime time.Duration
	ResponseBody string
	Error        error
}
