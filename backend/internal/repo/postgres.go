package repo

import (
    "errors"
    "sync"
    "time"

    "ims-project/backend/internal/model"
)

// InMemoryPostgresStore mimics a relational store using Go maps.
// It is sufficient for compile‑time and local testing without an external DB.
type PostgresStore struct {
    mu        sync.RWMutex
    workItems map[string]*model.WorkItem
    rcas      map[string]*model.RCA
}

func NewPostgresStore(_ string) (*PostgresStore, error) {
    return &PostgresStore{workItems: make(map[string]*model.WorkItem), rcas: make(map[string]*model.RCA)}, nil
}

func (p *PostgresStore) CreateWorkItem(wi *model.WorkItem) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    if _, exists := p.workItems[wi.ID]; exists {
        return errors.New("work item already exists")
    }
    // copy to avoid external mutation
    copy := *wi
    p.workItems[wi.ID] = &copy
    return nil
}

func (p *PostgresStore) GetWorkItemByID(id string) (*model.WorkItem, error) {
    p.mu.RLock()
    defer p.mu.RUnlock()
    wi, ok := p.workItems[id]
    if !ok {
        return nil, errors.New("not found")
    }
    copy := *wi
    return &copy, nil
}

func (p *PostgresStore) UpdateWorkItemState(id string, state model.WorkItemState, rcaID *string) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    wi, ok := p.workItems[id]
    if !ok {
        return errors.New("not found")
    }
    if state != "" {
        wi.State = state
    }
    if rcaID != nil {
        wi.RCAID = rcaID
    }
    wi.UpdatedAt = time.Now()
    return nil
}

func (p *PostgresStore) CreateRCA(rca *model.RCA) error {
    p.mu.Lock()
    defer p.mu.Unlock()
    if _, exists := p.rcas[rca.ID]; exists {
        return errors.New("rca already exists")
    }
    copy := *rca
    p.rcas[rca.ID] = &copy
    // also link to work item if not already linked
    if wi, ok := p.workItems[rca.WorkItemID]; ok {
        wi.RCAID = &rca.ID
    }
    return nil
}

func (p *PostgresStore) GetRCAByWorkItem(workItemID string) (*model.RCA, error) {
    p.mu.RLock()
    defer p.mu.RUnlock()
    for _, r := range p.rcas {
        if r.WorkItemID == workItemID {
            copy := *r
            return &copy, nil
        }
    }
    return nil, errors.New("rca not found")
}

func (p *PostgresStore) ListWorkItems() ([]*model.WorkItem, error) {
    p.mu.RLock()
    defer p.mu.RUnlock()
    var items []*model.WorkItem
    for _, wi := range p.workItems {
        copy := *wi
        items = append(items, &copy)
    }
    return items, nil
}

func (p *PostgresStore) GetWorkItemMetrics(componentID string) (firstSignal time.Time, lastRCA time.Time, err error) {
    // Simplified: use earliest WorkItem CreatedAt and latest RCA SubmittedAt for the component
    p.mu.RLock()
    defer p.mu.RUnlock()
    var first time.Time
    var last time.Time
    for _, wi := range p.workItems {
        if wi.ComponentID != componentID {
            continue
        }
        if first.IsZero() || wi.CreatedAt.Before(first) {
            first = wi.CreatedAt
        }
        if wi.RCAID != nil {
            if rca, ok := p.rcas[*wi.RCAID]; ok {
                if rca.SubmittedAt.After(last) {
                    last = rca.SubmittedAt
                }
            }
        }
    }
    if first.IsZero() {
        return time.Time{}, time.Time{}, errors.New("no work items for component")
    }
    return first, last, nil
}
