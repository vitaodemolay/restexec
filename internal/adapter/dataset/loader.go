package dataset

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Loader implements port.DatasetLoader.
type Loader struct{}

// New returns a new Loader.
func New() *Loader {
	return &Loader{}
}

// Load detects format by extension and delegates to LoadCSV or LoadJSON.
func (l *Loader) Load(path string) ([]map[string]any, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".csv":
		return LoadCSV(path)
	case ".json":
		return LoadJSON(path)
	default:
		return nil, fmt.Errorf("unsupported dataset format %q (use .csv or .json)", ext)
	}
}

// LoadCSV reads a CSV file with a header row and returns each row as a map.
// Returns an empty slice if only the header row is present.
// Each row has an injected __item__ key containing a copy of the row fields.
func LoadCSV(path string) ([]map[string]any, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening dataset %s: %w", path, err)
	}
	defer f.Close()

	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("reading CSV %s: %w", path, err)
	}

	if len(records) == 0 {
		return nil, fmt.Errorf("CSV %s is empty", path)
	}

	headers := records[0]
	rows := make([]map[string]any, 0, len(records)-1)
	for _, record := range records[1:] {
		row := make(map[string]any, len(headers)+1)
		for i, header := range headers {
			if i < len(record) {
				row[header] = record[i]
			}
		}
		// Inject __item__ with a copy of the row fields (excluding __item__ itself)
		itemCopy := make(map[string]any, len(row))
		for k, v := range row {
			itemCopy[k] = v
		}
		row["__item__"] = itemCopy
		rows = append(rows, row)
	}
	return rows, nil
}

// LoadJSON reads a JSON array of objects and returns each object as a map[string]any,
// preserving native types (bool, float64, map, slice). Each row has an injected
// __item__ key containing the original object.
func LoadJSON(path string) ([]map[string]any, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("opening dataset %s: %w", path, err)
	}

	var rawItems []map[string]any
	if err := json.Unmarshal(data, &rawItems); err != nil {
		return nil, fmt.Errorf("parsing JSON dataset %s: %w", path, err)
	}

	rows := make([]map[string]any, 0, len(rawItems))
	for _, rawItem := range rawItems {
		row := make(map[string]any, len(rawItem)+1)
		for k, v := range rawItem {
			row[k] = v
		}
		row["__item__"] = rawItem
		rows = append(rows, row)
	}
	return rows, nil
}
