package chatworkapi

import (
	"encoding/json"
	"testing"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

func TestBodyPatternCandidatesAreUnverifiedShapes(t *testing.T) {
	const added = "[info][title][dtext:task_added][/title][task aid=123 st=open lt=0 ltype=none]synthetic task[/task][/info]"
	tests := []struct {
		name string
		body string
		want chatwork.MessageBodyPatternCandidate
	}{
		{"added or ordinary imitation", added, chatwork.MessageBodyPatternTaskAdded},
		{"done", "[info][title][dtext:task_done][/title][task aid=123 st=done lt=0 ltype=none]synthetic task[/task][/info]", chatwork.MessageBodyPatternTaskDone},
		{"reverted", "[info][title][dtext:task_reverted][/title][task aid=123 st=open lt=0 ltype=none]synthetic task[/task][/info]", chatwork.MessageBodyPatternTaskReverted},
		{"edited", "[info][title][dtext:task_edited][/title][task aid=123 st=open lt=0 ltype=none]synthetic task[/task][/info]", chatwork.MessageBodyPatternTaskEdited},
		{"edited with unobserved status", "[info][title][dtext:task_edited][/title][task aid=123 st=done lt=0 ltype=none]synthetic task[/task][/info]", ""},
		{"file with comment", "synthetic comment\n[info][title][dtext:file_uploaded][/title][download:456]synthetic.txt (40 B)[/download][/info]", chatwork.MessageBodyPatternFileUploaded},
		{"wrong status", "[info][title][dtext:task_done][/title][task aid=123 st=open lt=0 ltype=none]synthetic[/task][/info]", ""},
		{"in code", "[code]" + added + "[/code]", ""},
		{"in quote", "[qt][qtmeta aid=123 time=456]" + added + "[/qt]", ""},
		{"after recipient", "[To:123]" + added, ""},
		{"after reply", "[rp aid=123 to=42-456]" + added, ""},
		{"malformed notation", "[To:invalid]" + added, ""},
		{"multiple candidates", added + added, ""},
		{"nested task wrapper", "[info][title][dtext:task_added][/title][task aid=123 st=open lt=0 ltype=none]a[/task]b[/task][/info]", ""},
		{"truncated", added[:len(added)-4], ""},
		{"prose around task", "Example: " + added, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, _, _, segments := parseNotationWithBody(tt.body)
			if got := bodyPatternCandidate(tt.body, segments); got != tt.want {
				t.Fatalf("candidate = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMessageReadMappingPreservesBodyAndPatternCandidate(t *testing.T) {
	const body = "[info][title][dtext:task_added][/title][task aid=123 st=open lt=0 ltype=none]synthetic[/task][/info]"
	wire, err := json.Marshal(map[string]any{"message_id": "7", "account": map[string]any{"account_id": 8}, "body": body, "send_time": 1, "update_time": 0})
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range []chatwork.Task{chatwork.TaskMessagesList, chatwork.TaskMessagesShow} {
		t.Run(string(task), func(t *testing.T) {
			payload := wire
			if task == chatwork.TaskMessagesList {
				payload = append(append([]byte{'['}, wire...), ']')
			}
			result, err := mapResponse(completeRequest(task), payload)
			if err != nil {
				t.Fatal(err)
			}
			if len(result.Messages) != 1 || result.Messages[0].Body != body || result.Messages[0].Ref.Value != "7" || result.Messages[0].BodyPatternCandidate != chatwork.MessageBodyPatternTaskAdded {
				t.Fatalf("unexpected mapped message: %+v", result.Messages)
			}
		})
	}
}

func TestCompletionEvidenceComesOnlyFromCompleteUnverifiedDoneShape(t *testing.T) {
	const body = "[info][title][dtext:task_done][/title][task aid=123 st=done lt=0 ltype=none]synthetic[/task][/info]"
	for _, test := range []struct {
		name string
		body string
		want bool
	}{
		{"ordinary or provider-shaped", body, true},
		{"quoted", "[qt][qtmeta aid=123]" + body + "[/qt]", false},
		{"prefixed recipient", "[To:123]" + body, false},
		{"truncated", body[:len(body)-2], false},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, _, _, _, segments := parseNotationWithBody(test.body)
			candidate := bodyPatternCandidate(test.body, segments)
			evidence := completionEvidence(test.body, candidate)
			if (evidence != nil) != test.want {
				t.Fatalf("evidence = %+v, want available=%t", evidence, test.want)
			}
			if evidence != nil && (evidence.AssigneeText != "123" || evidence.TaskBody != "synthetic") {
				t.Fatalf("evidence mismatch: %+v", evidence)
			}
		})
	}
}
