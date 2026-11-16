package chatwork

import (
	"testing"
	"time"
)

func TestTaskDeadlineStatesPreserveUncertainty(t *testing.T) {
	seconds := func(value int64) *int64 { return &value }
	kind := func(value string) *string { return &value }
	boundary := time.Date(10000, 1, 1, 0, 0, 0, 0, time.FixedZone("JST", 9*60*60)).Unix()
	for _, test := range []struct {
		name     string
		task     WorkTask
		want     TaskDeadlineState
		wantType string
	}{
		{"both missing", WorkTask{}, TaskDeadlineUnknown, "unknown"},
		{"seconds missing", WorkTask{LimitType: kind("none")}, TaskDeadlineUnknown, "none"},
		{"type missing", WorkTask{LimitTime: seconds(0)}, TaskDeadlineUnknown, "unknown"},
		{"explicit none", WorkTask{LimitTime: seconds(0), LimitType: kind("none")}, TaskDeadlineNone, "none"},
		{"none with seconds", WorkTask{LimitTime: seconds(1), LimitType: kind("none")}, TaskDeadlineUnknown, "none"},
		{"date", WorkTask{LimitTime: seconds(1700000000), LimitType: kind("date")}, TaskDeadlineDate, "date"},
		{"time", WorkTask{LimitTime: seconds(1700000000), LimitType: kind("time")}, TaskDeadlineTime, "time"},
		{"zero date", WorkTask{LimitTime: seconds(0), LimitType: kind("date")}, TaskDeadlineUnknown, "date"},
		{"negative time", WorkTask{LimitTime: seconds(-1), LimitType: kind("time")}, TaskDeadlineUnknown, "time"},
		{"unknown type", WorkTask{LimitTime: seconds(42), LimitType: kind("future")}, TaskDeadlineUnknown, "unknown"},
		{"last representable", WorkTask{LimitTime: seconds(boundary - 1), LimitType: kind("time")}, TaskDeadlineTime, "time"},
		{"first unrepresentable", WorkTask{LimitTime: seconds(boundary), LimitType: kind("time")}, TaskDeadlineUnavailable, "time"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.task.DeadlineState(); got != test.want {
				t.Errorf("DeadlineState = %q, want %q", got, test.want)
			}
			if got := test.task.DeadlineType(); got != test.wantType {
				t.Errorf("DeadlineType = %q, want %q", got, test.wantType)
			}
		})
	}
}
