package chatwork

import "time"

// TaskDeadlineState classifies only the two provider deadline facts. Missing,
// unsupported or contradictory data cannot establish that a deadline is absent.
type TaskDeadlineState string

const (
	TaskDeadlineNone        TaskDeadlineState = "none"
	TaskDeadlineDate        TaskDeadlineState = "date"
	TaskDeadlineTime        TaskDeadlineState = "time"
	TaskDeadlineUnknown     TaskDeadlineState = "unknown"
	TaskDeadlineUnavailable TaskDeadlineState = "unavailable"
)

// DeadlineType returns only the provider's recognized deadline types.
func (task WorkTask) DeadlineType() string {
	if task.LimitType != nil {
		switch *task.LimitType {
		case "none", "date", "time":
			return *task.LimitType
		}
	}
	return "unknown"
}

// DeadlineState applies cwk's fixed-JST, four-digit-year display boundary.
func (task WorkTask) DeadlineState() TaskDeadlineState {
	if task.LimitTime == nil {
		return TaskDeadlineUnknown
	}
	seconds := *task.LimitTime
	kind := task.DeadlineType()
	if kind == "none" && seconds == 0 {
		return TaskDeadlineNone
	}
	if (kind != "date" && kind != "time") || seconds <= 0 {
		return TaskDeadlineUnknown
	}
	jst := time.FixedZone("JST", 9*60*60)
	if seconds >= time.Date(10000, time.January, 1, 0, 0, 0, 0, jst).Unix() {
		return TaskDeadlineUnavailable
	}
	return TaskDeadlineState(kind)
}
