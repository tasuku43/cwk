package chatworkapi

import (
	"fmt"
	"testing"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

func TestMessageUpdateTimeWirePresence(t *testing.T) {
	for _, route := range []chatwork.Task{chatwork.TaskMessagesList, chatwork.TaskMessagesShow} {
		for _, tt := range []struct {
			name, field string
			want        *int64
			invalid     bool
		}{
			{name: "missing"}, {name: "null", field: `,"update_time":null`},
			{name: "zero", field: `,"update_time":0`, want: deadlineTestSeconds(0)},
			{name: "negative", field: `,"update_time":-1`, want: deadlineTestSeconds(-1)},
			{name: "positive", field: `,"update_time":1700000001`, want: deadlineTestSeconds(1700000001)},
			{name: "string", field: `,"update_time":"1"`, invalid: true},
			{name: "fraction", field: `,"update_time":1.5`, invalid: true},
		} {
			t.Run(string(route)+"/"+tt.name, func(t *testing.T) {
				body := fmt.Sprintf(`{"message_id":"3","account":{"account_id":1,"name":"A"},"body":"x","send_time":1%s}`, tt.field)
				if route == chatwork.TaskMessagesList {
					body = "[" + body + "]"
				}
				result, err := mapResponse(completeRequest(route), []byte(body))
				if tt.invalid {
					if err == nil {
						t.Fatal("invalid update_time accepted")
					}
					return
				}
				if err != nil || len(result.Messages) != 1 {
					t.Fatalf("result=%+v err=%v", result, err)
				}
				got := result.Messages[0].UpdateTime
				if (got == nil) != (tt.want == nil) || got != nil && *got != *tt.want {
					t.Fatalf("update_time=%v want=%v", got, tt.want)
				}
			})
		}
	}
}
