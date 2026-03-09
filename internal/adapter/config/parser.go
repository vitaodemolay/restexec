package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/vitaodemolay/restexec/internal/domain"
)

// Parser implements port.ConfigLoader by reading YAML or JSON files.
type Parser struct{}

// New returns a new Parser.
func New() *Parser {
	return &Parser{}
}

// Load reads a Config from a YAML or JSON file.
// The format is detected by file extension (.yaml, .yml, .json).
func (p *Parser) Load(path string) (*domain.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}

	ext := strings.ToLower(filepath.Ext(path))

	var cfg domain.Config
	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parsing YAML config %s: %w", path, err)
		}
	case ".json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("parsing JSON config %s: %w", path, err)
		}
	default:
		return nil, fmt.Errorf("unsupported config file format %q (use .yaml, .yml, or .json)", ext)
	}

	return &cfg, nil
}
