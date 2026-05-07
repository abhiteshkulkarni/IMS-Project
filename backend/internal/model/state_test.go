package model

import "testing"

func TestValidateTransition(t *testing.T) {
    tests := []struct {
        name      string
        current   WorkItemState
        target    WorkItemState
        rcaID     *string
        wantError bool
    }{
        {"Open to Investigating", StateOpen, StateInvestigating, nil, false},
        {"Open to Resolved", StateOpen, StateResolved, nil, true},
        {"Investigating to Resolved", StateInvestigating, StateResolved, nil, false},
        {"Resolved to Closed with RCA", StateResolved, StateClosed, strPtr("rca-1"), false},
        {"Resolved to Closed without RCA", StateResolved, StateClosed, nil, true},
        {"Closed to any", StateClosed, StateOpen, nil, true},
    }
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := ValidateTransition(tt.current, tt.target, tt.rcaID)
            if tt.wantError && err == nil {
                t.Errorf("expected error, got nil")
            }
            if !tt.wantError && err != nil {
                t.Errorf("unexpected error: %v", err)
            }
        })
    }
}

func strPtr(s string) *string { return &s }
