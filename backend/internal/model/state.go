package model

import "fmt"

type WorkItemState string

const (
    StateOpen          WorkItemState = "OPEN"
    StateInvestigating WorkItemState = "INVESTIGATING"
    StateResolved      WorkItemState = "RESOLVED"
    StateClosed        WorkItemState = "CLOSED"
)

type stateBehavior interface {
    CanTransition(to WorkItemState) bool
    // Extra validation for target state, e.g., requires RCA for CLOSED
    Validate(to WorkItemState, rcaID *string) error
}

type openState struct{}

func (s openState) CanTransition(to WorkItemState) bool { return to == StateInvestigating }
func (s openState) Validate(to WorkItemState, _ *string) error {
    if !s.CanTransition(to) {
        return fmt.Errorf("invalid transition from OPEN to %s", to)
    }
    return nil
}

type investigatingState struct{}

func (s investigatingState) CanTransition(to WorkItemState) bool { return to == StateResolved }
func (s investigatingState) Validate(to WorkItemState, _ *string) error {
    if !s.CanTransition(to) {
        return fmt.Errorf("invalid transition from INVESTIGATING to %s", to)
    }
    return nil
}

type resolvedState struct{}

func (s resolvedState) CanTransition(to WorkItemState) bool { return to == StateClosed }
func (s resolvedState) Validate(to WorkItemState, rcaID *string) error {
    if !s.CanTransition(to) {
        return fmt.Errorf("invalid transition from RESOLVED to %s", to)
    }
    if rcaID == nil || *rcaID == "" {
        return fmt.Errorf("cannot close work item without RCA")
    }
    return nil
}

type closedState struct{}

func (s closedState) CanTransition(to WorkItemState) bool { return false }
func (s closedState) Validate(to WorkItemState, _ *string) error {
    return fmt.Errorf("cannot transition from CLOSED state")
}

var stateBehaviors = map[WorkItemState]stateBehavior{
    StateOpen:          openState{},
    StateInvestigating: investigatingState{},
    StateResolved:      resolvedState{},
    StateClosed:        closedState{},
}

// ValidateTransition checks if moving from current to target is allowed, using optional RCA ID.
func ValidateTransition(current, target WorkItemState, rcaID *string) error {
    behavior, ok := stateBehaviors[current]
    if !ok {
        return fmt.Errorf("unknown current state %s", current)
    }
    return behavior.Validate(target, rcaID)
}
