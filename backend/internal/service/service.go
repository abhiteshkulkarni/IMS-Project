package service

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strings"
    "sync"
    "time"

    "ims-project/backend/internal/alerting"
    "ims-project/backend/internal/debounce"
    "ims-project/backend/internal/model"
    "ims-project/backend/internal/repo"
)

type Service struct {
    mongo          *repo.MongoStore
    pg             *repo.PostgresStore
    cache           repo.CacheStore
    alertDispatcher *alerting.AlertDispatcher
    debouncer       *debounce.Manager
    totalSignals    int64
    mu              sync.Mutex
}

func New(mongo *repo.MongoStore, pg *repo.PostgresStore, cache repo.CacheStore, deb *debounce.Manager) *Service {
    dispatcher := alerting.NewAlertDispatcher()
    svc := &Service{
        mongo:          mongo,
        pg:             pg,
        cache:          cache,
        alertDispatcher: dispatcher,
        debouncer:      deb,
    }
    // wire the OnCreate callback on the debouncer
    deb.OnCreate = func(componentID string, wi *model.WorkItem) {
        // simple severity mapping based on component ID keywords
        severity := alerting.SeverityP1 // default
        lower := strings.ToLower(componentID)
        if strings.Contains(lower, "rdbms") || strings.Contains(lower, "postgres") || strings.Contains(lower, "mysql") {
            severity = alerting.SeverityP0
        } else if strings.Contains(lower, "cache") || strings.Contains(lower, "redis") {
            severity = alerting.SeverityP2
        }
        info := &alerting.AlertInfo{
            ComponentID: componentID,
            Severity:    severity,
            Message:     fmt.Sprintf("New work item %s created via debounce", wi.ID),
            WorkItemID:  wi.ID,
            Timestamp:   time.Now().Format(time.RFC3339),
        }
        if err := dispatcher.Dispatch(context.Background(), info); err != nil {
            log.Printf("alert dispatch error: %v", err)
        }
    }
    return svc
}

func (s *Service) IngestHandler(w http.ResponseWriter, r *http.Request) {
    var sig model.Signal
    if err := json.NewDecoder(r.Body).Decode(&sig); err != nil {
        http.Error(w, "bad payload", http.StatusBadRequest)
        return
    }
    if sig.ID == "" {
        sig.ID = "sig-" + time.Now().Format("20060102-150405.000")
    }
    if sig.Timestamp.IsZero() {
        sig.Timestamp = time.Now()
    }
    if err := s.mongo.StoreSignal(r.Context(), &sig); err != nil {
        http.Error(w, "store error", http.StatusInternalServerError)
        return
    }
    s.debouncer.Process(sig)
    s.mu.Lock()
    s.totalSignals++
    s.mu.Unlock()
    w.WriteHeader(http.StatusAccepted)
}

func (s *Service) HealthHandler(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte("OK"))
}

func (s *Service) PrintMetrics() {
    s.mu.Lock()
    total := s.totalSignals
    s.totalSignals = 0
    s.mu.Unlock()
    log.Printf("Signals processed in last 5s: %d", total)
}

// ListWorkItemsHandler returns JSON list of work items
func (s *Service) ListWorkItemsHandler(w http.ResponseWriter, r *http.Request) {
    items, err := s.pg.ListWorkItems()
    if err != nil {
        http.Error(w, "failed to list work items", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(items)
}

// ListSignalsHandler returns raw signals (for live feed)
func (s *Service) ListSignalsHandler(w http.ResponseWriter, r *http.Request) {
    signals, err := s.mongo.GetRecentSignals(r.Context(), 0)
    if err != nil {
        http.Error(w, "failed to list signals", http.StatusInternalServerError)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(signals)
}

// UpdateStateHandler expects JSON body: {"state": "INVESTIGATING", "rca_id": ""}
func (s *Service) UpdateStateHandler(w http.ResponseWriter, r *http.Request, id string) {
    var req struct {
        State model.WorkItemState `json:"state"`
        RCAID *string            `json:"rca_id"`
    }
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    // Fetch current work item to get current state
    wi, err := s.GetWorkItemByID(id)
    if err != nil {
        http.Error(w, "work item not found", http.StatusNotFound)
        return
    }
    // Validate state transition using state pattern
    if err := model.ValidateTransition(wi.State, req.State, req.RCAID); err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    if err := s.pg.UpdateWorkItemState(id, req.State, req.RCAID); err != nil {
        http.Error(w, "failed to update state", http.StatusInternalServerError)
        return
    }
    // Keep hot‑path cache in sync
    if s.cache != nil {
        s.cache.Set("workitem:"+id, string(req.State), time.Hour)
    }
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, "state updated to %s", req.State)
}

// SubmitRCAHandler expects JSON with RCA fields
func (s *Service) SubmitRCAHandler(w http.ResponseWriter, r *http.Request, workItemID string) {
    var rca model.RCA
    if err := json.NewDecoder(r.Body).Decode(&rca); err != nil {
        http.Error(w, "bad request", http.StatusBadRequest)
        return
    }
    if rca.ID == "" {
        rca.ID = "rca-" + time.Now().Format("20060102-150405.000")
    }
    rca.WorkItemID = workItemID
    if rca.SubmittedAt.IsZero() {
        rca.SubmittedAt = time.Now()
    }
    // Validate required fields
    if rca.StartTime.IsZero() || rca.EndTime.IsZero() || rca.Category == "" || rca.FixApplied == "" || rca.PreventionSteps == "" {
        http.Error(w, "missing required RCA fields", http.StatusBadRequest)
        return
    }
    if err := s.pg.CreateRCA(&rca); err != nil {
        http.Error(w, "failed to store RCA", http.StatusInternalServerError)
        return
    }
    // Link RCA to work item
    if err := s.pg.UpdateWorkItemState(workItemID, "", &rca.ID); err != nil {
        log.Printf("warning: could not link RCA to work item: %v", err)
    }
    // Compute MTTR (optional)
    wi, err := s.pg.GetWorkItemByID(workItemID)
    if err == nil && len(wi.SignalIDs) > 0 {
        signals, err := s.mongo.GetSignalsByIDs(r.Context(), wi.SignalIDs[:1])
        if err == nil && len(signals) > 0 {
            firstSignal := signals[0].Timestamp
            mttr := rca.SubmittedAt.Sub(firstSignal).Seconds()
            log.Printf("MTTR for component %s: %.2f seconds", wi.ComponentID, mttr)
        }
    }
    w.WriteHeader(http.StatusCreated)
    fmt.Fprintf(w, "RCA created with ID %s", rca.ID)
}

// helper to read id from path (unused, but kept for reference)
func extractIDFromPath(r *http.Request, prefix string) string {
    path := r.URL.Path
    return path[len(prefix):]
}

func (s *Service) GetWorkItemHandler(w http.ResponseWriter, r *http.Request, id string) {
    log.Printf("Fetching work item with ID: %q", id)
    wi, err := s.pg.GetWorkItemByID(id)
    if err != nil {
        log.Printf("Work item %q not found in repository", id)
        http.Error(w, "work item not found", http.StatusNotFound)
        return
    }
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(wi)
}

func (s *Service) GetWorkItemByID(id string) (*model.WorkItem, error) {
    return s.pg.GetWorkItemByID(id)
}