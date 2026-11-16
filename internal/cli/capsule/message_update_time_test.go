package capsule

import (
	"strings"
	"testing"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

func TestMessageUpdateTimeOptionalProjection(t *testing.T) {
	for _, tt := range []struct {
		name    string
		value   *int64
		present bool
	}{
		{"missing", nil, false}, {"zero", updateTimeTestPointer(0), false}, {"negative", updateTimeTestPointer(-1), false}, {"positive", updateTimeTestPointer(1700000001), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, task := range []chatwork.Task{chatwork.TaskMessagesList, chatwork.TaskMessagesShow} {
				result := resultForTask(task)
				result.Messages[0].UpdateTime = tt.value
				got, err := RenderWithOptions(result, Options{IncludeSendTimeJST: true})
				if err != nil {
					t.Fatal(err)
				}
				if strings.Contains(got, " update-time=1700000001") != tt.present {
					t.Fatalf("%s: %s", task, got)
				}
				if strings.Contains(got, "update-time=0") || strings.Contains(got, "update-time=-") {
					t.Fatalf("invalid update projection: %s", got)
				}
			}
		})
	}
}
