// internal/domain/resource.go
package domain

import "time"

// Resource is your core business entity.
// It has NO knowledge of Postgres, JSON, or CLI — it's pure domain.
type Resource struct {
    ID        int64
    Name      string
    Kind      string            // e.g. "deployment", "service", "config"
    Data      map[string]any    // the raw JSON/YAML content
    CreatedAt time.Time
    UpdatedAt time.Time
}