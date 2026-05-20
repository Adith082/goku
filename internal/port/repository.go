// internal/port/repository.go
package port

import (
    "context"
    "github.com/Adith082/goku/internal/domain"
)

// ResourceRepository is the PORT — a contract that any storage adapter must fulfill.
// Your service layer talks ONLY to this interface, never to Postgres directly.
type ResourceRepository interface {
    Save(ctx context.Context, r *domain.Resource) (*domain.Resource, error)
    GetByID(ctx context.Context, id int64) (*domain.Resource, error)
    GetByName(ctx context.Context, name string) (*domain.Resource, error)
    List(ctx context.Context) ([]*domain.Resource, error)
    Update(ctx context.Context, r *domain.Resource) (*domain.Resource, error)
    Delete(ctx context.Context, id int64) error
}