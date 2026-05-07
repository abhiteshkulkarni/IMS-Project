package alerting

import "context"

// AlertSeverity represents the severity level for alerting
type AlertSeverity string

const (
	SeverityP0 AlertSeverity = "P0" // Critical - RDBMS failure, total outage
	SeverityP1 AlertSeverity = "P1" // High - Service degradation
	SeverityP2 AlertSeverity = "P2" // Medium - Cache failure, non-critical
	SeverityP3 AlertSeverity = "P3" // Low - Minor issues
)

// AlertInfo contains the details for an alert
type AlertInfo struct {
	ComponentID string
	Severity    AlertSeverity
	Message     string
	WorkItemID  string
	Timestamp   string
}

// AlertStrategy defines the interface for different alerting methods
type AlertStrategy interface {
	SendAlert(ctx context.Context, info *AlertInfo) error
	GetName() string
}

// P0Strategy handles critical alerts (e.g., RDBMS failure)
type P0Strategy struct{}

func (s *P0Strategy) SendAlert(ctx context.Context, info *AlertInfo) error {
	// In production: integrate with PagerDuty, trigger incident, call on-call
	// For now: log critical alert
	println("🚨 P0 CRITICAL ALERT 🚨")
	println("Component:", info.ComponentID)
	println("WorkItem:", info.WorkItemID)
	println("Message:", info.Message)
	println("Time:", info.Timestamp)
	return nil
}

func (s *P0Strategy) GetName() string { return "P0-Critical" }

// P1Strategy handles high severity alerts
type P1Strategy struct{}

func (s *P1Strategy) SendAlert(ctx context.Context, info *AlertInfo) error {
	println("⚠️ P1 HIGH ALERT ⚠️")
	println("Component:", info.ComponentID, "| WorkItem:", info.WorkItemID)
	println("Message:", info.Message)
	return nil
}

func (s *P1Strategy) GetName() string { return "P1-High" }

// P2Strategy handles medium severity alerts (e.g., Cache failure)
type P2Strategy struct{}

func (s *P2Strategy) SendAlert(ctx context.Context, info *AlertInfo) error {
	// In production: send to Slack channel
	println("📢 P2 MEDIUM ALERT 📢")
	println("Component:", info.ComponentID, "| Cache/Non-critical issue")
	println("Message:", info.Message)
	return nil
}

func (s *P2Strategy) GetName() string { return "P2-Medium" }

// P3Strategy handles low severity alerts
type P3Strategy struct{}

func (s *P3Strategy) SendAlert(ctx context.Context, info *AlertInfo) error {
	println("ℹ️ P3 LOW ALERT ℹ️")
	println("Component:", info.ComponentID, "|", info.Message)
	return nil
}

func (s *P3Strategy) GetName() string { return "P3-Low" }

// StrategyFactory returns the appropriate strategy based on severity
func StrategyFactory(severity AlertSeverity) AlertStrategy {
	switch severity {
	case SeverityP0:
		return &P0Strategy{}
	case SeverityP1:
		return &P1Strategy{}
	case SeverityP2:
		return &P2Strategy{}
	case SeverityP3:
		return &P3Strategy{}
	default:
		return &P3Strategy{}
	}
}

// AlertDispatcher manages alerting with pluggable strategies
type AlertDispatcher struct {
	strategies map[AlertSeverity]AlertStrategy
}

func NewAlertDispatcher() *AlertDispatcher {
	return &AlertDispatcher{
		strategies: map[AlertSeverity]AlertStrategy{
			SeverityP0: &P0Strategy{},
			SeverityP1: &P1Strategy{},
			SeverityP2: &P2Strategy{},
			SeverityP3: &P3Strategy{},
		},
	}
}

func (d *AlertDispatcher) Dispatch(ctx context.Context, info *AlertInfo) error {
	strategy := d.strategies[info.Severity]
	if strategy == nil {
		strategy = &P3Strategy{}
	}
	return strategy.SendAlert(ctx, info)
}

// SetStrategy allows swapping alerting logic at runtime (Strategy Pattern)
func (d *AlertDispatcher) SetStrategy(severity AlertSeverity, strategy AlertStrategy) {
	d.strategies[severity] = strategy
}
