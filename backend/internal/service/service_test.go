package service

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "testing"
    "time"

    "ims-project/backend/internal/debounce"
    "ims-project/backend/internal/model"
    "ims-project/backend/internal/repo"
)

func TestIngestHandler(t *testing.T) {
    // Ensure no Redis env for deterministic test
    os.Unsetenv("REDIS_ADDR")
    cache := repo.NewCache()
    mongo, _ := repo.NewMongoStore("mongodb://localhost:27017", "testdb", "signals")
    pg, _ := repo.NewPostgresStore("")
    deb := debounce.NewManager(pg, cache)
    svc := New(mongo, pg, cache, deb)

    // Create a sample signal payload
    sig := model.Signal{ComponentID: "test-comp", Payload: map[string]string{"foo":"bar"}, Timestamp: time.Now()}
    body, _ := json.Marshal(sig)
    req := httptest.NewRequest(http.MethodPost, "/ingest", bytes.NewReader(body))
    w := httptest.NewRecorder()
    svc.IngestHandler(w, req)
    resp := w.Result()
    if resp.StatusCode != http.StatusAccepted {
        t.Fatalf("expected %d, got %d", http.StatusAccepted, resp.StatusCode)
    }
}
