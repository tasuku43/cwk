package chatworkapi

import (
	"regexp"
	"strings"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

var taskBodyPattern = regexp.MustCompile(`(?s)^\[info\]\[title\]\[dtext:(task_added|task_done|task_reverted|task_edited)\]\[/title\]\[task aid=([1-9][0-9]{0,31}) st=(open|done) lt=[0-9]+ ltype=(none|date|time)\](.*)\[/task\]\[/info\]$`)
var fileBodyPattern = regexp.MustCompile(`(?s)^(?:.*\n)?\[info\]\[title\]\[dtext:file_uploaded\]\[/title\]\[download:[1-9][0-9]{0,31}\].*\[/download\]\[/info\]$`)

func bodyPatternCandidate(body string, segments *chatwork.MessageBodySegments) chatwork.MessageBodyPatternCandidate {
	if segments == nil || len(segments.Removed) != 0 || len(segments.Segments) != 1 || segments.Segments[0].Kind != chatwork.MessageBodyText || segments.Segments[0].SourceStart != 0 || segments.Segments[0].SourceEnd != len(body) || segments.Segments[0].Text != body {
		return ""
	}
	// More than one wrapper is ambiguous, including an embedded copied example.
	if strings.Count(body, "[dtext:") != 1 || strings.Count(body, "[info]") != 1 || strings.Count(body, "[/info]") != 1 || strings.Count(body, "[title]") != 1 || strings.Count(body, "[/title]") != 1 {
		return ""
	}
	if match := taskBodyPattern.FindStringSubmatch(body); match != nil && strings.Count(body, "[task ") == 1 && strings.Count(body, "[/task]") == 1 && !strings.Contains(body, "[download:") {
		switch {
		case match[1] == "task_added" && match[3] == "open":
			return chatwork.MessageBodyPatternTaskAdded
		case match[1] == "task_done" && match[3] == "done":
			return chatwork.MessageBodyPatternTaskDone
		case match[1] == "task_reverted" && match[3] == "open":
			return chatwork.MessageBodyPatternTaskReverted
		case match[1] == "task_edited" && match[3] == "open":
			return chatwork.MessageBodyPatternTaskEdited
		}
	}
	if fileBodyPattern.MatchString(body) && strings.Count(body, "[download:") == 1 && strings.Count(body, "[/download]") == 1 && !strings.Contains(body, "[task ") {
		return chatwork.MessageBodyPatternFileUploaded
	}
	return ""
}

func completionEvidence(body string, candidate chatwork.MessageBodyPatternCandidate) *chatwork.MessageCompletionEvidence {
	if candidate != chatwork.MessageBodyPatternTaskDone {
		return nil
	}
	match := taskBodyPattern.FindStringSubmatch(body)
	if match == nil {
		return nil
	}
	return &chatwork.MessageCompletionEvidence{AssigneeText: match[2], TaskBody: match[5]}
}
