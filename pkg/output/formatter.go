package output

import (
	"fmt"

	"github.com/vitaodemolay/restexec/internal/domain"
)

// PrintResult displays a StepResult to stdout.
// If verbose is true, the full response body is shown.
// If rowLabel is non-empty, it prefixes the output to identify the dataset row.
func PrintResult(r domain.StepResult, verbose bool, rowLabel string) {
	prefix := ""
	if rowLabel != "" {
		prefix = fmt.Sprintf("[%s] ", rowLabel)
	}

	if r.Error != nil {
		fmt.Printf("%s%s %s → ERROR: %v\n", prefix, r.Method, r.URL, r.Error)
		return
	}

	fmt.Printf("%s%s %s → %d (%s)\n", prefix, r.Method, r.URL, r.StatusCode, r.ResponseTime.Round(1_000_000))

	if verbose && r.ResponseBody != "" {
		fmt.Println(r.ResponseBody)
	}
}
