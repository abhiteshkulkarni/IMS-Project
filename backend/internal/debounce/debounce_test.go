package debounce

import (
	"sync"
	"testing"
	"time"

	"ims-project/backend/internal/model"
)

// Mock stores for testing
type mockPostgresStore struct {
	workItems []model.WorkItem
	mu        sync.Mutex
}

func (m *mockPostgresStore) CreateWorkItem(wi *model.WorkItem) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.workItems = append(m.workItems, *wi)
	return nil
}

func (m *mockPostgresStore) GetWorkItem(id string) (*model.WorkItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, wi := range m.workItems {
		if wi.ID == id {
			return &wi, nil
		}
	}
	return nil, nil
}

func (m *mockPostgresStore) UpdateWorkItemState(id string, state model.WorkItemState) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i := range m.workItems {
		if m.workItems[i].ID == id {
			m.workItems[i].State = state
			return nil
		}
	}
	return nil
}

type mockCache struct {
	data map[string]interface{}
	mu   sync.RWMutex
}

func (m *mockCache) Set(key string, value string, ttl time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data[key] = value
}

func (m *mockCache) Get(key string) (interface{}, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	val, ok := m.data[key]
	return val, ok
}

// Test 1: Single signal should NOT create WorkItem immediately
func TestSingleSignalNoImmediateWorkItem(t *testing.T) {
		pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)

	sig := model.Signal{
		ID:          "sig-001",
		ComponentID: "comp-A",
		Timestamp:   time.Now(),
		Payload:     "error: something broke",
	}

	manager.Process(sig)

	// Wait a bit to ensure no processing happens
	time.Sleep(100 * time.Millisecond)

	pg.mu.Lock()
	workItemCount := len(pg.workItems)
	pg.mu.Unlock()

	if workItemCount > 0 {
		t.Errorf("Expected 0 WorkItems for single signal, got %d", workItemCount)
	}
}

// Test 2: 100 signals within 10 seconds should create exactly ONE WorkItem
func TestHundredSignalsCreateOneWorkItem(t *testing.T) {
		pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)
	
	// Send 100 signals rapidly for same component
	for i := 0; i < 100; i++ {
		sig := model.Signal{
			ID:          "sig-" + string(rune('A'+i)),
			ComponentID: "comp-A",
			Timestamp:   time.Now(),
			Payload:     "error: something broke",
		}
		manager.Process(sig)
	}

	// Wait for the 10-second timer OR the 100-signal threshold to trigger
	time.Sleep(2 * time.Second)

	pg.mu.Lock()
	workItemCount := len(pg.workItems)
	pg.mu.Unlock()

	if workItemCount != 1 {
		t.Errorf("Expected exactly 1 WorkItem for 100 signals, got %d", workItemCount)
	}
}

// Test 3: All 100 signals should be linked in the WorkItem
func TestAllSignalsLinkedInWorkItem(t *testing.T) {
		pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)
	
	// Create 100 signals
	var expectedIDs []string
	for i := 0; i < 100; i++ {
		id := "sig-" + string(rune('A'+i))
		expectedIDs = append(expectedIDs, id)
		sig := model.Signal{
			ID:          id,
			ComponentID: "comp-A",
			Timestamp:   time.Now(),
			Payload:     "error payload",
		}
		manager.Process(sig)
	}

	// Wait for processing
	time.Sleep(2 * time.Second)

	pg.mu.Lock()
	if len(pg.workItems) != 1 {
		t.Fatalf("Expected 1 WorkItem, got %d", len(pg.workItems))
	}
	actualIDs := pg.workItems[0].SignalIDs
	pg.mu.Unlock()

	if len(actualIDs) != 100 {
		t.Errorf("Expected 100 signal IDs in WorkItem, got %d", len(actualIDs))
	}

	// Check all IDs are present
	idMap := make(map[string]bool)
	for _, id := range actualIDs {
		idMap[id] = true
	}
	for _, expectedID := range expectedIDs {
		if !idMap[expectedID] {
			t.Errorf("Expected signal ID %s not found in WorkItem", expectedID)
		}
	}
}

// Test 4: 99 signals should NOT create WorkItem (below threshold)
func Test99SignalsNoWorkItem(t *testing.T) {
	pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)

	// Send 99 signals
	for i := 0; i < 99; i++ {
		sig := model.Signal{
			ID:          "sig-99-" + string(rune('A'+i)),
			ComponentID: "comp-B",
			Timestamp:   time.Now(),
			Payload:     "almost there",
		}
		manager.Process(sig)
	}

	// Wait a bit
	time.Sleep(200 * time.Millisecond)

	pg.mu.Lock()
	count := len(pg.workItems)
	pg.mu.Unlock()

	if count > 0 {
		t.Errorf("Expected 0 WorkItems for 99 signals, got %d", count)
	}
}

// Test 5: Multiple components should have separate buffers
func TestMultipleComponentsSeparateBuffers(t *testing.T) {
	pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)

	// Send 100 signals for component A
	for i := 0; i < 100; i++ {
		sig := model.Signal{
			ID:          "sig-A-" + string(rune('A'+i)),
			ComponentID: "comp-A",
			Timestamp:   time.Now(),
			Payload:     "error A",
		}
		manager.Process(sig)
	}

	// Send 50 signals for component B (below threshold)
	for i := 0; i < 50; i++ {
		sig := model.Signal{
			ID:          "sig-B-" + string(rune('A'+i)),
			ComponentID: "comp-B",
			Timestamp:   time.Now(),
			Payload:     "error B",
		}
		manager.Process(sig)
	}

	time.Sleep(2 * time.Second)

	pg.mu.Lock()
	count := len(pg.workItems)
	pg.mu.Unlock()

	// Only comp-A should have a WorkItem
	if count != 1 {
		t.Errorf("Expected 1 WorkItem (for comp-A), got %d", count)
	}
}

// Test 6: Timer should flush after 10 seconds even if <100 signals
func TestTimerFlushAfter10Seconds(t *testing.T) {
	pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)

	// Send 10 signals (below threshold)
	for i := 0; i < 10; i++ {
		sig := model.Signal{
			ID:          "sig-timer-" + string(rune('A'+i)),
			ComponentID: "comp-C",
			Timestamp:   time.Now(),
			Payload:     "slow error",
		}
		manager.Process(sig)
	}

	// Wait for timer to expire (a bit more than 10 seconds)
	time.Sleep(11 * time.Second)

	pg.mu.Lock()
	count := len(pg.workItems)
	pg.mu.Unlock()

	if count != 1 {
		t.Errorf("Expected 1 WorkItem after timer flush, got %d", count)
	}
}

// Test 7: Rate of 10,000 signals/sec - stress test
func TestHighVolumeSignalIngestion(t *testing.T) {
	pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)

	start := time.Now()

	// Simulate 1000 signals for same component
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sig := model.Signal{
				ID:          "sig-stress-" + string(rune('A'+(i%26))) + string(rune('0'+(i/26))),
				ComponentID: "comp-stress",
				Timestamp:   time.Now(),
				Payload:     "stress test",
			}
			manager.Process(sig)
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)

	if elapsed > 3*time.Second {
		t.Errorf("Processing 1000 signals took too long: %v", elapsed)
	}

	// Wait for flush
	time.Sleep(2 * time.Second)

	pg.mu.Lock()
	count := len(pg.workItems)
	pg.mu.Unlock()

	// Should create WorkItems as signals are batched
	if count == 0 {
		t.Error("Expected at least 1 WorkItem from stress test")
	}
}

// Test 8: Verify 10-second window resets after flush
func TestWindowResetsAfterFlush(t *testing.T) {
	pg := &mockPostgresStore{}
	cache := &mockCache{data: make(map[string]interface{})}

	manager := NewManager(pg, cache)

	// First batch: 100 signals (triggers immediate flush)
	for i := 0; i < 100; i++ {
		sig := model.Signal{
			ID:          "sig-batch1-" + string(rune('A'+i)),
			ComponentID: "comp-D",
			Timestamp:   time.Now(),
			Payload:     "batch 1",
		}
		manager.Process(sig)
	}

	time.Sleep(2 * time.Second)

	// Second batch: another 100 signals (should create new WorkItem)
	for i := 0; i < 100; i++ {
		sig := model.Signal{
			ID:          "sig-batch2-" + string(rune('A'+i)),
			ComponentID: "comp-D",
			Timestamp:   time.Now(),
			Payload:     "batch 2",
		}
		manager.Process(sig)
	}

	time.Sleep(2 * time.Second)

	pg.mu.Lock()
	count := len(pg.workItems)
	pg.mu.Unlock()

	if count < 2 {
		t.Errorf("Expected at least 2 WorkItems for two batches, got %d", count)
	}
}
