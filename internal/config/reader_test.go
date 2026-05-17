// internal/config/reader_test.go
package config_test

import (
    "testing"
    "github.com/Adith082/goku/internal/config"
)

func TestReadJSON(t *testing.T) {
    cfg, err := config.ReadFile("../../testdata/sample.json")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if cfg == nil {
        t.Error("expected non-nil config")
    }
}

func TestReadYAML(t *testing.T) {
    cfg, err := config.ReadFile("../../testdata/sample.yaml")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if cfg == nil {
        t.Error("expected non-nil config")
    }
}

func TestUnsupportedFormat(t *testing.T) {
    _, err := config.ReadFile("../../testdata/sample.txt")
    if err == nil {
        t.Error("expected an error for unsupported format, got nil")
    }
}