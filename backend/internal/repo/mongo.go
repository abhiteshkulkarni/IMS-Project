package repo

import (
    "context"
    "sync"

    "ims-project/backend/internal/model"
)

// InMemoryMongoStore simulates a NoSQL data lake for raw signals.
type MongoStore struct {
    mu      sync.RWMutex
    signals map[string]*model.Signal
}

func NewMongoStore(_, _, _ string) (*MongoStore, error) {
    return &MongoStore{signals: make(map[string]*model.Signal)}, nil
}

func (m *MongoStore) StoreSignal(_ context.Context, signal *model.Signal) error {
    m.mu.Lock()
    defer m.mu.Unlock()
    // clone to avoid external mutation
    copy := *signal
    m.signals[signal.ID] = &copy
    return nil
}

func (m *MongoStore) GetSignalsByIDs(_ context.Context, ids []string) ([]model.Signal, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    var out []model.Signal
    for _, id := range ids {
        if s, ok := m.signals[id]; ok {
            out = append(out, *s)
        }
    }
    return out, nil
}

// GetRecentSignals returns up to limit signals (if limit <=0, returns all)
func (m *MongoStore) GetRecentSignals(_ context.Context, limit int) ([]model.Signal, error) {
    m.mu.RLock()
    defer m.mu.RUnlock()
    var out []model.Signal
    for _, sig := range m.signals {
        out = append(out, *sig)
        if limit > 0 && len(out) >= limit {
            break
        }
    }
    return out, nil
}
