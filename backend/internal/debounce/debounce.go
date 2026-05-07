package debounce

import (
	"sync"
	"time"

	"ims-project/backend/internal/model"
)

// RepoStore defines methods needed from repository for debounce logic
type RepoStore interface {
	CreateWorkItem(wi *model.WorkItem) error
}

// CacheStore defines methods needed from cache for hot-path state
type CacheStore interface {
	Set(key string, value string, ttl time.Duration)
}

type buffer struct {
	signals []model.Signal
	timer   *time.Timer
	mu      sync.Mutex
}

type Manager struct {
	pg       RepoStore
	cache    CacheStore
	buffers  map[string]*buffer
	mu       sync.RWMutex
	signalCh chan model.Signal
	// OnCreate is called after a new WorkItem is created (for alerting, etc.)
	OnCreate func(componentID string, wi *model.WorkItem)
}

func NewManager(pg RepoStore, cache CacheStore) *Manager {
	m := &Manager{
		pg:       pg,
		cache:    cache,
		buffers:  make(map[string]*buffer),
		signalCh: make(chan model.Signal, 10000),
	}
	go m.processLoop()
	return m
}

func (m *Manager) Process(sig model.Signal) {
    m.signalCh <- sig
}

func (m *Manager) processLoop() {
    for sig := range m.signalCh {
        m.handleSignal(sig)
    }
}

func (m *Manager) handleSignal(sig model.Signal) {
    m.mu.Lock()
    b, ok := m.buffers[sig.ComponentID]
    if !ok {
        b = &buffer{
            signals: []model.Signal{},
        }
        m.buffers[sig.ComponentID] = b
    }
    m.mu.Unlock()

    b.mu.Lock()
    b.signals = append(b.signals, sig)
    if b.timer == nil {
        b.timer = time.AfterFunc(10*time.Second, func() {
            m.flushBuffer(sig.ComponentID, b)
        })
    }
    // If we have reached the debounce threshold, stop the timer and flush.
    // Unlock before calling flushBuffer to avoid double‑locking the buffer.
    if len(b.signals) >= 100 {
        b.timer.Stop()
        b.mu.Unlock()
        m.flushBuffer(sig.ComponentID, b)
        return
    }
    b.mu.Unlock()
}

func (m *Manager) flushBuffer(componentID string, b *buffer) {
    b.mu.Lock()
    signals := b.signals
    b.signals = nil
    b.timer = nil
    b.mu.Unlock()

    if len(signals) == 0 {
        return
    }
    // Create Work Item
    ids := make([]string, len(signals))
    for i, s := range signals {
        ids[i] = s.ID
    }
    wi := &model.WorkItem{
        ID:         "wi-" + time.Now().Format("20060102-150405.000"),
        ComponentID: componentID,
        State:       model.StateOpen,
        SignalIDs:   ids,
        CreatedAt:   time.Now(),
        UpdatedAt:   time.Now(),
    }
    if err := m.pg.CreateWorkItem(wi); err != nil {
        // log error
        return
    }
    // Update hot‑path cache with the new work‑item state (OPEN)
    if m.cache != nil {
        // Store with a TTL of 1 hour – the dashboard only needs recent state.
        m.cache.Set("workitem:"+wi.ID, string(wi.State), time.Hour)
    }
    // Callback for alerting, etc.
    if m.OnCreate != nil {
        m.OnCreate(componentID, wi)
    }
    // Remove buffer
    m.mu.Lock()
    delete(m.buffers, componentID)
    m.mu.Unlock()
}
