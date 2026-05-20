// service/resource_service.go
package service

import (
    "context"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "strings"

    "github.com/Adith082/goku/internal/domain"
    "github.com/Adith082/goku/internal/port"
    "gopkg.in/yaml.v3"
)

// ResourceService contains business logic.
// It depends ONLY on the port interface — not on Postgres.
type ResourceService struct {
    repo port.ResourceRepository
}

func NewResourceService(repo port.ResourceRepository) *ResourceService {
    return &ResourceService{repo: repo}
}

// SaveFromFile reads a file, parses it, and persists it as a Resource.
func (s *ResourceService) SaveFromFile(ctx context.Context, filePath string) (*domain.Resource, error) {
    data, err := os.ReadFile(filePath)
    if err != nil {
        return nil, fmt.Errorf("reading file: %w", err)
    }

    var rawMap map[string]any
    ext := strings.ToLower(filepath.Ext(filePath))

    switch ext {
    case ".json":
        if err := json.Unmarshal(data, &rawMap); err != nil {
            return nil, fmt.Errorf("parsing JSON: %w", err)
        }
    case ".yaml", ".yml":
        if err := yaml.Unmarshal(data, &rawMap); err != nil {
            return nil, fmt.Errorf("parsing YAML: %w", err)
        }
    default:
        return nil, fmt.Errorf("unsupported format: %s", ext)
    }

    // Extract reserved fields from the file itself if present
    name, _ := rawMap["name"].(string)
    kind, _ := rawMap["kind"].(string)

    if name == "" {
        name = strings.TrimSuffix(filepath.Base(filePath), ext)
    }
    if kind == "" {
        kind = "generic"
    }

    resource := &domain.Resource{
        Name: name,
        Kind: kind,
        Data: rawMap,
    }

    return s.repo.Save(ctx, resource)
}

func (s *ResourceService) Get(ctx context.Context, id int64) (*domain.Resource, error) {
    return s.repo.GetByID(ctx, id)
}

func (s *ResourceService) List(ctx context.Context) ([]*domain.Resource, error) {
    return s.repo.List(ctx)
}

func (s *ResourceService) Update(ctx context.Context, id int64, filePath string) (*domain.Resource, error) {
    existing, err := s.repo.GetByID(ctx, id)
    if err != nil {
        return nil, fmt.Errorf("fetching existing resource: %w", err)
    }

    data, err := os.ReadFile(filePath)
    if err != nil {
        return nil, fmt.Errorf("reading file: %w", err)
    }

    var rawMap map[string]any
    ext := strings.ToLower(filepath.Ext(filePath))

    switch ext {
    case ".json":
        if err := json.Unmarshal(data, &rawMap); err != nil {
            return nil, fmt.Errorf("parsing JSON: %w", err)
        }
    case ".yaml", ".yml":
        if err := yaml.Unmarshal(data, &rawMap); err != nil {
            return nil, fmt.Errorf("parsing YAML: %w", err)
        }
    default:
        return nil, fmt.Errorf("unsupported format: %s", ext)
    }

    existing.Data = rawMap
    return s.repo.Update(ctx, existing)
}

func (s *ResourceService) Delete(ctx context.Context, id int64) error {
    return s.repo.Delete(ctx, id)
}