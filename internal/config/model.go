// internal/config/model.go
package config

// Config is a generic map since we don't know the structure of user files.
// For Phase 1, map[string]any covers all JSON/YAML shapes.
type Config map[string]any