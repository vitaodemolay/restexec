package dataset_test

import (
	"os"
	"testing"

	"github.com/vitaodemolay/restexec/internal/adapter/dataset"
)

func writeTempFile(t *testing.T, ext, content string) string {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "ds*"+ext)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString(content); err != nil {
		t.Fatal(err)
	}
	f.Close()
	return f.Name()
}

func TestLoad_CSV(t *testing.T) {
	path := writeTempFile(t, ".csv", "name,age\nalice,30\nbob,25")
	rows, err := dataset.New().Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 {
		t.Fatalf("expected 2 rows, got %d", len(rows))
	}
	if rows[0]["name"] != "alice" || rows[0]["age"] != "30" {
		t.Errorf("unexpected row[0]: %v", rows[0])
	}
}

func TestLoad_JSON(t *testing.T) {
	path := writeTempFile(t, ".json", `[{"name":"alice","score":100}]`)
	rows, err := dataset.New().Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(rows))
	}
}

func TestLoad_UnknownExtension(t *testing.T) {
	path := writeTempFile(t, ".txt", "a,b\n1,2")
	_, err := dataset.New().Load(path)
	if err == nil {
		t.Fatal("expected error for unknown extension")
	}
}

func TestLoadCSV_HeaderOnly(t *testing.T) {
	path := writeTempFile(t, ".csv", "name,age")
	rows, err := dataset.LoadCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(rows))
	}
}

func TestLoadCSV_EmptyValues(t *testing.T) {
	path := writeTempFile(t, ".csv", "name,age\nalice,")
	rows, err := dataset.LoadCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0]["age"] != "" {
		t.Errorf("expected empty age, got %q", rows[0]["age"])
	}
}

func TestLoadCSV_FileNotFound(t *testing.T) {
	_, err := dataset.LoadCSV("/nonexistent/path.csv")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadJSON_NonStringValues(t *testing.T) {
	path := writeTempFile(t, ".json", `[{"active":true,"count":42,"ratio":3.14}]`)
	rows, err := dataset.LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	if rows[0]["active"] != true {
		t.Errorf("expected bool true, got %v (%T)", rows[0]["active"], rows[0]["active"])
	}
	if rows[0]["count"] != float64(42) {
		t.Errorf("expected float64(42), got %v (%T)", rows[0]["count"], rows[0]["count"])
	}
}

func TestLoadJSON_Malformed(t *testing.T) {
	path := writeTempFile(t, ".json", `[{"name": "bad"`)
	_, err := dataset.LoadJSON(path)
	if err == nil {
		t.Fatal("expected error for malformed JSON")
	}
}

func TestLoadJSON_FileNotFound(t *testing.T) {
	_, err := dataset.LoadJSON("/nonexistent/path.json")
	if err == nil {
		t.Fatal("expected error for missing file")
	}
}

func TestLoadJSON_NestedObjectPreserved(t *testing.T) {
	path := writeTempFile(t, ".json", `[{"id":"1","meta":{"lang":"pt","version":2}}]`)
	rows, err := dataset.LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	meta, ok := rows[0]["meta"].(map[string]any)
	if !ok {
		t.Fatalf("expected meta to be map[string]any, got %T", rows[0]["meta"])
	}
	if meta["lang"] != "pt" {
		t.Errorf("expected lang=pt, got %v", meta["lang"])
	}
}

func TestLoadJSON_ItemInjected(t *testing.T) {
	path := writeTempFile(t, ".json", `[{"field_id":"order_id","type":"TEXT"}]`)
	rows, err := dataset.LoadJSON(path)
	if err != nil {
		t.Fatal(err)
	}
	item, ok := rows[0]["__item__"].(map[string]any)
	if !ok {
		t.Fatalf("expected __item__ to be map[string]any, got %T", rows[0]["__item__"])
	}
	if item["field_id"] != "order_id" {
		t.Errorf("expected field_id=order_id in __item__, got %v", item["field_id"])
	}
}

func TestLoadCSV_ItemInjected(t *testing.T) {
	path := writeTempFile(t, ".csv", "id,name\n1,alice")
	rows, err := dataset.LoadCSV(path)
	if err != nil {
		t.Fatal(err)
	}
	item, ok := rows[0]["__item__"].(map[string]any)
	if !ok {
		t.Fatalf("expected __item__ to be map[string]any, got %T", rows[0]["__item__"])
	}
	if item["id"] != "1" || item["name"] != "alice" {
		t.Errorf("unexpected __item__ contents: %v", item)
	}
}
