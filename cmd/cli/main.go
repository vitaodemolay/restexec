package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	configadapter "github.com/vitaodemolay/restexec/internal/adapter/config"
	datasetadapter "github.com/vitaodemolay/restexec/internal/adapter/dataset"
	httpadapter "github.com/vitaodemolay/restexec/internal/adapter/http"
	"github.com/vitaodemolay/restexec/internal/app"
)

var version = "dev"

func main() {
	envFlag := flag.String("env", "", "Environment to use (default: first defined)")
	datasetFlag := flag.String("dataset", "", "CSV or JSON file with input data for batch execution")
	verboseFlag := flag.Bool("verbose", false, "Show full response bodies")
	timeoutFlag := flag.Duration("timeout", 30*time.Second, "HTTP timeout per request")
	dryRunFlag := flag.Bool("dry-run", false, "Show what would be executed without making calls")
	versionFlag := flag.Bool("version", false, "Show version")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: rest-api-exec [flags] <config-file>\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *versionFlag {
		fmt.Printf("rest-api-exec %s\n", version)
		return
	}

	if flag.NArg() < 1 {
		flag.Usage()
		os.Exit(1)
	}

	configPath := flag.Arg(0)
	parser := configadapter.New()

	cfg, err := parser.Load(configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	envName := *envFlag
	if envName == "" {
		for name := range cfg.Environments {
			envName = name
			break
		}
	}

	loader := datasetadapter.New()

	if *dryRunFlag {
		if app.PrintDryRun(cfg, envName, loader, *datasetFlag) {
			os.Exit(1)
		}
		return
	}

	exec, err := httpadapter.New(cfg, envName, *timeoutFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Running %q [env: %s]\n\n", cfg.Name, envName)

	var hasError bool
	if *datasetFlag != "" {
		hasError = app.RunWithDataset(exec, cfg, loader, *datasetFlag, *verboseFlag)
	} else {
		hasError = app.RunOnce(exec, cfg, *verboseFlag)
	}

	if hasError {
		os.Exit(1)
	}
}
