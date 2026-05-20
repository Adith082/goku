// internal/adapter/postgres/repository.go
package postgres

import (
    "context"
    "encoding/json"
    "fmt"

    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/Adith082/goku/internal/domain"
)

// ResourceRepository is the ADAPTER — it implements port.ResourceRepository
// using real PostgreSQL queries.
type ResourceRepository struct {
    pool *pgxpool.Pool
}

func NewResourceRepository(pool *pgxpool.Pool) *ResourceRepository {
    return &ResourceRepository{pool: pool}
}

func (r *ResourceRepository) Save(ctx context.Context, res *domain.Resource) (*domain.Resource, error) {
    dataJSON, err := json.Marshal(res.Data)
    if err != nil {
        return nil, fmt.Errorf("marshaling data: %w", err)
    }

    query := `
        INSERT INTO resources (name, kind, data)
        VALUES ($1, $2, $3)
        RETURNING id, name, kind, data, created_at, updated_at
    `

    var saved domain.Resource
    var rawData []byte

    err = r.pool.QueryRow(ctx, query, res.Name, res.Kind, dataJSON).Scan(
        &saved.ID, &saved.Name, &saved.Kind,
        &rawData, &saved.CreatedAt, &saved.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("saving resource: %w", err)
    }

    if err := json.Unmarshal(rawData, &saved.Data); err != nil {
        return nil, fmt.Errorf("parsing returned data: %w", err)
    }

    return &saved, nil
}

func (r *ResourceRepository) GetByID(ctx context.Context, id int64) (*domain.Resource, error) {
    query := `SELECT id, name, kind, data, created_at, updated_at FROM resources WHERE id = $1`

    var res domain.Resource
    var rawData []byte

    err := r.pool.QueryRow(ctx, query, id).Scan(
        &res.ID, &res.Name, &res.Kind,
        &rawData, &res.CreatedAt, &res.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("getting resource by id %d: %w", id, err)
    }

    if err := json.Unmarshal(rawData, &res.Data); err != nil {
        return nil, fmt.Errorf("parsing data: %w", err)
    }

    return &res, nil
}

func (r *ResourceRepository) GetByName(ctx context.Context, name string) (*domain.Resource, error) {
    query := `SELECT id, name, kind, data, created_at, updated_at FROM resources WHERE name = $1`

    var res domain.Resource
    var rawData []byte

    err := r.pool.QueryRow(ctx, query, name).Scan(
        &res.ID, &res.Name, &res.Kind,
        &rawData, &res.CreatedAt, &res.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("getting resource by name %q: %w", name, err)
    }

    if err := json.Unmarshal(rawData, &res.Data); err != nil {
        return nil, fmt.Errorf("parsing data: %w", err)
    }

    return &res, nil
}

func (r *ResourceRepository) List(ctx context.Context) ([]*domain.Resource, error) {
    query := `SELECT id, name, kind, data, created_at, updated_at FROM resources ORDER BY created_at DESC`

    rows, err := r.pool.Query(ctx, query)
    if err != nil {
        return nil, fmt.Errorf("listing resources: %w", err)
    }
    defer rows.Close()

    var resources []*domain.Resource
    for rows.Next() {
        var res domain.Resource
        var rawData []byte

        if err := rows.Scan(&res.ID, &res.Name, &res.Kind, &rawData, &res.CreatedAt, &res.UpdatedAt); err != nil {
            return nil, fmt.Errorf("scanning resource row: %w", err)
        }
        if err := json.Unmarshal(rawData, &res.Data); err != nil {
            return nil, fmt.Errorf("parsing data: %w", err)
        }
        resources = append(resources, &res)
    }

    return resources, nil
}

func (r *ResourceRepository) Update(ctx context.Context, res *domain.Resource) (*domain.Resource, error) {
    dataJSON, err := json.Marshal(res.Data)
    if err != nil {
        return nil, fmt.Errorf("marshaling data: %w", err)
    }

    query := `
        UPDATE resources
        SET name = $1, kind = $2, data = $3, updated_at = NOW()
        WHERE id = $4
        RETURNING id, name, kind, data, created_at, updated_at
    `

    var updated domain.Resource
    var rawData []byte

    err = r.pool.QueryRow(ctx, query, res.Name, res.Kind, dataJSON, res.ID).Scan(
        &updated.ID, &updated.Name, &updated.Kind,
        &rawData, &updated.CreatedAt, &updated.UpdatedAt,
    )
    if err != nil {
        return nil, fmt.Errorf("updating resource %d: %w", res.ID, err)
    }

    if err := json.Unmarshal(rawData, &updated.Data); err != nil {
        return nil, fmt.Errorf("parsing updated data: %w", err)
    }

    return &updated, nil
}

func (r *ResourceRepository) Delete(ctx context.Context, id int64) error {
    query := `DELETE FROM resources WHERE id = $1`

    result, err := r.pool.Exec(ctx, query, id)
    if err != nil {
        return fmt.Errorf("deleting resource %d: %w", id, err)
    }

    if result.RowsAffected() == 0 {
        return fmt.Errorf("resource with id %d not found", id)
    }

    return nil
}