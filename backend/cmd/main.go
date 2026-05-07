package main

import (
    "log"
    "net/http"
    "os"
    "strings"
    "time"

    "ims-project/backend/internal/debounce"
    "ims-project/backend/internal/service"
    "ims-project/backend/internal/repo"
)

// simple token‑bucket rate limiter (10 000 req/s)
type RateLimiter struct {
    tokens chan struct{}
}

func NewRateLimiter(rps int) *RateLimiter {
    rl := &RateLimiter{tokens: make(chan struct{}, rps)}
    // fill bucket
    go func() {
        ticker := time.NewTicker(time.Second / time.Duration(rps))
        defer ticker.Stop()
        for range ticker.C {
            select { case rl.tokens <- struct{}{}: default: }
        }
    }()
    return rl
}

func (rl *RateLimiter) Allow() bool {
    select {
    case <-rl.tokens:
        return true
    default:
        return false
    }
}

func getEnv(key, fallback string) string {
    if v := os.Getenv(key); v != "" {
        return v
    }
    return fallback
}

func main() {
    mongoURI := getEnv("MONGO_URI", "mongodb://mongo:27017")
    pgDSN := getEnv("POSTGRES_DSN", "postgres://ims:secret@postgres:5432/ims_db?sslmode=disable")

    // initialise stores
    mongoStore, err := repo.NewMongoStore(mongoURI, "ims", "signals")
    if err != nil {
        log.Fatalf("mongo init: %v", err)
    }
    pgStore, err := repo.NewPostgresStore(pgDSN)
    if err != nil {
        log.Fatalf("postgres init: %v", err)
    }

    // hot‑path cache for dashboard state
    cache := repo.NewCache()

    // debouncer & service layer
    deb := debounce.NewManager(pgStore, cache)
    svc := service.New(mongoStore, pgStore, cache, deb)

    // global rate limiter (10k req/s)
    limiter := NewRateLimiter(10000)

    // HTTP routing (standard lib)
    mux := http.NewServeMux()
    

    mux.HandleFunc("/health", svc.HealthHandler)
    mux.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodPost {
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
            return
        }
        if !limiter.Allow() {
            http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
            return
        }
        svc.IngestHandler(w, r)
    })
    mux.HandleFunc("/workitems", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodGet:
            svc.ListWorkItemsHandler(w, r)
        case http.MethodPost:
            // not used now
            http.Error(w, "not implemented", http.StatusNotImplemented)
        default:
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
        }
    })
    // Signals endpoint for live feed
    mux.HandleFunc("/signals", svc.ListSignalsHandler)

    // /workitems/{id}/state and /workitems/{id}/rca are handled by a catch‑all
    mux.HandleFunc("/workitems/", func(w http.ResponseWriter, r *http.Request) {

    // remove prefix
    trimmed := strings.TrimPrefix(r.URL.Path, "/workitems/")
    parts := strings.Split(strings.Trim(trimmed, "/"), "/")

    // ---------------------------------------
    // CASE 1: /workitems/{id}
    // ---------------------------------------
    if len(parts) == 1 {
        id := parts[0]

        switch r.Method {
        case http.MethodGet:
            svc.GetWorkItemHandler(w, r, id)
            return
        default:
            http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
            return
        }
    }

    // ---------------------------------------
    // CASE 2: /workitems/{id}/state OR /rca
    // ---------------------------------------
    if len(parts) >= 2 {
        id, action := parts[0], parts[1]

        switch action {

        case "state":
            if r.Method != http.MethodPost {
                http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
                return
            }
            svc.UpdateStateHandler(w, r, id)
            return

        case "rca":
            if r.Method != http.MethodPost {
                http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
                return
            }
            svc.SubmitRCAHandler(w, r, id)
            return

        default:
            http.NotFound(w, r)
            return
        }
    }

    http.NotFound(w, r)
})

    srv := &http.Server{Addr: ":8080", Handler: mux}

    // periodic metrics logging
    go func() {
        ticker := time.NewTicker(5 * time.Second)
        defer ticker.Stop()
        for range ticker.C {
            svc.PrintMetrics()
        }
    }()

    log.Println("IMS API listening on :8080")
    if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
        log.Fatalf("server error: %v", err)
    }
}


