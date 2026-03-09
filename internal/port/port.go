package port

import "github.com/vitaodemolay/restexec/internal/domain"

// StepExecutor executes a single API step.
type StepExecutor interface {
	ExecuteStep(step domain.Step, vars map[string]any) domain.StepResult
}

// DatasetLoader loads rows from a file (CSV or JSON).
type DatasetLoader interface {
	Load(path string) ([]map[string]any, error)
}

// ConfigLoader loads a Config from a file path.
type ConfigLoader interface {
	Load(path string) (*domain.Config, error)
}