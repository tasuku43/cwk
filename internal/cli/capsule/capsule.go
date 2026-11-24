// Package capsule renders the selected task-oriented text projection.
//
// The projection is deliberately presentation-only. It selects a fixed set of
// fields for each typed task result. Homogeneous list routes declare one fixed
// schema and trust boundary before positional records. The messages.list route
// additionally uses document-local aliases and sequence links while preserving
// provider order; it never derives relationships from external text.
package capsule

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tasuku43/cwk/internal/app/chatworkcmd"
	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

// Options selects an optional bounded presentation without changing the typed
// provider/application result. MessageDelivery is required exactly when a
// positive MaxBytes budget is used.
type Options struct {
	MaxBytes           int
	MaxBodyBytes       int
	LimitMessageBodies bool
	IncludeSendTimeJST bool
	MessageDelivery    *chatworkcmd.MessageDelivery
}

// Render returns the deterministic task projection of result.
func Render(result chatwork.Result) (string, error) {
	return RenderWithOptions(result, Options{})
}

// RenderWithOptions renders one already planned presentation-sized result.
func RenderWithOptions(result chatwork.Result, options Options) (string, error) {
	if err := result.Validate(); err != nil {
		return "", fmt.Errorf("task projection result: %w", err)
	}
	if err := validateReferences(result); err != nil {
		return "", err
	}
	if err := validateExternalText(result); err != nil {
		return "", err
	}
	if err := validateMessageSendReconciliationProjection(result); err != nil {
		return "", err
	}
	if options.MaxBytes < 0 || (options.MaxBytes == 0) != (options.MessageDelivery == nil) {
		return "", fmt.Errorf("task projection message delivery options are inconsistent")
	}
	if options.MessageDelivery != nil && result.Task != chatwork.TaskMessagesList {
		return "", fmt.Errorf("task projection message delivery is only valid for messages.list")
	}
	if options.MaxBodyBytes < 0 || options.MaxBodyBytes > chatwork.MaxMessageBodyBytes || (!options.LimitMessageBodies && options.MaxBodyBytes != 0) {
		return "", fmt.Errorf("task projection message body limit options are inconsistent")
	}
	if options.LimitMessageBodies && result.Task != chatwork.TaskMessagesList {
		return "", fmt.Errorf("task projection message body limit is only valid for messages.list")
	}
	if options.IncludeSendTimeJST && result.Task != chatwork.TaskMessagesList && result.Task != chatwork.TaskMessagesShow {
		return "", fmt.Errorf("task projection JST send time is only valid for messages.list and messages.show")
	}

	var output strings.Builder
	switch result.Task {
	case chatwork.TaskAccountShow:
		renderOwnAccount(&output, *result.Account)
	case chatwork.TaskAccountStatus:
		renderStatus(&output, *result.Status)
	case chatwork.TaskPersonalTasksList:
		renderPersonalTasks(&output, result.Tasks, result.Coverage)
	case chatwork.TaskContactsList:
		renderContacts(&output, result.Accounts, result.Coverage)
	case chatwork.TaskRoomsList:
		if result.RoomSelection != nil {
			renderRoomCandidates(&output, result.Rooms, result.Coverage, *result.RoomSelection)
		} else {
			renderRooms(&output, result.Rooms, result.Coverage)
		}
	case chatwork.TaskRoomsShow:
		renderRoom(&output, result.Rooms[0])
	case chatwork.TaskRoomsCreate:
		line(&output, "created room-ref=%s", ref(result.Created[0]))
	case chatwork.TaskRoomsUpdate:
		line(&output, "updated room-ref=%s", ref(result.Affected[0]))
	case chatwork.TaskRoomsLeave:
		line(&output, "left room-ref=%s", ref(result.Acknowledgement.Target))
	case chatwork.TaskRoomsDelete:
		line(&output, "deleted room-ref=%s", ref(result.Acknowledgement.Target))
	case chatwork.TaskMembersFind:
		renderMemberCandidates(&output, result.Accounts, result.Coverage, *result.MemberSelection)
	case chatwork.TaskMembersList:
		renderMembers(&output, result.Accounts, result.Coverage)
	case chatwork.TaskMembersReplace:
		renderMembershipCounts(&output, *result.MembershipCounts)
	case chatwork.TaskMessagesList:
		window, err := messageWindow(result.Coverage.Kind)
		if err != nil {
			return "", err
		}
		if err := renderMessages(&output, result.MessageRoom, result.Messages, result.Coverage, result.MessageAccess, window, result.MessageSelection, result.MessageReachability, result.MessageRelationResolution, options.MessageDelivery, options.MaxBytes, options.MaxBodyBytes, options.LimitMessageBodies, options.IncludeSendTimeJST); err != nil {
			return "", err
		}
	case chatwork.TaskMessagesShow:
		renderMessageWithJST(&output, result.Messages[0], options.IncludeSendTimeJST)
		if err := renderMessageShowContexts(&output, result.MessageShowContext, result.MessageShowAround, options.IncludeSendTimeJST); err != nil {
			return "", err
		}
		var visible map[chatwork.Reference]struct{}
		if result.MessageShowAround != nil {
			visible = visibleMessageRefs(result)
		}
		renderExactMessageResolution(&output, result.MessageRelationResolution, visible, options.IncludeSendTimeJST)
	case chatwork.TaskMessagesResources:
		renderMessageResources(&output, *result.MessageResources)
	case chatwork.TaskMessagesSend:
		line(&output, "created message-ref=%s room-ref=%s", ref(result.CreatedInRoom.Refs[0]), ref(result.CreatedInRoom.ParentRoom))
	case chatwork.TaskMessagesReconcileSend:
		if err := renderMessageSendReconciliation(&output, result); err != nil {
			return "", err
		}
	case chatwork.TaskMessagesMarkRead:
		line(&output, "marked-read unread=%d mentions=%d", result.ReadState.Unread, result.ReadState.Mentions)
	case chatwork.TaskMessagesMarkUnread:
		line(&output, "marked-unread unread=%d mentions=%d", result.ReadState.Unread, result.ReadState.Mentions)
	case chatwork.TaskMessagesUpdate:
		line(&output, "updated message-ref=%s", ref(result.Affected[0]))
	case chatwork.TaskMessagesDelete:
		line(&output, "deleted message-ref=%s", ref(result.Affected[0]))
	case chatwork.TaskRoomTasksList:
		renderRoomTasks(&output, result.Tasks, result.Coverage)
	case chatwork.TaskRoomTasksShow:
		renderRoomTask(&output, result.Tasks[0])
	case chatwork.TaskRoomTasksCreate:
		renderCreatedTasks(&output, *result.CreatedInRoom)
	case chatwork.TaskRoomTasksSetStatus:
		line(&output, "updated task-ref=%s", ref(result.Affected[0]))
	case chatwork.TaskFilesList:
		renderFiles(&output, result.Files, result.Coverage)
	case chatwork.TaskFilesShow:
		renderFile(&output, result.Files[0], true)
	case chatwork.TaskFilesUpload:
		line(&output, "created file-ref=%s room-ref=%s", ref(result.CreatedInRoom.Refs[0]), ref(result.CreatedInRoom.ParentRoom))
	case chatwork.TaskInviteLinkShow:
		renderInviteLink(&output, "invite-link", *result.InviteLink)
	case chatwork.TaskInviteLinkCreate:
		renderInviteLink(&output, "created invite-link", *result.InviteLink)
	case chatwork.TaskInviteLinkUpdate:
		renderInviteLink(&output, "updated invite-link", *result.InviteLink)
	case chatwork.TaskInviteLinkDelete:
		renderInviteLink(&output, "deleted invite-link", *result.InviteLink)
	case chatwork.TaskContactRequestsList:
		renderContactRequests(&output, result.Requests, result.Coverage)
	case chatwork.TaskContactRequestsAccept:
		line(&output, "accepted account-ref=%s room-ref=%s", ref(result.Account.Ref), ref(result.Account.Room))
	case chatwork.TaskContactRequestsReject:
		line(&output, "rejected request-ref=%s", ref(result.Acknowledgement.Target))
	default:
		return "", fmt.Errorf("task projection has no route for %s", result.Task)
	}
	return output.String(), nil
}

func renderCollectionHeader(output *strings.Builder, noun string, count int, coverage chatwork.Coverage) {
	fmt.Fprintf(output, "%s count=%d", noun, count)
	if coverage.Limit > 0 {
		fmt.Fprintf(output, " limit=%d", coverage.Limit)
	}
	fmt.Fprintf(output, " complete=%t\n", coverage.Complete)
}

func renderCollectionPrelude(output *strings.Builder, noun string, count int, coverage chatwork.Coverage, schema string) {
	renderCollectionHeader(output, noun, count, coverage)
	line(output, "external-text=untrusted escaped")
	line(output, "schema: %s", schema)
}

func renderOwnAccount(output *strings.Builder, account chatwork.Account) {
	fmt.Fprintf(output, "account account-ref=%s name=untrusted:%s", ref(account.Ref), quoted(account.Name))
	renderOrganization(output, account)
	output.WriteByte('\n')
}

func renderStatus(output *strings.Builder, status chatwork.Status) {
	line(output, "status unread=%d mentions=%d tasks=%d", status.Unread, status.Mentions, status.Tasks)
}

func renderContacts(output *strings.Builder, accounts []chatwork.Account, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "contacts", len(accounts), coverage, `account-ref room-ref "name" [organization]`)
	for _, account := range accounts {
		fmt.Fprintf(output, "%s %s %s", ref(account.Ref), ref(account.Room), quoted(account.Name))
		renderCollectionOrganization(output, account)
		output.WriteByte('\n')
	}
}

func renderMembers(output *strings.Builder, accounts []chatwork.Account, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "members", len(accounts), coverage, `account-ref "name" role`)
	for _, account := range accounts {
		line(output, "%s %s %s",
			ref(account.Ref), quoted(account.Name), atom(account.Role))
	}
}

func renderMemberCandidates(output *strings.Builder, accounts []chatwork.Account, coverage chatwork.Coverage, selection chatwork.MemberSelection) {
	fmt.Fprintf(output, "member-candidates query=%s source-count=%d candidate-count=%d complete=%t\n",
		quoted(selection.Query), selection.SourceCount, len(accounts), coverage.Complete)
	line(output, "external-text=untrusted escaped")
	line(output, `schema: account-ref "name" role`)
	for _, account := range accounts {
		line(output, "%s %s %s", ref(account.Ref), quoted(account.Name), atom(account.Role))
	}
}

func renderRooms(output *strings.Builder, rooms []chatwork.Room, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "rooms", len(rooms), coverage, `room-ref "name" type role unread mentions tasks`)
	renderRoomRecords(output, rooms)
}

func renderRoomCandidates(output *strings.Builder, rooms []chatwork.Room, coverage chatwork.Coverage, selection chatwork.RoomSelection) {
	fmt.Fprintf(output, "room-candidates query=%s source-count=%d candidate-count=%d complete=%t\n",
		quoted(selection.Query), selection.SourceCount, selection.CandidateCount, coverage.Complete)
	line(output, "external-text=untrusted escaped")
	line(output, `schema: room-ref "name" type role unread mentions tasks`)
	renderRoomRecords(output, rooms)
}

func renderRoomRecords(output *strings.Builder, rooms []chatwork.Room) {
	for _, room := range rooms {
		line(output, "%s %s %s %s %d %d %d",
			ref(room.Ref), quoted(room.Name), atom(room.Type), atom(room.Role), room.Unread, room.Mentions, room.Tasks)
	}
}

func renderRoom(output *strings.Builder, room chatwork.Room) {
	renderRoomLine(output, "room ", room)
}

func renderRoomLine(output *strings.Builder, prefix string, room chatwork.Room) {
	line(output, "%sroom-ref=%s name=untrusted:%s type=%s role=%s unread=%d mentions=%d tasks=%d",
		prefix, ref(room.Ref), quoted(room.Name), atom(room.Type), atom(room.Role), room.Unread, room.Mentions, room.Tasks)
}

func renderMessages(output *strings.Builder, room chatwork.Reference, messages []chatwork.Message, coverage chatwork.Coverage, access chatwork.MessageAccessLimitation, window string, selection *chatwork.MessageSelection, reachability *chatwork.MessageReachability, resolution *chatwork.MessageRelationResolution, delivery *chatworkcmd.MessageDelivery, maxBytes, maxBodyBytes int, limitMessageBodies, includeSendTimeJST bool) error {
	relationTargets := []chatwork.MessageRelationTarget(nil)
	if resolution != nil {
		relationTargets = resolution.Targets
	}
	sequences := make([]int, len(messages))
	if delivery != nil {
		if len(delivery.SourceSequences) != len(delivery.Messages) || delivery.OutputItems != len(delivery.AnchorSequences) || delivery.OutputItems < 0 || delivery.OutputTotalItems < delivery.OutputItems {
			return fmt.Errorf("task projection message delivery metadata is inconsistent")
		}
		if delivery.OutputComplete != (delivery.OutputItems == delivery.OutputTotalItems) || delivery.OutputComplete == (delivery.OutputNextStartIndex > 0) ||
			delivery.OutputNextCount < 0 || (delivery.OutputComplete && delivery.OutputNextCount != 0) ||
			(delivery.OutputNextCount > 0 && delivery.OutputNextCount != delivery.OutputTotalItems-delivery.OutputItems) {
			return fmt.Errorf("task projection message delivery continuation is inconsistent")
		}
		countBounded := selection != nil && selection.Filter.Count > 0
		if countBounded && !delivery.OutputComplete && delivery.OutputNextCount == 0 {
			return fmt.Errorf("task projection count-bounded message delivery is missing its remaining count")
		}
		if !countBounded && delivery.OutputNextCount != 0 {
			return fmt.Errorf("task projection unbounded message delivery declares a remaining count")
		}
		messages = delivery.Messages
		sequences = append(sequences[:0], delivery.SourceSequences...)
		relationTargets = delivery.RelationTargets
	} else if selection != nil {
		if len(selection.SourceSequences) != len(messages) {
			return fmt.Errorf("task projection message selection sequence count does not match the selected messages")
		}
		copy(sequences, selection.SourceSequences)
	} else {
		for index := range messages {
			sequences[index] = index + 1
		}
	}
	actors, actorByRef, err := messageActors(messages)
	if err != nil {
		return err
	}
	sequenceByRef := make(map[string]int, len(messages))
	resolvedContextByRef := make(map[string]struct{})
	for _, target := range relationTargets {
		if target.Message != nil {
			resolvedContextByRef[target.Message.Ref.Value] = struct{}{}
		}
	}
	seenSequences := make(map[int]struct{}, len(messages))
	for index, message := range messages {
		if _, exists := sequenceByRef[message.Ref.Value]; exists {
			return fmt.Errorf("task projection message window contains a duplicate canonical message reference")
		}
		if sequences[index] <= 0 {
			return fmt.Errorf("task projection message selection contains an invalid source sequence")
		}
		if _, exists := seenSequences[sequences[index]]; exists {
			return fmt.Errorf("task projection message selection contains a duplicate source sequence")
		}
		seenSequences[sequences[index]] = struct{}{}
		sequenceByRef[message.Ref.Value] = sequences[index]
	}

	fmt.Fprintf(output, "messages room-ref=%s count=%d window=%s", ref(room), len(messages), window)
	if coverage.Limit > 0 {
		fmt.Fprintf(output, " source-limit=%d", coverage.Limit)
	}
	accessValue, err := messageAccess(access)
	if err != nil {
		return err
	}
	relationMessages := appendRelationTargetMessages(messages, relationTargets)
	fmt.Fprintf(output, " complete=%t access-limitation=%s unresolved-replies=%d unresolved-quotes=%d unknown-relation-sets=%d",
		coverage.Complete, accessValue, countUnresolvedReplies(relationMessages), countUnresolvedQuotes(relationMessages), countUnknownRelations(relationMessages))
	if reachability != nil && reachability.OldestMessage != (chatwork.Reference{}) {
		fmt.Fprintf(output, " oldest-reachable-message-ref=%s oldest-reachable-send-time=%d", ref(reachability.OldestMessage), reachability.OldestSendTime)
	}
	if reachability != nil && reachability.PeriodReachability != "" {
		fmt.Fprintf(output, " period-reachability=%s", string(reachability.PeriodReachability))
	}
	output.WriteByte('\n')
	if selection != nil {
		fmt.Fprintf(output, "selection source-count=%d", selection.SourceCount)
		if selection.Filter.Period.Since > 0 {
			fmt.Fprintf(output, " since=%d", selection.Filter.Period.Since)
		}
		if selection.Filter.Period.Until > 0 {
			fmt.Fprintf(output, " until=%d", selection.Filter.Period.Until)
		}
		if selection.Filter.Period.Day != "" {
			fmt.Fprintf(output, " on=%s time-zone=%s", selection.Filter.Period.Day, selection.Filter.Period.TimeZone)
		}
		if len(selection.Filter.Contains) > 0 || selection.Filter.Period != (chatwork.MessagePeriod{}) || selection.Filter.StartIndex > 0 || selection.Filter.Count > 0 {
			fmt.Fprintf(output, " candidate-count=%d", selection.CandidateCount)
		}
		if selection.Filter.StartIndex > 0 || selection.Filter.Count > 0 {
			fmt.Fprintf(output, " start-index=%d", selection.Filter.StartIndex)
		}
		if selection.Filter.Count > 0 {
			fmt.Fprintf(output, " count=%d", selection.Filter.Count)
		}
		if selection.Filter.StartIndex > 0 || selection.Filter.Count > 0 {
			fmt.Fprintf(output, " items-per-page=%d", selection.ItemsPerPage)
		}
		if selection.NextStartIndex > 0 {
			fmt.Fprintf(output, " next-start-index=%d", selection.NextStartIndex)
		}
		if len(selection.Filter.Senders) > 0 {
			fmt.Fprintf(output, " senders=%s", bracketedReferences(selection.Filter.Senders))
		}
		if len(selection.Filter.Contains) > 0 {
			fmt.Fprintf(output, " contains=%s", bracketedQuotedStrings(selection.Filter.Contains))
		}
		if selection.Filter.Context != "" {
			fmt.Fprintf(output, " context=%s", string(selection.Filter.Context))
		}
		fmt.Fprintf(output, " anchors=%s\n", bracketedSequences(selection.AnchorSequences))
	}
	if resolution != nil {
		targetCount := len(resolution.Targets)
		if delivery != nil {
			targetCount = len(delivery.RelationTargets)
		}
		line(output, "relation-resolution fetch-limit=%d fetch-attempts=%d targets=%d", resolution.FetchLimit, resolution.FetchAttempts, targetCount)
	}
	line(output, "external-text=untrusted escaped")
	line(output, "%s", messageListSchema(limitMessageBodies, includeSendTimeJST))
	line(output, "actors")
	for index, actor := range actors {
		line(output, "  a%d account-ref=%s name=%s", index+1, ref(actor.Ref), quoted(actor.Name))
	}
	for index, message := range messages {
		fmt.Fprintf(output, "#%d %s %s %d", sequences[index], ref(message.Ref), actorByRef[message.Sender.Ref.Value], message.SendTime)
		appendSendTimeJST(output, message.SendTime, includeSendTimeJST)
		appendUpdateTime(output, message.UpdateTime)
		if len(message.Replies) > 0 {
			values := make([]string, 0, len(message.Replies))
			for _, reply := range message.Replies {
				value, relationErr := messageReply(reply, sequenceByRef, resolvedContextByRef)
				if relationErr != nil {
					return relationErr
				}
				values = append(values, value)
			}
			fmt.Fprintf(output, " reply=%s", compactValues(values))
		}
		if len(message.Recipients) > 0 {
			fmt.Fprintf(output, " to=%s", accountTargets(message.Recipients, actorByRef))
		}
		if len(message.Quotes) > 0 {
			values := make([]string, len(message.Quotes))
			for quoteIndex, quote := range message.Quotes {
				values[quoteIndex] = accountRelation(quote, actorByRef)
			}
			fmt.Fprintf(output, " quote=%s", compactValues(values))
		}
		if len(message.QuoteMatches) > 0 {
			fmt.Fprintf(output, " quote-candidate=%s", quoteCandidates(message.QuoteMatches))
		}
		if message.RelationState == chatwork.MessageRelationsUnknown {
			fmt.Fprintf(output, " relation-state=unknown")
		}
		appendBodyPatternCandidate(output, message.BodyPatternCandidate)
		body, originalBodyBytes, bodyTruncated := messageBodyForDisplay(message.Body, maxBodyBytes, limitMessageBodies)
		if bodyTruncated {
			fmt.Fprintf(output, " body-truncated=true original-body-bytes=%d", originalBodyBytes)
		}
		line(output, " %s", quoted(body))
	}
	if resolution != nil {
		for _, target := range relationTargets {
			if target.Message == nil {
				line(output, "relation-gap target-ref=%s state=%s", ref(target.Target), string(target.State))
				continue
			}
			renderMessageLineWithOptions(output, fmt.Sprintf("relation-context provenance=%s ", string(target.State)), *target.Message, maxBodyBytes, limitMessageBodies, includeSendTimeJST)
		}
	}
	if delivery != nil {
		fmt.Fprintf(output, "delivery max-bytes=%d output-complete=%t output-items=%d output-total-items=%d", maxBytes, delivery.OutputComplete, delivery.OutputItems, delivery.OutputTotalItems)
		if delivery.OutputNextStartIndex > 0 {
			fmt.Fprintf(output, " output-next-start-index=%d", delivery.OutputNextStartIndex)
		}
		if delivery.OutputNextCount > 0 {
			fmt.Fprintf(output, " output-next-count=%d", delivery.OutputNextCount)
		}
		output.WriteByte('\n')
	}
	return nil
}

func appendResolutionMessages(messages []chatwork.Message, resolution *chatwork.MessageRelationResolution) []chatwork.Message {
	if resolution == nil {
		return append([]chatwork.Message(nil), messages...)
	}
	return appendRelationTargetMessages(messages, resolution.Targets)
}

func appendRelationTargetMessages(messages []chatwork.Message, targets []chatwork.MessageRelationTarget) []chatwork.Message {
	combined := append([]chatwork.Message(nil), messages...)
	for _, target := range targets {
		if target.Message != nil {
			combined = append(combined, *target.Message)
		}
	}
	return combined
}

func bracketedReferences(values []chatwork.Reference) string {
	items := make([]string, len(values))
	for index, value := range values {
		items[index] = ref(value)
	}
	return "[" + strings.Join(items, ",") + "]"
}

func bracketedQuotedStrings(values []string) string {
	var output strings.Builder
	output.WriteByte('[')
	for index, value := range values {
		if index > 0 {
			output.WriteByte(',')
		}
		output.WriteString(quoted(value))
	}
	output.WriteByte(']')
	return output.String()
}

func bracketedSequences(values []int) string {
	items := make([]string, len(values))
	for index, value := range values {
		items[index] = "#" + strconv.Itoa(value)
	}
	return "[" + strings.Join(items, ",") + "]"
}

func messageActors(messages []chatwork.Message) ([]chatwork.Account, map[string]string, error) {
	actors := make([]chatwork.Account, 0)
	byReference := make(map[string]string)
	names := make(map[string]string)
	for _, message := range messages {
		key := message.Sender.Ref.Value
		if name, exists := names[key]; exists {
			if name != message.Sender.Name {
				return nil, nil, fmt.Errorf("task projection message sender name is inconsistent for one canonical account reference")
			}
			continue
		}
		names[key] = message.Sender.Name
		actors = append(actors, message.Sender)
		byReference[key] = fmt.Sprintf("a%d", len(actors))
	}
	return actors, byReference, nil
}

func messageReply(value chatwork.Relation, sequenceByRef map[string]int, resolvedContextByRef map[string]struct{}) (string, error) {
	if !value.Resolved {
		if value.Target == (chatwork.Reference{}) {
			return "?", nil
		}
		return "?" + ref(value.Target), nil
	}
	sequence, found := sequenceByRef[value.Target.Value]
	if !found {
		if _, contextResolved := resolvedContextByRef[value.Target.Value]; contextResolved {
			return "message-ref:" + ref(value.Target), nil
		}
		return "", fmt.Errorf("task projection resolved reply target is outside the message window and relation context")
	}
	return fmt.Sprintf("#%d", sequence), nil
}

func accountTargets(values []chatwork.Reference, actorByRef map[string]string) string {
	targets := make([]string, len(values))
	for index, value := range values {
		targets[index] = accountTarget(value, actorByRef)
	}
	return compactValues(targets)
}

func accountTarget(value chatwork.Reference, actorByRef map[string]string) string {
	if alias, found := actorByRef[value.Value]; found {
		return alias
	}
	return "account-ref:" + ref(value)
}

func accountRelation(value chatwork.Relation, actorByRef map[string]string) string {
	if value.Target == (chatwork.Reference{}) {
		return "?"
	}
	target := accountTarget(value.Target, actorByRef)
	if !value.Resolved {
		return "?" + target
	}
	return target
}

func compactValues(values []string) string {
	if len(values) == 1 {
		return values[0]
	}
	return "[" + strings.Join(values, ",") + "]"
}

func renderMessageWithJST(output *strings.Builder, message chatwork.Message, includeSendTimeJST bool) {
	renderMessageLineWithOptions(output, "message ", message, 0, false, includeSendTimeJST)
}

func renderMessageShowContext(output *strings.Builder, context chatwork.MessageShowContext, includeSendTimeJST bool) error {
	access, err := messageAccess(context.Access)
	if err != nil {
		return err
	}
	fmt.Fprintf(output, "reply-context anchor-ref=%s count=%d window=recent source-count=%d", ref(context.Anchor), len(context.Children), context.SourceCount)
	if context.Coverage.Limit > 0 {
		fmt.Fprintf(output, " source-limit=%d", context.Coverage.Limit)
	}
	line(output, " complete=%t access-limitation=%s", context.Coverage.Complete, access)
	for index, child := range context.Children {
		renderMessageLineWithOptions(output, fmt.Sprintf("reply-child source-sequence=#%d ", context.SourceSequences[index]), child, 0, false, includeSendTimeJST)
	}
	return nil
}

func renderMessageShowContexts(output *strings.Builder, replies *chatwork.MessageShowContext, around *chatwork.MessageShowAround, includeSendTimeJST bool) error {
	if around == nil {
		if replies != nil {
			return renderMessageShowContext(output, *replies, includeSendTimeJST)
		}
		return nil
	}
	if replies != nil {
		access, err := messageAccess(replies.Access)
		if err != nil {
			return err
		}
		fmt.Fprintf(output, "reply-context anchor-ref=%s count=%d window=recent source-count=%d", ref(replies.Anchor), len(replies.Children), replies.SourceCount)
		if replies.Coverage.Limit > 0 {
			fmt.Fprintf(output, " source-limit=%d", replies.Coverage.Limit)
		}
		line(output, " complete=%t access-limitation=%s", replies.Coverage.Complete, access)
	}
	if err := renderMessageShowAroundSummary(output, *around); err != nil {
		return err
	}
	if replies == nil {
		seen := map[chatwork.Reference]struct{}{around.Anchor: {}}
		for index, message := range around.Before {
			if _, duplicate := seen[message.Ref]; duplicate {
				continue
			}
			seen[message.Ref] = struct{}{}
			renderMessageLineWithOptions(output, fmt.Sprintf("around-before source-sequence=#%d ", around.BeforeSequences[index]), message, 0, false, includeSendTimeJST)
		}
		for index, message := range around.After {
			if _, duplicate := seen[message.Ref]; duplicate {
				continue
			}
			seen[message.Ref] = struct{}{}
			renderMessageLineWithOptions(output, fmt.Sprintf("around-after source-sequence=#%d ", around.AfterSequences[index]), message, 0, false, includeSendTimeJST)
		}
		return nil
	}

	type visibleContext struct {
		message  chatwork.Message
		sequence int
		child    bool
		position string
	}
	records := make(map[chatwork.Reference]visibleContext, len(replies.Children)+len(around.Before)+len(around.After))
	for index, message := range replies.Children {
		records[message.Ref] = visibleContext{message: message, sequence: replies.SourceSequences[index], child: true}
	}
	addAround := func(messages []chatwork.Message, sequences []int, position string) {
		for index, message := range messages {
			record, exists := records[message.Ref]
			if !exists {
				record = visibleContext{message: message, sequence: sequences[index], position: position}
			} else {
				record.position = position
			}
			records[message.Ref] = record
		}
	}
	addAround(around.Before, around.BeforeSequences, "before")
	addAround(around.After, around.AfterSequences, "after")
	ordered := make([]visibleContext, 0, len(records))
	for _, record := range records {
		ordered = append(ordered, record)
	}
	sort.Slice(ordered, func(left, right int) bool {
		if ordered[left].sequence != ordered[right].sequence {
			return ordered[left].sequence < ordered[right].sequence
		}
		return ordered[left].message.Ref.Value < ordered[right].message.Ref.Value
	})
	for _, record := range ordered {
		if record.child {
			if record.position != "" {
				renderMessageLineWithOptions(output, fmt.Sprintf("reply-child around-position=%s source-sequence=#%d ", record.position, record.sequence), record.message, 0, false, includeSendTimeJST)
			} else {
				renderMessageLineWithOptions(output, fmt.Sprintf("reply-child source-sequence=#%d ", record.sequence), record.message, 0, false, includeSendTimeJST)
			}
			continue
		}
		renderMessageLineWithOptions(output, fmt.Sprintf("around-%s source-sequence=#%d ", record.position, record.sequence), record.message, 0, false, includeSendTimeJST)
	}
	return nil
}

func renderMessageShowAroundSummary(output *strings.Builder, around chatwork.MessageShowAround) error {
	access, err := messageAccess(around.Access)
	if err != nil {
		return err
	}
	fmt.Fprintf(output, "around-context anchor-ref=%s anchor-state=%s", ref(around.Anchor), string(around.AnchorState))
	if around.AnchorState == chatwork.MessageAroundAnchorInWindow {
		fmt.Fprintf(output, " anchor-source-sequence=#%d", around.AnchorSourceSequence)
	}
	fmt.Fprintf(output, " requested=%d actual-before=%d actual-after=%d before-sequences=%s after-sequences=%s source-count=%d", around.Requested, around.ActualBefore, around.ActualAfter, sourceSequences(around.BeforeSequences), sourceSequences(around.AfterSequences), around.SourceCount)
	if around.Coverage.Limit > 0 {
		fmt.Fprintf(output, " source-limit=%d", around.Coverage.Limit)
	}
	line(output, " complete=%t access-limitation=%s", around.Coverage.Complete, access)
	return nil
}

func sourceSequences(sequences []int) string {
	values := make([]string, len(sequences))
	for index, sequence := range sequences {
		values[index] = fmt.Sprintf("#%d", sequence)
	}
	return compactValues(values)
}

func renderExactMessageResolution(output *strings.Builder, resolution *chatwork.MessageRelationResolution, visible map[chatwork.Reference]struct{}, includeSendTimeJST bool) {
	if resolution == nil {
		return
	}
	line(output, "relation-resolution fetch-limit=%d fetch-attempts=%d targets=%d", resolution.FetchLimit, resolution.FetchAttempts, len(resolution.Targets))
	for _, target := range resolution.Targets {
		if target.Message == nil {
			line(output, "relation-gap target-ref=%s state=%s", ref(target.Target), string(target.State))
			continue
		}
		if _, alreadyVisible := visible[target.Target]; alreadyVisible {
			line(output, "relation-context provenance=%s message-ref=%s already-visible=true", string(target.State), ref(target.Target))
			continue
		}
		renderMessageLineWithOptions(output, fmt.Sprintf("relation-context provenance=%s ", string(target.State)), *target.Message, 0, false, includeSendTimeJST)
	}
}

func visibleMessageRefs(result chatwork.Result) map[chatwork.Reference]struct{} {
	seen := map[chatwork.Reference]struct{}{}
	for _, message := range result.Messages {
		seen[message.Ref] = struct{}{}
	}
	if result.MessageShowContext != nil {
		for _, message := range result.MessageShowContext.Children {
			seen[message.Ref] = struct{}{}
		}
	}
	if result.MessageShowAround != nil {
		for _, message := range append(append([]chatwork.Message(nil), result.MessageShowAround.Before...), result.MessageShowAround.After...) {
			seen[message.Ref] = struct{}{}
		}
	}
	return seen
}

func renderMessageLine(output *strings.Builder, prefix string, message chatwork.Message) {
	renderMessageLineWithOptions(output, prefix, message, 0, false, false)
}

func renderMessageLineWithBodyLimit(output *strings.Builder, prefix string, message chatwork.Message, maxBodyBytes int, limitMessageBodies bool) {
	renderMessageLineWithOptions(output, prefix, message, maxBodyBytes, limitMessageBodies, false)
}

func renderMessageLineWithOptions(output *strings.Builder, prefix string, message chatwork.Message, maxBodyBytes int, limitMessageBodies, includeSendTimeJST bool) {
	body, originalBodyBytes, bodyTruncated := messageBodyForDisplay(message.Body, maxBodyBytes, limitMessageBodies)
	if message.RelationState == chatwork.MessageRelationsUnknown {
		fmt.Fprintf(output, "%smessage-ref=%s room-ref=%s sender-ref=%s sender-name=untrusted:%s send-time=%d",
			prefix, ref(message.Ref), ref(message.Room), ref(message.Sender.Ref), quoted(message.Sender.Name),
			message.SendTime)
		appendSendTimeJST(output, message.SendTime, includeSendTimeJST)
		appendUpdateTime(output, message.UpdateTime)
		output.WriteString(" relation-state=unknown")
		if bodyTruncated {
			fmt.Fprintf(output, " body-truncated=true original-body-bytes=%d", originalBodyBytes)
		}
		line(output, " body=untrusted:%s", quoted(body))
		return
	}
	fmt.Fprintf(output, "%smessage-ref=%s room-ref=%s sender-ref=%s sender-name=untrusted:%s send-time=%d",
		prefix, ref(message.Ref), ref(message.Room), ref(message.Sender.Ref), quoted(message.Sender.Name),
		message.SendTime)
	appendSendTimeJST(output, message.SendTime, includeSendTimeJST)
	appendUpdateTime(output, message.UpdateTime)
	fmt.Fprintf(output, " relations=%s", relations(message))
	if len(message.QuoteMatches) > 0 {
		fmt.Fprintf(output, " quote-candidate=%s", quoteCandidates(message.QuoteMatches))
	}
	appendBodyPatternCandidate(output, message.BodyPatternCandidate)
	if bodyTruncated {
		fmt.Fprintf(output, " body-truncated=true original-body-bytes=%d", originalBodyBytes)
	}
	fmt.Fprintf(output, " body=untrusted:%s\n", quoted(body))
}

func appendBodyPatternCandidate(output *strings.Builder, candidate chatwork.MessageBodyPatternCandidate) {
	if candidate != "" {
		fmt.Fprintf(output, " body-pattern-candidate=%s", candidate)
	}
}

func messageBodyForDisplay(body string, maxBodyBytes int, enabled bool) (string, int, bool) {
	originalBytes := len(body)
	if !enabled || originalBytes <= maxBodyBytes {
		return body, originalBytes, false
	}
	end := 0
	for offset := 0; offset < originalBytes; {
		_, width := utf8.DecodeRuneInString(body[offset:])
		if offset+width > maxBodyBytes {
			break
		}
		offset += width
		end = offset
	}
	return body[:end], originalBytes, true
}

func messageWindow(kind string) (string, error) {
	switch kind {
	case "latest_window", "recent-window":
		return "recent", nil
	case "differential_window", "changes-window":
		return "changes", nil
	default:
		return "", fmt.Errorf("task projection unknown message window %q", kind)
	}
}

func relations(message chatwork.Message) string {
	if message.RelationState == chatwork.MessageRelationsUnknown {
		return "unknown"
	}
	values := make([]string, 0, len(message.Recipients)+len(message.Replies)+len(message.Quotes))
	for _, recipient := range message.Recipients {
		values = append(values, fmt.Sprintf("to{target-ref=%s}", ref(recipient)))
	}
	for _, reply := range message.Replies {
		values = append(values, relation("reply", reply))
	}
	for _, quote := range message.Quotes {
		values = append(values, relation("quote", quote))
	}
	if len(values) == 0 {
		return "none"
	}
	return "[" + strings.Join(values, ",") + "]"
}

func quoteCandidates(matches []chatwork.MessageQuoteMatch) string {
	values := make([]string, len(matches))
	for matchIndex, match := range matches {
		value := fmt.Sprintf("%s{scope=source-window,identity=unproven", string(match.State))
		if len(match.Candidates) > 0 {
			candidates := make([]string, len(match.Candidates))
			for index, candidate := range match.Candidates {
				candidates[index] = "message-ref:" + ref(candidate.MessageRef)
				if candidate.Sequence > 0 {
					candidates[index] += fmt.Sprintf("@#%d", candidate.Sequence)
				}
			}
			value += ",candidates=" + compactValues(candidates)
		}
		values[matchIndex] = value + "}"
	}
	return compactValues(values)
}

func relation(kind string, value chatwork.Relation) string {
	state := "unresolved"
	if value.Resolved {
		state = "resolved"
	}
	return fmt.Sprintf("%s{state=%s,target-ref=%s}", kind, state, ref(value.Target))
}

func renderPersonalTasks(output *strings.Builder, tasks []chatwork.WorkTask, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "personal-tasks", len(tasks), coverage, `task-ref room-ref assigned-by-ref message-ref "body" status limit-time limit-type deadline-state [deadline-jst]`)
	for _, task := range tasks {
		fmt.Fprintf(output, "%s %s %s %s %s %s", ref(task.Ref), ref(task.Room.Ref), ref(task.AssignedBy.Ref), ref(task.Message), quoted(task.Body), atom(task.Status))
		appendTaskDeadline(output, task, false)
	}
}

func renderRoomTasks(output *strings.Builder, tasks []chatwork.WorkTask, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "room-tasks", len(tasks), coverage, `task-ref room-ref account-ref message-ref "body" status limit-time limit-type deadline-state [deadline-jst]`)
	for _, task := range tasks {
		fmt.Fprintf(output, "%s %s %s %s %s %s", ref(task.Ref), ref(task.Room.Ref), ref(task.Account.Ref), ref(task.Message), quoted(task.Body), atom(task.Status))
		appendTaskDeadline(output, task, false)
	}
}

func renderRoomTask(output *strings.Builder, task chatwork.WorkTask) {
	renderRoomTaskLine(output, "room-task ", task)
}

func renderRoomTaskLine(output *strings.Builder, prefix string, task chatwork.WorkTask) {
	fmt.Fprintf(output, "%stask-ref=%s room-ref=%s account-ref=%s message-ref=%s body=untrusted:%s status=%s", prefix, ref(task.Ref), ref(task.Room.Ref), ref(task.Account.Ref), ref(task.Message), quoted(task.Body), atom(task.Status))
	appendTaskDeadline(output, task, true)
}

func appendTaskDeadline(output *strings.Builder, task chatwork.WorkTask, labeled bool) {
	seconds := "unknown"
	if task.LimitTime != nil {
		seconds = strconv.FormatInt(*task.LimitTime, 10)
	}
	state := task.DeadlineState()
	if labeled {
		fmt.Fprintf(output, " limit-time=%s limit-type=%s deadline-state=%s", seconds, task.DeadlineType(), state)
	} else {
		fmt.Fprintf(output, " %s %s %s", seconds, task.DeadlineType(), state)
	}
	if state == chatwork.TaskDeadlineDate || state == chatwork.TaskDeadlineTime {
		value := formatSendTimeJST(*task.LimitTime)
		if state == chatwork.TaskDeadlineDate {
			value = value[:10]
		}
		if labeled {
			fmt.Fprintf(output, " deadline-jst=%s", value)
		} else {
			fmt.Fprintf(output, " %s", value)
		}
	}
	output.WriteByte('\n')
}

func renderCreatedTasks(output *strings.Builder, creation chatwork.RoomScopedCreation) {
	line(output, "created-tasks count=%d room-ref=%s", len(creation.Refs), ref(creation.ParentRoom))
	for _, task := range creation.Refs {
		line(output, "  task-ref=%s", ref(task))
	}
}

func renderFiles(output *strings.Builder, files []chatwork.File, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "files", len(files), coverage, `file-ref room-ref account-ref message-ref "name" size`)
	for _, file := range files {
		line(output, "%s %s %s %s %s %d",
			ref(file.Ref), ref(file.Room), ref(file.Account.Ref), ref(file.Message), quoted(file.Name), file.Size)
	}
}

func renderFile(output *strings.Builder, file chatwork.File, show bool) {
	prefix := "  "
	if show {
		prefix = "file "
	}
	fmt.Fprintf(output, "%sfile-ref=%s room-ref=%s account-ref=%s message-ref=%s name=untrusted:%s size=%d",
		prefix, ref(file.Ref), ref(file.Room), ref(file.Account.Ref), ref(file.Message), quoted(file.Name), file.Size)
	if show && file.DownloadURL != "" {
		fmt.Fprintf(output, " download-url=untrusted:%s", quoted(file.DownloadURL))
	}
	output.WriteByte('\n')
}

func renderMessageResources(output *strings.Builder, resources chatwork.MessageResources) {
	line(output, "message-resources room-ref=%s message-ref=%s kind=%s", ref(resources.Room), ref(resources.Message), resources.Kind)
	if resources.Files != nil {
		line(output, "files source-count=%d limit=%d complete=%t absence=%s matched=%d", resources.Files.SourceCount, resources.Files.Coverage.Limit, resources.Files.Coverage.Complete, resources.Files.Absence, len(resources.Files.Matches))
		for _, file := range resources.Files.Matches {
			line(output, "  file-ref=%s", ref(file.Ref))
		}
	}
	if resources.Tasks != nil {
		for _, window := range []struct {
			status string
			source chatwork.RoomTaskMessageResourceSource
		}{{"open", resources.Tasks.Open}, {"done", resources.Tasks.Done}} {
			line(output, "room-tasks status=%s source-count=%d limit=%d complete=%t absence=%s matched=%d", window.status, window.source.SourceCount, window.source.Coverage.Limit, window.source.Coverage.Complete, window.source.Absence, len(window.source.Matches))
			for _, task := range window.source.Matches {
				line(output, "  task-ref=%s", ref(task.Ref))
			}
		}
	}
	if resources.Candidates != nil {
		if !resources.Candidates.Available {
			line(output, "task-candidates state=unavailable absence=unknown")
		} else {
			line(output, "task-candidates state=available count=%d absence=unknown", len(resources.Candidates.Matches))
			for _, task := range resources.Candidates.Matches {
				line(output, "  task-ref=%s association=unverified", ref(task.Ref))
			}
		}
	}
}

func renderInviteLink(output *strings.Builder, label string, invite chatwork.InviteLink) {
	fmt.Fprintf(output, "%s invite-ref=%s public=%t", label, ref(invite.Ref), invite.Public)
	if invite.Public {
		if invite.URL != "" {
			fmt.Fprintf(output, " url=untrusted:%s", quoted(invite.URL))
		}
		fmt.Fprintf(output, " needs-approval=%t", invite.NeedsApproval)
		if invite.Description != "" {
			fmt.Fprintf(output, " description=untrusted:%s", quoted(invite.Description))
		}
	}
	output.WriteByte('\n')
}

func renderContactRequests(output *strings.Builder, requests []chatwork.ContactRequest, coverage chatwork.Coverage) {
	renderCollectionPrelude(output, "contact-requests", len(requests), coverage, `request-ref account-ref "name" ["message"]`)
	for _, request := range requests {
		fmt.Fprintf(output, "%s %s %s", ref(request.Ref), ref(request.Account.Ref), quoted(request.Account.Name))
		if request.Message != "" {
			fmt.Fprintf(output, " %s", quoted(request.Message))
		}
		output.WriteByte('\n')
	}
}

func renderMembershipCounts(output *strings.Builder, counts chatwork.MembershipCounts) {
	line(output, "membership-counts administrators=%d members=%d readonly=%d",
		counts.Administrators, counts.Members, counts.Readonly)
}

func renderOrganization(output *strings.Builder, account chatwork.Account) {
	if account.OrganizationName == "" && account.Department == "" {
		return
	}
	output.WriteString(" organization={")
	separator := ""
	if account.OrganizationName != "" {
		fmt.Fprintf(output, "name=untrusted:%s", quoted(account.OrganizationName))
		separator = ","
	}
	if account.Department != "" {
		fmt.Fprintf(output, "%sdepartment=untrusted:%s", separator, quoted(account.Department))
	}
	output.WriteByte('}')
}

func renderCollectionOrganization(output *strings.Builder, account chatwork.Account) {
	if account.OrganizationName == "" && account.Department == "" {
		return
	}
	output.WriteString(" organization={")
	separator := ""
	if account.OrganizationName != "" {
		fmt.Fprintf(output, "name=%s", quoted(account.OrganizationName))
		separator = ","
	}
	if account.Department != "" {
		fmt.Fprintf(output, "%sdepartment=%s", separator, quoted(account.Department))
	}
	output.WriteByte('}')
}

func ref(value chatwork.Reference) string {
	if value.Kind == "" && value.Value == "" {
		return "absent"
	}
	return value.Value
}

func countUnresolvedReplies(messages []chatwork.Message) int {
	count := 0
	for _, message := range messages {
		for _, reply := range message.Replies {
			if !reply.Resolved {
				count++
			}
		}
	}
	return count
}

func countUnresolvedQuotes(messages []chatwork.Message) int {
	count := 0
	for _, message := range messages {
		for _, quote := range message.Quotes {
			if !quote.Resolved {
				count++
			}
		}
	}
	return count
}

func countUnknownRelations(messages []chatwork.Message) int {
	count := 0
	for _, message := range messages {
		if message.RelationState == chatwork.MessageRelationsUnknown {
			count++
		}
	}
	return count
}

func messageAccess(value chatwork.MessageAccessLimitation) (string, error) {
	switch value {
	case chatwork.MessageAccessNone:
		return "none", nil
	case chatwork.MessageAccessPartial:
		return "partial", nil
	case chatwork.MessageAccessAll:
		return "all", nil
	default:
		return "", fmt.Errorf("task projection message access limitation is invalid")
	}
}

func validateReferences(result chatwork.Result) error {
	add := func(value chatwork.Reference) error {
		if value.Kind == "" && value.Value == "" {
			return nil
		}
		if err := chatwork.ValidateReference(value.Kind, value.Value); err != nil {
			return fmt.Errorf("task projection reference: %w", err)
		}
		return nil
	}
	addAccount := func(account chatwork.Account) error {
		if err := add(account.Ref); err != nil {
			return err
		}
		return add(account.Room)
	}

	if result.Account != nil {
		if err := addAccount(*result.Account); err != nil {
			return err
		}
	}
	for _, room := range result.Rooms {
		if err := add(room.Ref); err != nil {
			return err
		}
	}
	for _, account := range result.Accounts {
		if err := addAccount(account); err != nil {
			return err
		}
	}
	for _, message := range result.Messages {
		for _, value := range []chatwork.Reference{message.Ref, message.Room, message.Sender.Ref, message.Sender.Room} {
			if err := add(value); err != nil {
				return err
			}
		}
		for _, value := range message.Recipients {
			if err := add(value); err != nil {
				return err
			}
		}
		for _, reply := range message.Replies {
			if err := add(reply.Target); err != nil {
				return err
			}
		}
		for _, quote := range message.Quotes {
			if err := add(quote.Target); err != nil {
				return err
			}
		}
		for _, match := range message.QuoteMatches {
			for _, candidate := range match.Candidates {
				if err := add(candidate.MessageRef); err != nil {
					return err
				}
			}
		}
	}
	if result.MessageShowContext != nil {
		if err := add(result.MessageShowContext.Anchor); err != nil {
			return err
		}
		for _, message := range result.MessageShowContext.Children {
			for _, value := range []chatwork.Reference{message.Ref, message.Room, message.Sender.Ref, message.Sender.Room} {
				if err := add(value); err != nil {
					return err
				}
			}
			for _, value := range message.Recipients {
				if err := add(value); err != nil {
					return err
				}
			}
			for _, relation := range append(append([]chatwork.Relation(nil), message.Replies...), message.Quotes...) {
				if err := add(relation.Target); err != nil {
					return err
				}
			}
			for _, match := range message.QuoteMatches {
				for _, candidate := range match.Candidates {
					if err := add(candidate.MessageRef); err != nil {
						return err
					}
				}
			}
		}
	}
	if result.MessageShowAround != nil {
		if err := add(result.MessageShowAround.Anchor); err != nil {
			return err
		}
		for _, message := range append(append([]chatwork.Message(nil), result.MessageShowAround.Before...), result.MessageShowAround.After...) {
			for _, value := range []chatwork.Reference{message.Ref, message.Room, message.Sender.Ref, message.Sender.Room} {
				if err := add(value); err != nil {
					return err
				}
			}
			for _, value := range message.Recipients {
				if err := add(value); err != nil {
					return err
				}
			}
			for _, relation := range append(append([]chatwork.Relation(nil), message.Replies...), message.Quotes...) {
				if err := add(relation.Target); err != nil {
					return err
				}
			}
			for _, match := range message.QuoteMatches {
				for _, candidate := range match.Candidates {
					if err := add(candidate.MessageRef); err != nil {
						return err
					}
				}
			}
		}
	}
	for _, task := range result.Tasks {
		for _, value := range []chatwork.Reference{task.Ref, task.Room.Ref, task.Account.Ref, task.Account.Room,
			task.AssignedBy.Ref, task.AssignedBy.Room, task.Message} {
			if err := add(value); err != nil {
				return err
			}
		}
	}
	for _, file := range result.Files {
		for _, value := range []chatwork.Reference{file.Ref, file.Room, file.Account.Ref, file.Account.Room, file.Message} {
			if err := add(value); err != nil {
				return err
			}
		}
	}
	if result.MessageResources != nil {
		for _, value := range []chatwork.Reference{result.MessageResources.Room, result.MessageResources.Message} {
			if err := add(value); err != nil {
				return err
			}
		}
		if result.MessageResources.Files != nil {
			for _, file := range result.MessageResources.Files.Matches {
				for _, value := range []chatwork.Reference{file.Ref, file.Room, file.Account.Ref, file.Account.Room, file.Message} {
					if err := add(value); err != nil {
						return err
					}
				}
			}
		}
		if result.MessageResources.Tasks != nil {
			for _, task := range append(append([]chatwork.WorkTask(nil), result.MessageResources.Tasks.Open.Matches...), result.MessageResources.Tasks.Done.Matches...) {
				for _, value := range []chatwork.Reference{task.Ref, task.Room.Ref, task.Account.Ref, task.Account.Room, task.AssignedBy.Ref, task.AssignedBy.Room, task.Message} {
					if err := add(value); err != nil {
						return err
					}
				}
			}
		}
		if result.MessageResources.Candidates != nil {
			for _, task := range result.MessageResources.Candidates.Matches {
				for _, value := range []chatwork.Reference{task.Ref, task.Room.Ref, task.Account.Ref, task.Account.Room, task.AssignedBy.Ref, task.AssignedBy.Room, task.Message} {
					if err := add(value); err != nil {
						return err
					}
				}
			}
		}
	}
	if result.InviteLink != nil {
		if err := add(result.InviteLink.Ref); err != nil {
			return err
		}
	}
	for _, request := range result.Requests {
		for _, value := range []chatwork.Reference{request.Ref, request.Account.Ref, request.Account.Room} {
			if err := add(value); err != nil {
				return err
			}
		}
	}
	for _, values := range [][]chatwork.Reference{result.Created, result.Affected} {
		for _, value := range values {
			if err := add(value); err != nil {
				return err
			}
		}
	}
	if result.CreatedInRoom != nil {
		if err := add(result.CreatedInRoom.ParentRoom); err != nil {
			return err
		}
		for _, value := range result.CreatedInRoom.Refs {
			if err := add(value); err != nil {
				return err
			}
		}
	}
	if result.Acknowledgement != nil {
		if err := add(result.Acknowledgement.Target); err != nil {
			return err
		}
	}
	return nil
}

func validateExternalText(result chatwork.Result) error {
	values := []string{result.Coverage.Kind, result.Coverage.Description}
	addAccount := func(account chatwork.Account) {
		values = append(values, account.Name, account.ChatworkID, account.OrganizationID, account.OrganizationName,
			account.Department, account.Title, account.URL, account.Introduction, account.Mail, account.Telephone,
			account.Extension, account.Mobile, account.Skype, account.Facebook, account.Twitter, account.AvatarURL,
			account.LoginMail, account.Role)
	}
	if result.Account != nil {
		addAccount(*result.Account)
	}
	for _, room := range result.Rooms {
		values = append(values, room.Name, room.Type, room.Role, room.IconURL, room.Description)
	}
	for _, account := range result.Accounts {
		addAccount(account)
	}
	for _, message := range result.Messages {
		addAccount(message.Sender)
		values = append(values, message.Body)
		for _, reply := range message.Replies {
			values = append(values, reply.Kind, reply.ExternalID)
		}
		for _, quote := range message.Quotes {
			values = append(values, quote.Kind, quote.ExternalID)
		}
	}
	if result.MessageShowContext != nil {
		values = append(values, result.MessageShowContext.Coverage.Kind, result.MessageShowContext.Coverage.Description)
		for _, message := range result.MessageShowContext.Children {
			addAccount(message.Sender)
			values = append(values, message.Body)
			for _, reply := range message.Replies {
				values = append(values, reply.Kind, reply.ExternalID)
			}
			for _, quote := range message.Quotes {
				values = append(values, quote.Kind, quote.ExternalID)
			}
		}
	}
	if result.MessageShowAround != nil {
		values = append(values, result.MessageShowAround.Coverage.Kind, result.MessageShowAround.Coverage.Description)
		for _, message := range append(append([]chatwork.Message(nil), result.MessageShowAround.Before...), result.MessageShowAround.After...) {
			addAccount(message.Sender)
			values = append(values, message.Body)
			for _, reply := range message.Replies {
				values = append(values, reply.Kind, reply.ExternalID)
			}
			for _, quote := range message.Quotes {
				values = append(values, quote.Kind, quote.ExternalID)
			}
		}
	}
	for _, task := range result.Tasks {
		addAccount(task.Account)
		addAccount(task.AssignedBy)
		values = append(values, task.Room.Name, task.Room.Type, task.Room.Role, task.Room.IconURL,
			task.Room.Description, task.Body, task.Status)
		if task.LimitType != nil {
			values = append(values, *task.LimitType)
		}
	}
	for _, file := range result.Files {
		addAccount(file.Account)
		values = append(values, file.Name, file.DownloadURL)
	}
	if result.InviteLink != nil {
		values = append(values, result.InviteLink.URL, result.InviteLink.Description)
	}
	for _, request := range result.Requests {
		addAccount(request.Account)
		values = append(values, request.Message)
	}
	for _, value := range values {
		if !utf8.ValidString(value) {
			return fmt.Errorf("task projection external text must be valid UTF-8")
		}
	}
	return nil
}

func atom(value string) string {
	return quoted(value)
}

func quoted(value string) string {
	return strconv.Quote(safeExternalText(value))
}

// safeExternalText mirrors the CLI visible projection. Backslashes are
// escaped before controls, formats, and Unicode line separators become visible
// ASCII escape sequences.
func safeExternalText(value string) string {
	var output strings.Builder
	for _, r := range value {
		if r == '\\' {
			output.WriteString("\\\\")
			continue
		}
		if r == '\u2028' || r == '\u2029' {
			fmt.Fprintf(&output, "\\u%04X", r)
			continue
		}
		if unicode.Is(unicode.C, r) {
			switch r {
			case '\t':
				output.WriteString("\\t")
			case '\r':
				output.WriteString("\\r")
			case '\n':
				output.WriteString("\\n")
			default:
				if r <= 0xffff {
					fmt.Fprintf(&output, "\\u%04X", r)
				} else {
					fmt.Fprintf(&output, "\\U%08X", r)
				}
			}
			continue
		}
		output.WriteRune(r)
	}
	return output.String()
}

func line(output *strings.Builder, format string, args ...any) {
	fmt.Fprintf(output, format, args...)
	output.WriteByte('\n')
}
