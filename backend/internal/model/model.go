package model

import (
	"time"
)

type Signal struct {
	ID          string    `json:"id" bson:"_id"`
	ComponentID string    `json:"component_id" bson:"component_id"`
	Payload     any       `json:"payload" bson:"payload"`
	Timestamp   time.Time `json:"timestamp" bson:"timestamp"`
}


type WorkItem struct {
	ID          string        `json:"id" db:"id"`
	ComponentID string        `json:"component_id" db:"component_id"`
	State       WorkItemState `json:"state" db:"state"`
	SignalIDs   []string      `json:"signal_ids" db:"signal_ids"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
	RCAID       *string       `json:"rca_id" db:"rca_id"`
}

type RCA struct {
	ID             string    `json:"id" db:"id"`
	WorkItemID     string    `json:"work_item_id" db:"work_item_id"`
	StartTime      time.Time `json:"start_time" db:"start_time"`
	EndTime        time.Time `json:"end_time" db:"end_time"`
	Category       string    `json:"category" db:"category"`
	FixApplied     string    `json:"fix_applied" db:"fix_applied"`
	PreventionSteps string   `json:"prevention_steps" db:"prevention_steps"`
	SubmittedAt    time.Time `json:"submitted_at" db:"submitted_at"`
}

type MTTR struct {
	ComponentID string        `json:"component_id"`
	MTTRSeconds float64       `json:"mttr_seconds"`
	FirstSignal time.Time     `json:"first_signal"`
	RCATime     time.Time     `json:"rca_time"`
}
