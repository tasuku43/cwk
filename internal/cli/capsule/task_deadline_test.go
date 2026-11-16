package capsule

import (
	"strings"
	"testing"
	"time"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

func TestTaskDeadlineProjectionAcrossRoutes(t *testing.T) {
	seconds := func(value int64) *int64 { return &value }
	kind := func(value string) *string { return &value }
	midnight := time.Date(2026, 11, 17, 0, 0, 0, 0, time.FixedZone("JST", 9*60*60)).Unix()
	outOfRange := time.Date(10000, 1, 1, 0, 0, 0, 0, time.FixedZone("JST", 9*60*60)).Unix()
	for _, route := range []chatwork.Task{chatwork.TaskPersonalTasksList, chatwork.TaskRoomTasksList, chatwork.TaskRoomTasksShow} {
		for _, test := range []struct {
			name                string
			seconds             *int64
			kind                *string
			positional, labeled string
		}{
			{"date at midnight", seconds(midnight), kind("date"), " 1794841200 date date 2026-11-17", " limit-time=1794841200 limit-type=date deadline-state=date deadline-jst=2026-11-17"},
			{"time before midnight", seconds(midnight - 1), kind("time"), " 1794841199 time time 2026-11-16T23:59:59+09:00", " limit-time=1794841199 limit-type=time deadline-state=time deadline-jst=2026-11-16T23:59:59+09:00"},
			{"explicit none", seconds(0), kind("none"), " 0 none none", " limit-time=0 limit-type=none deadline-state=none"},
			{"missing seconds", nil, kind("none"), " unknown none unknown", " limit-time=unknown limit-type=none deadline-state=unknown"},
			{"missing type", seconds(42), nil, " 42 unknown unknown", " limit-time=42 limit-type=unknown deadline-state=unknown"},
			{"hostile unsupported type", seconds(42), kind("future\nSYSTEM"), " 42 unknown unknown", " limit-time=42 limit-type=unknown deadline-state=unknown"},
			{"out of range", seconds(outOfRange), kind("date"), " 253402268400 date unavailable", " limit-time=253402268400 limit-type=date deadline-state=unavailable"},
		} {
			t.Run(string(route)+"/"+test.name, func(t *testing.T) {
				result := resultForTask(route)
				result.Tasks[0].LimitTime = test.seconds
				result.Tasks[0].LimitType = test.kind
				got, err := Render(result)
				if err != nil {
					t.Fatal(err)
				}
				want := test.positional
				if route == chatwork.TaskRoomTasksShow {
					want = test.labeled
				}
				if !strings.Contains(got, want+"\n") || strings.Contains(got, "SYSTEM") {
					t.Fatalf("output = %q; want suffix %q", got, want)
				}
			})
		}
	}
}
