// internal/convert/converter.go
package convert

import (
    "encoding/json"
    "fmt"
    "strings"

    "gopkg.in/yaml.v3"
    "github.com/Adith082/goku/internal/config"
)

// Convert takes a parsed config and serializes it to the target format.
func Convert(cfg config.Config, format string) ([]byte, error) {
    switch strings.ToLower(format) {
    case "json":
        out, err := json.MarshalIndent(cfg, "", "  ")
        if err != nil {
            return nil, fmt.Errorf("marshaling to JSON: %w", err)
        }
        return out, nil
    case "yaml":
        out, err := yaml.Marshal(cfg)
        if err != nil {
            return nil, fmt.Errorf("marshaling to YAML: %w", err)
        }
        return out, nil
    default:
        return nil, fmt.Errorf("unknown output format %q: use json or yaml", format)
    }
}