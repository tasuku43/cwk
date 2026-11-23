package capsule

import (
	"strings"
	"testing"

	"github.com/tasuku43/cwk/internal/app/chatworkcmd"
	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

func TestMessageBodyPatternCandidateSurvivesBodyTruncation(t *testing.T) {
	result := messageFixture()
	body := "[info][title][dtext:task_added][/title][task aid=123 st=open lt=0 ltype=none]synthetic[/task][/info]"
	result.Messages[0].Body = body
	result.Messages[0].BodySegments = &chatwork.MessageBodySegments{Segments: []chatwork.MessageBodySegment{{Kind: chatwork.MessageBodyText, Text: body, SourceEnd: len(body)}}}
	result.Messages[0].BodyPatternCandidate = chatwork.MessageBodyPatternTaskAdded
	got, err := RenderWithOptions(result, Options{MaxBodyBytes: 4, LimitMessageBodies: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "body-pattern-candidate=unverified:task-added body-truncated=true") || !strings.Contains(got, `"[inf"`) {
		t.Fatalf("missing unverified candidate or truncated body: %s", got)
	}
}

func TestMessagePatternInBoundedRelationAndShowContext(t *testing.T) {
	body := "[info][title][dtext:task_added][/title][task aid=123 st=open lt=0 ltype=none]synthetic[/task][/info]"
	setCandidate := func(message *chatwork.Message) {
		message.Body = body
		message.BodySegments = &chatwork.MessageBodySegments{Segments: []chatwork.MessageBodySegment{{Kind: chatwork.MessageBodyText, Text: body, SourceEnd: len(body)}}}
		message.BodyPatternCandidate = chatwork.MessageBodyPatternTaskAdded
	}
	result := resultForTask(chatwork.TaskMessagesShow)
	anchor := result.Messages[0]
	parent := anchor
	parent.Ref = reference(chatwork.ReferenceMessage, "99")
	setCandidate(&parent)
	child := anchor
	child.Ref = reference(chatwork.ReferenceMessage, "101")
	setCandidate(&child)
	result.Messages[0].Replies = []chatwork.Relation{{Kind: "reply", Target: parent.Ref, ExternalID: anchor.Room.Value, Resolved: true}}
	child.Replies = []chatwork.Relation{{Kind: "reply", Target: anchor.Ref, ExternalID: anchor.Room.Value, Resolved: true}}
	result.MessageShowContext = &chatwork.MessageShowContext{Anchor: anchor.Ref, Children: []chatwork.Message{child}, SourceSequences: []int{3}, SourceCount: 4, Coverage: chatwork.Coverage{Kind: "latest_window", Limit: 100, Complete: false}, Access: chatwork.MessageAccessPartial}
	result.MessageRelationResolution = &chatwork.MessageRelationResolution{FetchLimit: 1, FetchAttempts: 1, Targets: []chatwork.MessageRelationTarget{{Target: parent.Ref, State: chatwork.MessageRelationResolvedByFetch, Message: &parent}}}
	got, err := Render(result)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(got, "body-pattern-candidate=unverified:task-added") != 2 || !strings.Contains(got, "reply-child source-sequence=#3 message-ref=101") || !strings.Contains(got, "relation-context provenance=fetched message-ref=99") {
		t.Fatalf("context candidates missing: %s", got)
	}

	list := resultForTask(chatwork.TaskMessagesList)
	setCandidate(&list.Messages[0])
	delivery, err := chatworkcmd.PlanMessageDelivery(list, 1)
	if err != nil {
		t.Fatal(err)
	}
	got, err = RenderWithOptions(list, Options{MaxBytes: 4096, MessageDelivery: &delivery})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) > 4096 || !strings.Contains(got, "body-pattern-candidate=unverified:task-added") || !strings.Contains(got, "delivery max-bytes=4096") {
		t.Fatalf("bounded candidate output invalid: %s", got)
	}
}

func TestMessageShowDisplaysUnverifiedBodyPatternCandidate(t *testing.T) {
	result := resultForTask(chatwork.TaskMessagesShow)
	body := "[info][title][dtext:task_done][/title][task aid=123 st=done lt=0 ltype=none]synthetic[/task][/info]"
	result.Messages[0].Body = body
	result.Messages[0].BodySegments = &chatwork.MessageBodySegments{Segments: []chatwork.MessageBodySegment{{Kind: chatwork.MessageBodyText, Text: body, SourceEnd: len(body)}}}
	result.Messages[0].BodyPatternCandidate = chatwork.MessageBodyPatternTaskDone
	got, err := Render(result)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "body-pattern-candidate=unverified:task-done") || !strings.Contains(got, body) {
		t.Fatalf("missing unverified candidate or original body: %s", got)
	}
}
