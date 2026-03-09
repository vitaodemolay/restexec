# restexec

A generic REST API executor designed to run scripted HTTP requests against different environments. Useful for manual scripts, batch operations, and multi-environment workflows.

---

## Requirements

- [Go 1.25+](https://golang.org/dl/)

---

## Installation

```bash
git clone https://github.com/vitaodemolay/restexec.git
cd restexec
go build -o restexec ./cmd/cli/
```

To make the binary available globally, move it to a directory in your `$PATH`:

```bash
mv restexec /usr/local/bin/
```

---

## Usage

```
restexec [flags] <config-file>
```

### Flags

| Flag | Type | Default | Description |
|------|------|---------|-------------|
| `-env` | string | first defined | Environment name to use from the config file |
| `-dataset` | string | — | Path to a CSV or JSON file for batch execution |
| `-verbose` | bool | false | Print full response bodies |
| `-timeout` | duration | `30s` | HTTP timeout per request (e.g. `10s`, `1m`) |
| `-dry-run` | bool | false | Show which requests would be made, without executing them |
| `-version` | bool | false | Print the binary version and exit |

---

## Configuration File

The config file defines environments, default headers, and the steps (API calls) to execute. Supported formats: **YAML** (recommended) and **JSON**.

### YAML Format (recommended)

```yaml
name: "My Script"
version: "1"

environments:
  dev:
    base_url: "https://api.dev.example.com"
  staging:
    base_url: "https://api.staging.example.com"
  prod:
    base_url: "https://api.example.com"

default_headers:
  Content-Type: "application/json"
  Accept: "application/json"
  Authorization: "Bearer {{token}}"

steps:
  - name: "Get user"
    method: GET
    path: "/users/{{user_id}}"

  - name: "Update user"
    method: PUT
    path: "/users/{{user_id}}"
    headers:
      X-Custom-Header: "custom-value"
    body:
      name: "{{name}}"
      email: "{{email}}"
      active: true
```

### JSON Format

```json
{
  "name": "My Script",
  "version": "1",
  "environments": {
    "dev": { "base_url": "https://api.dev.example.com" }
  },
  "default_headers": {
    "Content-Type": "application/json"
  },
  "steps": [
    {
      "name": "Get user",
      "method": "GET",
      "path": "/users/1"
    }
  ]
}
```

> JSON config works exactly the same as YAML — use it if you prefer or if you are generating configs programmatically.

### Config Fields Reference

| Field | Required | Description |
|-------|----------|-------------|
| `name` | No | Human-readable script name, shown at runtime |
| `version` | No | Script version for tracking purposes |
| `environments` | Yes | Map of environment names to their `base_url` |
| `default_headers` | No | Headers applied to every request (can use `{{variables}}`) |
| `steps` | Yes | Ordered list of API calls to execute |

#### Step Fields

| Field | Required | Description |
|-------|----------|-------------|
| `name` | No | Step label shown in output |
| `method` | Yes | HTTP method: `GET`, `POST`, `PUT`, `PATCH`, `DELETE` |
| `path` | Yes | URL path appended to `base_url`. Supports `{{variables}}` |
| `headers` | No | Step-specific headers. Override `default_headers` for that step |
| `body` | No | Request body. Serialized as JSON. Supports `{{variables}}` |

---

## Variable Substitution

Use `{{variable_name}}` placeholders anywhere in `path`, `headers`, and `body` fields. Values are injected at runtime from a [dataset file](#dataset--batch-execution).

```yaml
steps:
  - name: "Get order"
    method: GET
    path: "/orders/{{order_id}}"
    headers:
      Authorization: "Bearer {{token}}"
    body:
      status: "{{new_status}}"
```

If a placeholder has no matching value in the dataset, it is left as-is and a warning is printed to stderr:

```
warning: unreplaced variable {{token}}
```

---

## Dataset — Batch Execution

Pass a dataset file with `-dataset` to run all steps once per row. Supported formats: **CSV** and **JSON**.

### CSV Dataset

The first row must be the header, with column names matching the `{{variable}}` names used in the config.

```csv
user_id,token,name
1,abc123,Alice
2,def456,Bob
3,ghi789,Carol
```

**Running with CSV dataset:**

```bash
restexec -env staging -dataset users.csv script.yaml
```

Output:

```
Running "My Script" [env: staging]

Dataset: 3 rows loaded from users.csv

[row 1] GET https://api.staging.example.com/users/1 → 200 (45ms)
[row 2] GET https://api.staging.example.com/users/2 → 200 (38ms)
[row 3] GET https://api.staging.example.com/users/3 → 404 (31ms)
```

### JSON Dataset

The JSON file must be an array of objects. Keys map directly to `{{variable}}` names.

```json
[
  { "user_id": "1", "token": "abc123", "name": "Alice" },
  { "user_id": "2", "token": "def456", "name": "Bob" }
]
```

**Running with JSON dataset:**

```bash
restexec -env prod -dataset users.json script.yaml
```

### JSON Dataset as Request Body

You can combine a JSON dataset with a config that sends a JSON body, using `{{variables}}` to populate body fields per row.

**dataset.json:**

```json
[
  { "user_id": "1", "new_name": "Alice Smith", "email": "alice@example.com" },
  { "user_id": "2", "new_name": "Bob Jones",   "email": "bob@example.com"   }
]
```

**script.yaml:**

```yaml
name: "Batch Update Users"
version: "1"

environments:
  prod:
    base_url: "https://api.example.com"

default_headers:
  Content-Type: "application/json"

steps:
  - name: "Update user"
    method: PUT
    path: "/users/{{user_id}}"
    body:
      name: "{{new_name}}"
      email: "{{email}}"
```

**Run:**

```bash
restexec -env prod -dataset dataset.json script.yaml
```

For each row, the executor sends a `PUT` request with the body populated from the dataset. For the first row:

```json
{ "name": "Alice Smith", "email": "alice@example.com" }
```

### JSON Dataset with Complex Objects (Typed)

When a dataset row contains nested objects or arrays, you can send the entire structure as the request body. Two patterns are supported:

#### Pattern 1 — `__item__`: full object as body

Use a dataset without a wrapper. Each object is loaded with its native types preserved (maps, arrays, booleans, numbers). The special variable `__item__` is automatically injected and represents the full row object.

**`examples/typed-dataset.json`:**

```json
[
  {
    "field_id": "order_id",
    "type": "TEXT_FIELD",
    "automatizable": true,
    "props": { "required": false, "max_length": 50 }
  }
]
```

**Config using `{{__item__}}`:**

```yaml
steps:
  - name: "Create field"
    method: POST
    path: "/fields"
    body: "{{__item__}}"
```

The entire JSON object from the row is sent as the request body. String fields like `{{field_id}}` are still available for use in `path` and `headers`.

#### Pattern 2 — wrapper field: named object as body

Wrap the object in a named field (e.g. `request_body`). This lets you mix a complex body with scalar fields used in the path.

**`examples/typed-dataset-wrapped.json`:**

```json
[
  {
    "request_body": {
      "field_id": "order_id",
      "type": "TEXT_FIELD",
      "props": { "required": false }
    }
  }
]
```

**Config using `{{request_body}}`:**

```yaml
steps:
  - name: "Create field"
    method: POST
    path: "/fields"
    body: "{{request_body}}"
```

> **Note:** only top-level keys of a dataset row are accessible as `{{variables}}`. To use nested field values, use `{{__item__}}` or the wrapper pattern above.

---

## Practical Examples

### 1. Simple one-off execution

```bash
restexec examples/simple-get.yaml
```

### 2. Targeting a specific environment

```bash
restexec -env staging examples/multi-env.yaml
```

### 3. Batch execution with CSV

```bash
restexec -env dev -dataset examples/batch-dataset.csv examples/multi-env.yaml
```

### 4. Dry run — preview requests without executing

```bash
restexec -dry-run -env prod -dataset users.csv script.yaml
```

Output:

```
DRY RUN: "My Script" [env: prod]

Dataset: 3 rows from users.csv

--- Row 1 ---
  GET https://api.example.com/users/1
--- Row 2 ---
  GET https://api.example.com/users/2
--- Row 3 ---
  GET https://api.example.com/users/3
```

### 5. Verbose output — show response bodies

```bash
restexec -verbose examples/simple-get.yaml
```

### 6. Custom timeout

```bash
restexec -timeout 10s examples/simple-get.yaml
```

### 7. Check version

```bash
restexec -version
```

---

## Output Format

Each executed step prints one line:

```
[row N] METHOD URL → STATUS_CODE (response_time)
```

- `[row N]` is only shown in batch (dataset) mode
- On network or request error: `METHOD URL → ERROR: <description>`

The process exits with code `1` if any step encounters an error. HTTP error status codes (4xx, 5xx) are shown in the output but do **not** cause a non-zero exit on their own.

