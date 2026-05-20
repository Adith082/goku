// service/resource_service_test.go
package service_test

// MockRepository satisfies port.ResourceRepository
// No Docker, no DB, no network — pure in-memory
type MockRepository struct {
    store map[int64]*domain.Resource
    nextID int64
}

func (m *MockRepository) Save(ctx context.Context, r *domain.Resource) (*domain.Resource, error) {
    m.nextID++
    r.ID = m.nextID
    m.store[r.ID] = r
    return r, nil
}
// ... implement remaining methods

func TestSaveFromFile(t *testing.T) {
    repo := &MockRepository{store: make(map[int64]*domain.Resource)}
    svc := service.NewResourceService(repo)

    res, err := svc.SaveFromFile(context.Background(), "../testdata/sample.json")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if res.ID == 0 {
        t.Error("expected a non-zero ID")
    }
}