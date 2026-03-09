package app

import (
	"fmt"
	"os"
	"strings"

	"github.com/vitaodemolay/restexec/internal/domain"
	"github.com/vitaodemolay/restexec/internal/port"
	"github.com/vitaodemolay/restexec/pkg/output"
)

// Runner orchestrates loading config, optional dataset, and executing steps.
type Runner struct {
	ConfigLoader  port.ConfigLoader
	DatasetLoader port.DatasetLoader
	Executor      port.StepExecutor
}

// RunOnce executes all steps once without a dataset.
func RunOnce(exec port.StepExecutor, cfg *domain.Config, verbose bool) bool {
	hasError := false
	for _, step := range cfg.Steps {
		result := exec.ExecuteStep(step, nil)
		output.PrintResult(result, verbose, "")
		if result.Error != nil {
			hasError = true
		}
	}
	return hasError
}

// RunWithDataset executes all steps once per dataset row.
func RunWithDataset(exec port.StepExecutor, cfg *domain.Config, loader port.DatasetLoader, datasetPath string, verbose bool) bool {
	rows, err := loader.Load(datasetPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading dataset: %v\n", err)
		return true
	}

	fmt.Printf("Dataset: %d rows loaded from %s\n\n", len(rows), datasetPath)

	hasError := false
	for i, row := range rows {
		rowLabel := fmt.Sprintf("row %d", i+1)
		for _, step := range cfg.Steps {
			result := exec.ExecuteStep(step, row)
			output.PrintResult(result, verbose, rowLabel)
			if result.Error != nil {
				hasError = true
			}
		}
	}
	return hasError
}

// PrintDryRun shows what would be executed without making HTTP calls.
func PrintDryRun(cfg *domain.Config, envName string, loader port.DatasetLoader, datasetPath string) bool {
	env, ok := cfg.Environments[envName]
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: environment %q not found\n", envName)
		return true
	}

	fmt.Printf("DRY RUN: %q [env: %s]\n\n", cfg.Name, envName)

	if datasetPath != "" {
		rows, err := loader.Load(datasetPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error loading dataset: %v\n", err)
			return true
		}
		fmt.Printf("Dataset: %d rows from %s\n\n", len(rows), datasetPath)
		for i, row := range rows {
			fmt.Printf("--- Row %d ---\n", i+1)
			for _, step := range cfg.Steps {
				path := substituteVarsSimple(step.Path, row)
				fmt.Printf("  %s %s%s\n", step.Method, env.BaseURL, path)
			}
		}
	} else {
		for _, step := range cfg.Steps {
			fmt.Printf("  %s %s%s\n", step.Method, env.BaseURL, step.Path)
		}
	}
	return false
}

// substituteVarsSimple is a minimal var substitution for dry-run display only.
func substituteVarsSimple(input string, vars map[string]any) string {
	result := input
	for k, v := range vars {
		result = strings.ReplaceAll(result, "{{"+k+"}}", fmt.Sprintf("%v", v))
	}
	return result
}
