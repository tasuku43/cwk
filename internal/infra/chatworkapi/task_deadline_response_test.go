package chatworkapi

import (
	"fmt"
	"testing"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

func TestTaskDeadlineResponsePreservesPresenceAcrossRoutes(t *testing.T) {
	for _, route := range []chatwork.Task{chatwork.TaskPersonalTasksList, chatwork.TaskRoomTasksList, chatwork.TaskRoomTasksShow} {
		for _, test := range []struct {
			name, fields string
			wantSeconds  *int64
			wantType     *string
			wantError    bool
		}{
			{name: "missing"},
			{name: "null", fields: `,"limit_time":null,"limit_type":null`},
			{name: "explicit none", fields: `,"limit_time":0,"limit_type":"none"`, wantSeconds: deadlineTestSeconds(0), wantType: deadlineTestType("none")},
			{name: "date", fields: `,"limit_time":1700000000,"limit_type":"date"`, wantSeconds: deadlineTestSeconds(1700000000), wantType: deadlineTestType("date")},
			{name: "unknown type preserved", fields: `,"limit_time":1,"limit_type":"future"`, wantSeconds: deadlineTestSeconds(1), wantType: deadlineTestType("future")},
			{name: "invalid seconds type", fields: `,"limit_time":"123","limit_type":"time"`, wantError: true},
			{name: "invalid precision type", fields: `,"limit_time":1,"limit_type":42`, wantError: true},
		} {
			t.Run(string(route)+"/"+test.name, func(t *testing.T) {
				item := fmt.Sprintf(`{"task_id":4,"room":{"room_id":2},"account":{"account_id":1},"assigned_by_account":{"account_id":2},"message_id":"3","body":"task","status":"open"%s}`, test.fields)
				if route != chatwork.TaskRoomTasksShow {
					item = "[" + item + "]"
				}
				result, err := mapResponse(completeRequest(route), []byte(item))
				if test.wantError {
					if err == nil {
						t.Fatal("wrong JSON field type was accepted")
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Tasks) != 1 {
					t.Fatalf("tasks = %+v", result.Tasks)
				}
				got := result.Tasks[0]
				if (got.LimitTime == nil) != (test.wantSeconds == nil) || (got.LimitType == nil) != (test.wantType == nil) {
					t.Fatalf("presence = %+v", got)
				}
				if got.LimitTime != nil && *got.LimitTime != *test.wantSeconds {
					t.Fatalf("seconds = %d", *got.LimitTime)
				}
				if got.LimitType != nil && *got.LimitType != *test.wantType {
					t.Fatalf("type = %q", *got.LimitType)
				}
			})
		}
	}
}

func deadlineTestSeconds(value int64) *int64 { return &value }
func deadlineTestType(value string) *string  { return &value }
