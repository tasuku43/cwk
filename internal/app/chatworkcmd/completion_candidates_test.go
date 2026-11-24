package chatworkcmd

import (
	"context"
	"testing"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
	"github.com/tasuku43/cwk/internal/domain/fault"
)

func TestCompletionCandidatesUseDoneWindowBeforeMessageReferenceFilter(t *testing.T) {
	room := relationshipReference(t, chatwork.ReferenceRoom, "42")
	message := relationshipReference(t, chatwork.ReferenceMessage, "100")
	original := relationshipReference(t, chatwork.ReferenceMessage, "101")
	const body = "[info][title][dtext:task_done][/title][task aid=8 st=done lt=0 ltype=none]synthetic[/task][/info]"
	messageResult := chatwork.Result{Task: chatwork.TaskMessagesShow, Coverage: chatwork.Coverage{Kind: "single_operation", Complete: true}, Messages: []chatwork.Message{{
		Ref: message, Room: room, Sender: chatwork.Account{Ref: relationshipReference(t, chatwork.ReferenceAccount, "9")}, Body: body,
		BodySegments:         &chatwork.MessageBodySegments{Segments: []chatwork.MessageBodySegment{{Kind: chatwork.MessageBodyText, Text: body, SourceEnd: len(body)}}},
		BodyPatternCandidate: chatwork.MessageBodyPatternTaskDone, CompletionEvidence: &chatwork.MessageCompletionEvidence{AssigneeText: "8", TaskBody: "synthetic"},
	}}}
	first := messageResourcesTask(t, room, original, "601", "synthetic")
	first.Status = "done"
	second := messageResourcesTask(t, room, original, "602", "synthetic")
	second.Status = "done"
	different := messageResourcesTask(t, room, original, "603", "different")
	different.Status = "done"
	for _, test := range []struct {
		name      string
		tasks     []chatwork.WorkTask
		message   chatwork.Result
		wantCount int
		available bool
	}{
		{"unique", []chatwork.WorkTask{first, different}, messageResult, 1, true},
		{"ambiguous", []chatwork.WorkTask{first, second}, messageResult, 2, true},
		{"no match remains unknown", []chatwork.WorkTask{different}, messageResult, 0, true},
		{"unsupported body unavailable", []chatwork.WorkTask{first}, func() chatwork.Result {
			result := messageResult
			result.Messages = append([]chatwork.Message(nil), result.Messages...)
			result.Messages[0].CompletionEvidence = nil
			return result
		}(), 0, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			port := &messageResourcesPort{steps: []messageResourcesStep{
				{task: chatwork.TaskRoomTasksList, result: chatwork.Result{Task: chatwork.TaskRoomTasksList, Coverage: messageResourcesCoverage(), Tasks: []chatwork.WorkTask{}}},
				{task: chatwork.TaskRoomTasksList, result: chatwork.Result{Task: chatwork.TaskRoomTasksList, Coverage: messageResourcesCoverage(), Tasks: test.tasks}},
				{task: chatwork.TaskMessagesShow, result: test.message},
			}}
			request := chatwork.Request{Task: chatwork.TaskMessagesResources, Room: room, Message: message, MessageResourcesKind: chatwork.MessageResourceTasks, MessageTaskCandidates: true}
			result, err := New(port).Execute(context.Background(), testBinding(t), request)
			if err != nil {
				t.Fatal(err)
			}
			candidates := result.MessageResources.Candidates
			if len(port.requests) != 3 || port.requests[0].Status != "open" || port.requests[1].Status != "done" || port.requests[2].Message != message || candidates == nil || candidates.Available != test.available || len(candidates.Matches) != test.wantCount || len(result.MessageResources.Tasks.Done.Matches) != 0 {
				t.Fatalf("unexpected result or calls: %+v %+v", result.MessageResources, port.requests)
			}
		})
	}
}

func TestCompletionCandidateMessageFaultReturnsNoPartialResult(t *testing.T) {
	room := relationshipReference(t, chatwork.ReferenceRoom, "42")
	message := relationshipReference(t, chatwork.ReferenceMessage, "100")
	window := chatwork.Result{Task: chatwork.TaskRoomTasksList, Coverage: messageResourcesCoverage(), Tasks: []chatwork.WorkTask{}}
	port := &messageResourcesPort{steps: []messageResourcesStep{{task: chatwork.TaskRoomTasksList, result: window}, {task: chatwork.TaskRoomTasksList, result: window}, {task: chatwork.TaskMessagesShow, err: fault.New(fault.KindPermission, "chatwork_permission_denied", "denied", false)}}}
	result, err := New(port).Execute(context.Background(), testBinding(t), chatwork.Request{Task: chatwork.TaskMessagesResources, Room: room, Message: message, MessageResourcesKind: chatwork.MessageResourceTasks, MessageTaskCandidates: true})
	if err == nil || result.MessageResources != nil || result.Task != "" {
		t.Fatalf("message fault returned partial data: %+v, %v", result, err)
	}
}

func TestCompletionCandidateMessageCancellationReturnsNoPartialResult(t *testing.T) {
	room := relationshipReference(t, chatwork.ReferenceRoom, "42")
	message := relationshipReference(t, chatwork.ReferenceMessage, "100")
	window := chatwork.Result{Task: chatwork.TaskRoomTasksList, Coverage: messageResourcesCoverage(), Tasks: []chatwork.WorkTask{}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	port := &messageResourcesPort{steps: []messageResourcesStep{{task: chatwork.TaskRoomTasksList, result: window}, {task: chatwork.TaskRoomTasksList, result: window}, {task: chatwork.TaskMessagesShow, result: chatwork.Result{Task: chatwork.TaskMessagesShow}}}, cancel: cancel, cancelAfter: 3}
	result, err := New(port).Execute(ctx, testBinding(t), chatwork.Request{Task: chatwork.TaskMessagesResources, Room: room, Message: message, MessageResourcesKind: chatwork.MessageResourceTasks, MessageTaskCandidates: true})
	structured, ok := fault.PublicCopy(err)
	if !ok || structured.Code != "operation_canceled" || result.MessageResources != nil || result.Task != "" || len(port.requests) != 3 {
		t.Fatalf("message cancellation returned partial data: %+v, %v, %+v", result, err, port.requests)
	}
}
