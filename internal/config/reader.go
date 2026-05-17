// internal/config/reader.go
package config

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "gopkg.in/yaml.v3"
)

// Reader is your "port" — an interface describing what reading means.
// This allows you to swap file reading for string reading in tests.
type Reader interface {
    Read(path string) (Config, error)
}

// ReadFile is the main entry point — detects format and delegates.
func ReadFile(path string) (Config, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("reading file %q: %w", path, err)
    }

    ext := strings.ToLower(filepath.Ext(path))
    switch ext {
    case ".json":
        return parseJSON(data)
    case ".yaml", ".yml":
        return parseYAML(data)
    default:
        return nil, fmt.Errorf("unsupported file extension %q: use .json, .yaml, or .yml", ext)
    }
}

func parseJSON(data []byte) (Config, error) {
    var cfg Config
    if err := json.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("parsing JSON: %w", err)
    }
    return cfg, nil
}

func parseYAML(data []byte) (Config, error) {
    var cfg Config
    if err := yaml.Unmarshal(data, &cfg); err != nil {
        return nil, fmt.Errorf("parsing YAML: %w", err)
    }
    return cfg, nil
}