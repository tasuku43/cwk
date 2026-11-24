// Package chatwork defines provider-independent task values used by the
// Chatwork product. Wire DTOs and HTTP operation names remain in infrastructure.
package chatwork

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	AuthenticationAuthority  = "chatwork"
	AuthenticationAudience   = "chatwork-api-v2"
	AuthenticationCapability = "chatwork.api"
)

// ReferenceKind declares which exact provider identity a value represents.
type ReferenceKind string

const (
	ReferenceAccount ReferenceKind = "chatwork-account"
	ReferenceRoom    ReferenceKind = "chatwork-room"
	ReferenceMessage ReferenceKind = "chatwork-message"
	ReferenceTask    ReferenceKind = "chatwork-task"
	ReferenceFile    ReferenceKind = "chatwork-file"
	ReferenceInvite  ReferenceKind = "chatwork-invite-link"
	ReferenceRequest ReferenceKind = "chatwork-contact-request"
)

// Reference preserves the exact validated provider value. Display aliases are
// deliberately not represented by this type.
type Reference struct {
	Kind  ReferenceKind
	Value string
}

func NewReference(kind ReferenceKind, value string) (Reference, error) {
	if err := ValidateReference(kind, value); err != nil {
		return Reference{}, err
	}
	return Reference{Kind: kind, Value: value}, nil
}

func ValidateReference(kind ReferenceKind, value string) error {
	switch kind {
	case ReferenceAccount, ReferenceRoom, ReferenceMessage, ReferenceTask, ReferenceFile, ReferenceInvite, ReferenceRequest:
	default:
		return fmt.Errorf("reference kind is missing or invalid")
	}
	if len(value) == 0 || len(value) > 32 {
		return fmt.Errorf("%s reference must contain 1 to 32 decimal digits", kind)
	}
	if value[0] == '0' {
		return fmt.Errorf("%s reference must use its canonical positive decimal form", kind)
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return fmt.Errorf("%s reference must use its canonical positive decimal form", kind)
		}
	}
	return nil
}

// Task names user outcomes rather than HTTP methods or provider routes.
type Task string

const (
	TaskAccountShow           Task = "account.show"
	TaskAccountStatus         Task = "account.status"
	TaskPersonalTasksList     Task = "personal-tasks.list"
	TaskContactsList          Task = "contacts.list"
	TaskRoomsList             Task = "rooms.list"
	TaskRoomsCreate           Task = "rooms.create"
	TaskRoomsShow             Task = "rooms.show"
	TaskRoomsUpdate           Task = "rooms.update"
	TaskRoomsLeave            Task = "rooms.leave"
	TaskRoomsDelete           Task = "rooms.delete"
	TaskMembersFind           Task = "members.find"
	TaskMembersList           Task = "members.list"
	TaskMembersReplace        Task = "members.replace"
	TaskMessagesList          Task = "messages.list"
	TaskMessagesResources     Task = "messages.resources"
	TaskMessagesSend          Task = "messages.send"
	TaskMessagesReconcileSend Task = "messages.reconcile-send"
	TaskMessagesMarkRead      Task = "messages.mark-read"
	TaskMessagesMarkUnread    Task = "messages.mark-unread"
	TaskMessagesShow          Task = "messages.show"
	TaskMessagesUpdate        Task = "messages.update"
	TaskMessagesDelete        Task = "messages.delete"
	TaskRoomTasksList         Task = "room-tasks.list"
	TaskRoomTasksCreate       Task = "room-tasks.create"
	TaskRoomTasksShow         Task = "room-tasks.show"
	TaskRoomTasksSetStatus    Task = "room-tasks.set-status"
	TaskFilesList             Task = "files.list"
	TaskFilesUpload           Task = "files.upload"
	TaskFilesShow             Task = "files.show"
	TaskInviteLinkShow        Task = "invite-link.show"
	TaskInviteLinkCreate      Task = "invite-link.create"
	TaskInviteLinkUpdate      Task = "invite-link.update"
	TaskInviteLinkDelete      Task = "invite-link.delete"
	TaskContactRequestsList   Task = "contact-requests.list"
	TaskContactRequestsAccept Task = "contact-requests.accept"
	TaskContactRequestsReject Task = "contact-requests.reject"
)

// MessageContext selects the bounded typed reply context added around messages
// that directly match a message filter. The zero value means that no filter is
// active; an active filter must choose one of the declared policies.
type MessageContext string

const (
	MessageContextNone    MessageContext = "none"
	MessageContextReplies MessageContext = "replies"
	MessageDayTimeZone                   = "Asia/Tokyo"

	// MaxMessageSelectionCount matches the largest provider message window. A
	// smaller public count narrows primary messages only; it does not increase
	// or page beyond this fixed source bound.
	MaxMessageSelectionCount = 100
	// MaxMessageRelationFetches bounds explicit exact-message reads used to
	// complete reply context outside one provider message window.
	MaxMessageRelationFetches = 100
	// DefaultMessageRelationFetches closes ordinary reply chains without an
	// extra option while retaining a small deterministic provider-call bound.
	DefaultMessageRelationFetches = 5
	// MaxMessageContainsTerms keeps local substring selection finite and bounds
	// the amount of caller text retained in one request.
	MaxMessageContainsTerms = 100
	// MaxMessageContainsTermBytes bounds each exact UTF-8 substring term.
	MaxMessageContainsTermBytes = 1024
	// MaxMessageRecipients bounds the ordered set of explicit To recipients
	// accepted on one message-send task.
	MaxMessageRecipients = 100
	// MaxMessageBodyBytes is the fixed UTF-8 byte ceiling for one created or
	// updated Chatwork message regardless of whether it came from argv, stdin,
	// or an infrastructure-owned file read.
	MaxMessageBodyBytes = 65535
)

// MessageAroundRequest asks messages.show to add up to Count records on each
// side of its exact anchor from the one bounded recent source. A pointer on
// Request distinguishes an explicit zero from an omitted option.
type MessageAroundRequest struct {
	Count int
}

type MessageAroundAnchorState string

const (
	MessageAroundAnchorInWindow MessageAroundAnchorState = "in-window"
	MessageAroundAnchorOutside  MessageAroundAnchorState = "outside-window"
	MessageAroundAnchorUnknown  MessageAroundAnchorState = "unknown"
	MaxMessageAroundCount                                = MaxMessageSelectionCount
)

// MessageShowAround records positional neighbors from one latest bounded
// source. Before and After retain provider order and original one-based source
// sequences. The exact anchor itself is always supplied by the exact read.
type MessageShowAround struct {
	Anchor               Reference
	AnchorState          MessageAroundAnchorState
	AnchorSourceSequence int
	Requested            int
	Before               []Message
	BeforeSequences      []int
	After                []Message
	AfterSequences       []int
	ActualBefore         int
	ActualAfter          int
	SourceCount          int
	Coverage             Coverage
	Access               MessageAccessLimitation
}

var messageDayLocation = time.FixedZone(MessageDayTimeZone, 9*60*60)

// MessagePeriod is one concrete half-open Unix-second interval used only to
// select primary messages from a bounded provider window. Day and TimeZone are
// present only when CLI day vocabulary resolved to this interval.
type MessagePeriod struct {
	Since    int64
	Until    int64
	Day      string
	TimeZone string
}

// NewMessagePeriod validates one explicit half-open interval. A zero bound is
// absent so callers can express since-only and until-only selection.
func NewMessagePeriod(since, until int64) (MessagePeriod, error) {
	period := MessagePeriod{Since: since, Until: until}
	if err := validateMessagePeriod(period); err != nil {
		return MessagePeriod{}, err
	}
	return period, nil
}

// NewMessageDayPeriod converts one exact Japanese calendar day to concrete
// half-open Unix bounds without consulting ambient host time-zone state.
func NewMessageDayPeriod(day string) (MessagePeriod, error) {
	return messageDayPeriod(day)
}

// Contains reports membership in the concrete half-open period. The zero
// period contains every timestamp.
func (p MessagePeriod) Contains(sendTime int64) bool {
	if p.Since > 0 && sendTime < p.Since {
		return false
	}
	if p.Until > 0 && sendTime >= p.Until {
		return false
	}
	return true
}

// MessageFilter selects primary messages whose typed body contains any exact
// literal term, authored by any exact canonical account, and inside the
// concrete period, with each predicate omitted when zero. StartIndex is the
// 1-based newest-first primary rank, Count keeps at most that many primary
// messages, and Context then adds direct reply neighbors.
type MessageFilter struct {
	Senders    []Reference
	Contains   []string
	Period     MessagePeriod
	Context    MessageContext
	StartIndex int
	Count      int
}

// MessagePeriodReachability states only what one trustworthy latest-window
// lower boundary can prove about a requested period. It does not claim room
// history completeness or discoverability beyond the provider window.
type MessagePeriodReachability string

const (
	MessagePeriodWithinReachableWindow     MessagePeriodReachability = "within-reachable-window"
	MessagePeriodPartiallyOutsideReachable MessagePeriodReachability = "partially-out-of-reachable-window"
	MessagePeriodOutsideReachableWindow    MessagePeriodReachability = "out-of-reachable-window"
	MessagePeriodReachabilityUnknown       MessagePeriodReachability = "unknown"
)

// MessageReachability records the oldest typed message proven reachable by
// the current latest-window list result. OldestMessage is absent when an empty,
// differential, or access-limited source cannot establish that boundary.
type MessageReachability struct {
	OldestMessage      Reference
	OldestSendTime     int64
	PeriodReachability MessagePeriodReachability
}

// MessageRelationResolutionState distinguishes how one explicit same-room
// reply target was handled. Only source and fetched states carry Message.
type MessageRelationResolutionState string

const (
	MessageRelationResolvedFromSource MessageRelationResolutionState = "source"
	MessageRelationResolvedByFetch    MessageRelationResolutionState = "fetched"
	MessageRelationNotFound           MessageRelationResolutionState = "not-found"
	MessageRelationRestricted         MessageRelationResolutionState = "restricted"
	MessageRelationBudgetExhausted    MessageRelationResolutionState = "budget-exhausted"
)

type MessageRelationTarget struct {
	Target  Reference
	State   MessageRelationResolutionState
	Message *Message
}

// MessageRelationResolution is the result of one explicit finite exact-read
// budget. Targets retain deterministic first-reference order.
type MessageRelationResolution struct {
	FetchLimit    int
	FetchAttempts int
	Targets       []MessageRelationTarget
}

// MessageShowContext records the bounded latest-window evidence used to find
// direct replies to one exact messages.show anchor. Children retain provider
// order through their original one-based source sequences. This is separate
// from MessageRelationResolution: the fixed latest-window read does not spend
// the caller's exact-message relation-fetch budget.
type MessageShowContext struct {
	Anchor          Reference
	Children        []Message
	SourceSequences []int
	SourceCount     int
	Coverage        Coverage
	Access          MessageAccessLimitation
}

// Request is the typed union consumed by the application task boundary.
// Fields unused by the selected Task must remain zero; Validate enforces this
// incrementally as task implementations are added.
type Request struct {
	Task Task

	Room    Reference
	Message Reference
	TaskRef Reference
	File    Reference
	Invite  Reference
	Request Reference

	Account                   Reference
	AssignedBy                Reference
	MessageRecipients         []Reference
	MessageReplyTarget        *MessageReplyTarget
	Admins                    []Reference
	Members                   []Reference
	ReadonlyMembers           []Reference
	Assignees                 []Reference
	Name                      string
	Description               string
	Icon                      string
	Body                      string
	BodyFile                  string
	Status                    string
	RoomAction                string
	Limit                     int64
	LimitType                 string
	ForceRecent               bool
	SelfUnread                bool
	CreateDownloadURL         bool
	InviteCode                string
	InviteRegenerateCode      bool
	InviteEnabled             bool
	InviteNeedsApproval       bool
	InviteApprovalSet         bool
	DescriptionSet            bool
	FilePath                  string
	FileMessage               string
	MemberQuery               string
	RoomQuery                 string
	MessageFilter             MessageFilter
	MessageResourcesKind      MessageResourceKind
	MessageTaskCandidates     bool
	MessageRelationFetchLimit int
	MessageAround             *MessageAroundRequest
}

// MessageReplyTarget records one exact same-room message selected as a reply
// target. Sender is populated only after the application has read and
// validated that exact target; infrastructure uses it to serialize Chatwork's
// reply notation.
type MessageReplyTarget struct {
	Message Reference
	Sender  Reference
}

// PreparedMessageBody is an opaque, single-invocation body handle owned by an
// infrastructure adapter. Application code can pass it back to that adapter
// without receiving filesystem access or the prepared bytes.
type PreparedMessageBody interface {
	IsPreparedMessageBody()
}

func (r Request) Validate() error {
	if !r.Task.Valid() {
		return fmt.Errorf("Chatwork task is missing or invalid")
	}
	for _, pair := range []struct {
		ref  Reference
		kind ReferenceKind
	}{
		{r.Room, ReferenceRoom}, {r.Message, ReferenceMessage},
		{r.TaskRef, ReferenceTask}, {r.File, ReferenceFile}, {r.Invite, ReferenceInvite},
		{r.Request, ReferenceRequest}, {r.Account, ReferenceAccount},
		{r.AssignedBy, ReferenceAccount},
	} {
		if pair.ref.Value == "" {
			continue
		}
		if pair.ref.Kind != pair.kind {
			return fmt.Errorf("task reference kind mismatch: got %s, want %s", pair.ref.Kind, pair.kind)
		}
		if err := ValidateReference(pair.ref.Kind, pair.ref.Value); err != nil {
			return err
		}
	}
	if r.Task == TaskMessagesResources {
		if r.Room.Value == "" || r.Message.Value == "" {
			return fmt.Errorf("messages.resources requires exact room and message references")
		}
		if !validMessageResourceKind(r.MessageResourcesKind) {
			return fmt.Errorf("messages.resources requires files, tasks, or all")
		}
		if r.MessageTaskCandidates && r.MessageResourcesKind == MessageResourceFiles {
			return fmt.Errorf("message task candidates require tasks or all")
		}
		if err := validateMessageResourcesRequestExtras(r); err != nil {
			return err
		}
	} else if r.MessageResourcesKind != "" || r.MessageTaskCandidates {
		return fmt.Errorf("message resources kind is only valid for messages.resources")
	}
	for _, refs := range [][]Reference{r.Admins, r.Members, r.ReadonlyMembers, r.Assignees} {
		seen := make(map[string]struct{}, len(refs))
		for _, ref := range refs {
			if ref.Kind != ReferenceAccount {
				return fmt.Errorf("member and assignee references must be account references")
			}
			if err := ValidateReference(ref.Kind, ref.Value); err != nil {
				return err
			}
			if _, exists := seen[ref.Value]; exists {
				return fmt.Errorf("account references must be unique within one role")
			}
			seen[ref.Value] = struct{}{}
		}
	}
	for name, value := range map[string]string{
		"name": r.Name, "description": r.Description, "body": r.Body,
		"body file": r.BodyFile, "file message": r.FileMessage, "member query": r.MemberQuery, "room query": r.RoomQuery,
	} {
		if err := validateText(name, value, 65535); err != nil {
			return err
		}
	}
	if r.Task == TaskMembersFind {
		if r.Room.Value == "" {
			return fmt.Errorf("member discovery requires a room reference")
		}
		if r.MemberQuery == "" || len(r.MemberQuery) > 255 {
			return fmt.Errorf("member discovery query must contain 1 to 255 UTF-8 bytes")
		}
	} else if r.MemberQuery != "" {
		return fmt.Errorf("member query is only valid for members.find")
	}
	if r.RoomQuery != "" {
		if r.Task != TaskRoomsList {
			return fmt.Errorf("room query is only valid for rooms.list")
		}
		if len(r.RoomQuery) > 255 {
			return fmt.Errorf("room discovery query must contain 1 to 255 UTF-8 bytes")
		}
	}
	if r.Task == TaskRoomsCreate {
		if r.Account.Value == "" {
			return fmt.Errorf("room creation requires an authenticated account reference")
		}
		if r.Name == "" || utf8.RuneCountInString(r.Name) > 255 {
			return fmt.Errorf("room creation name must contain 1 to 255 characters")
		}
		if len(r.Admins) == 0 {
			return fmt.Errorf("room creation requires at least one administrator")
		}
		if r.Icon != "" && !validRoomIconPreset(r.Icon) {
			return fmt.Errorf("room creation icon preset is invalid")
		}
		if !r.InviteEnabled && (r.InviteCode != "" || r.InviteApprovalSet) {
			return fmt.Errorf("room creation invite settings require an enabled invite link")
		}
	}
	if r.InviteCode != "" && !validInviteCode(r.InviteCode) {
		return fmt.Errorf("invite link code must contain 1 to 50 ASCII letters, digits, underscores, or hyphens")
	}
	if r.InviteRegenerateCode && r.Task != TaskInviteLinkUpdate {
		return fmt.Errorf("invite link code regeneration is only valid for invite-link update")
	}
	if r.Task == TaskInviteLinkUpdate {
		if r.Invite.Value == "" {
			return fmt.Errorf("invite-link update requires an invite reference")
		}
		if (r.InviteCode == "") == !r.InviteRegenerateCode {
			return fmt.Errorf("invite-link update requires exactly one explicit code or code regeneration")
		}
		if !r.InviteApprovalSet {
			return fmt.Errorf("invite-link update requires an explicit approval setting")
		}
		if !r.DescriptionSet || r.Description == "" {
			return fmt.Errorf("invite-link update requires an explicit nonempty description")
		}
	}
	if r.Task == TaskMessagesSend || r.Task == TaskMessagesReconcileSend || r.Task == TaskMessagesUpdate {
		if (r.Body == "") == (r.BodyFile == "") {
			return fmt.Errorf("message body task requires exactly one literal or file body source")
		}
		if r.Body != "" {
			if err := ValidateMessageBody(r.Body); err != nil {
				return err
			}
		}
	} else if r.BodyFile != "" {
		return fmt.Errorf("message body file is only valid for messages.send, messages.reconcile-send, or messages.update")
	}
	if r.Task == TaskMessagesSend || r.Task == TaskMessagesReconcileSend {
		if len(r.MessageRecipients) > MaxMessageRecipients {
			return fmt.Errorf("message send supports at most %d recipient references", MaxMessageRecipients)
		}
		seenRecipients := make(map[Reference]struct{}, len(r.MessageRecipients))
		for _, recipient := range r.MessageRecipients {
			if recipient.Kind != ReferenceAccount {
				return fmt.Errorf("message recipients must be account references")
			}
			if err := ValidateReference(recipient.Kind, recipient.Value); err != nil {
				return fmt.Errorf("message recipient reference is invalid: %w", err)
			}
			if _, exists := seenRecipients[recipient]; exists {
				return fmt.Errorf("message recipient references must be unique")
			}
			seenRecipients[recipient] = struct{}{}
		}
		if r.MessageReplyTarget != nil {
			if r.MessageReplyTarget.Message.Kind != ReferenceMessage {
				return fmt.Errorf("message reply target must be a message reference")
			}
			if err := ValidateReference(r.MessageReplyTarget.Message.Kind, r.MessageReplyTarget.Message.Value); err != nil {
				return fmt.Errorf("message reply target reference is invalid: %w", err)
			}
			if r.MessageReplyTarget.Sender != (Reference{}) {
				if r.MessageReplyTarget.Sender.Kind != ReferenceAccount {
					return fmt.Errorf("resolved message reply target sender must be an account reference")
				}
				if err := ValidateReference(r.MessageReplyTarget.Sender.Kind, r.MessageReplyTarget.Sender.Value); err != nil {
					return fmt.Errorf("resolved message reply target sender is invalid: %w", err)
				}
			}
		}
	} else if len(r.MessageRecipients) > 0 || r.MessageReplyTarget != nil {
		return fmt.Errorf("message recipient and reply inputs are only valid for message send tasks")
	}
	if r.Task == TaskMessagesReconcileSend && r.SelfUnread {
		return fmt.Errorf("self-unread is only valid for messages.send")
	}
	if r.MessageRelationFetchLimit < 0 || r.MessageRelationFetchLimit > MaxMessageRelationFetches {
		return fmt.Errorf("message relation fetch limit must be between 0 and %d", MaxMessageRelationFetches)
	}
	if r.MessageAround != nil && (r.Task != TaskMessagesShow || r.MessageAround.Count < 0 || r.MessageAround.Count > MaxMessageAroundCount) {
		return fmt.Errorf("message around count is only valid for messages.show and must be between 0 and %d", MaxMessageAroundCount)
	}
	switch r.Task {
	case TaskMessagesList:
		if err := validateMessageFilter(r.MessageFilter); err != nil {
			return err
		}
	case TaskMessagesShow:
		if err := validateMessageShowFilter(r.MessageFilter); err != nil {
			return err
		}
		if r.MessageRelationFetchLimit > 0 && r.MessageFilter.Context != MessageContextReplies {
			return fmt.Errorf("exact message relation fetches require replies context")
		}
	default:
		if messageFilterActive(r.MessageFilter) {
			return fmt.Errorf("message filter is only valid for messages.list or messages.show")
		}
		if r.MessageRelationFetchLimit != 0 {
			return fmt.Errorf("message relation fetch limit is only valid for messages.list or messages.show")
		}
	}
	return nil
}

// ValidateMessageBody applies the provider-independent message payload bound
// without exposing any of the caller-supplied text in an error.
func ValidateMessageBody(value string) error {
	return ValidateMessageBodyBytes([]byte(value))
}

// ValidateMessageBodyBytes applies the same caller-body limits without
// converting an infrastructure-owned byte snapshot into an immutable string.
func ValidateMessageBodyBytes(value []byte) error {
	if len(value) == 0 {
		return fmt.Errorf("message body must not be empty")
	}
	if !utf8.Valid(value) {
		return fmt.Errorf("message body must be valid UTF-8")
	}
	if len(value) > MaxMessageBodyBytes {
		return fmt.Errorf("message body exceeds the %d-byte limit", MaxMessageBodyBytes)
	}
	if bytes.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("message body must not contain NUL")
	}
	return nil
}

func validInviteCode(value string) bool {
	if len(value) < 1 || len(value) > 50 {
		return false
	}
	for index := 0; index < len(value); index++ {
		character := value[index]
		if (character >= 'A' && character <= 'Z') ||
			(character >= 'a' && character <= 'z') ||
			(character >= '0' && character <= '9') ||
			character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

var roomIconPresets = []string{
	"meeting", "group", "check", "document", "event", "project", "business", "study",
	"security", "star", "idea", "heart", "magcup", "beer", "music", "sports", "travel",
}

// RoomIconPresetValues returns the fixed official room-create vocabulary.
// Callers receive a copy so catalog construction cannot mutate domain policy.
func RoomIconPresetValues() []string {
	return append([]string(nil), roomIconPresets...)
}

func validRoomIconPreset(value string) bool {
	for _, preset := range roomIconPresets {
		if value == preset {
			return true
		}
	}
	return false
}

func validateMessagePeriod(period MessagePeriod) error {
	if period.Since < 0 || period.Until < 0 {
		return fmt.Errorf("message period bounds must be positive Unix times when present")
	}
	if period.Since > 0 && period.Until > 0 && period.Since >= period.Until {
		return fmt.Errorf("message period must be a non-empty half-open interval")
	}
	if period.Day == "" && period.TimeZone == "" {
		return nil
	}
	if period.Day == "" || period.TimeZone != MessageDayTimeZone {
		return fmt.Errorf("message day period requires an exact day and the fixed time zone")
	}
	expected, err := messageDayPeriod(period.Day)
	if err != nil {
		return err
	}
	if period != expected {
		return fmt.Errorf("message day period bounds do not match its calendar day")
	}
	return nil
}

func messageDayPeriod(day string) (MessagePeriod, error) {
	start, err := time.ParseInLocation("2006-01-02", day, messageDayLocation)
	if err != nil || start.Format("2006-01-02") != day {
		return MessagePeriod{}, fmt.Errorf("message day must use a valid YYYY-MM-DD date")
	}
	period := MessagePeriod{
		Since:    start.Unix(),
		Until:    start.AddDate(0, 0, 1).Unix(),
		Day:      day,
		TimeZone: MessageDayTimeZone,
	}
	if period.Since <= 0 || period.Until <= period.Since {
		return MessagePeriod{}, fmt.Errorf("message day must resolve to a positive non-empty interval")
	}
	return period, nil
}

func validateMessageFilter(filter MessageFilter) error {
	if err := validateMessagePeriod(filter.Period); err != nil {
		return fmt.Errorf("message selection period is invalid: %w", err)
	}
	if filter.StartIndex < 0 || filter.StartIndex > MaxMessageSelectionCount {
		return fmt.Errorf("message selection start index must be between 1 and %d when present", MaxMessageSelectionCount)
	}
	if filter.Count < 0 || filter.Count > MaxMessageSelectionCount {
		return fmt.Errorf("message selection count must be between 1 and %d when present", MaxMessageSelectionCount)
	}
	if filter.Count > 0 && filter.StartIndex == 0 {
		return fmt.Errorf("message selection count requires an explicit or defaulted start index")
	}
	if len(filter.Senders) == 0 && len(filter.Contains) == 0 && filter.Period == (MessagePeriod{}) && filter.StartIndex == 0 && filter.Count == 0 {
		if filter.Context != "" {
			return fmt.Errorf("message context requires a sender, body-term, period, or message index selection")
		}
		return nil
	}
	if len(filter.Senders) > 100 {
		return fmt.Errorf("message filter supports at most 100 sender references")
	}
	if len(filter.Contains) > MaxMessageContainsTerms {
		return fmt.Errorf("message filter supports at most %d body terms", MaxMessageContainsTerms)
	}
	for _, term := range filter.Contains {
		if term == "" {
			return fmt.Errorf("message filter body terms must not be empty")
		}
		if !utf8.ValidString(term) {
			return fmt.Errorf("message filter body terms must be valid UTF-8")
		}
		if len(term) > MaxMessageContainsTermBytes {
			return fmt.Errorf("message filter body terms must not exceed %d UTF-8 bytes", MaxMessageContainsTermBytes)
		}
	}
	if filter.Context != MessageContextNone && filter.Context != MessageContextReplies {
		return fmt.Errorf("message filter context is missing or invalid")
	}
	seen := make(map[Reference]struct{}, len(filter.Senders))
	for _, sender := range filter.Senders {
		if sender.Kind != ReferenceAccount {
			return fmt.Errorf("message filter senders must be account references")
		}
		if err := ValidateReference(sender.Kind, sender.Value); err != nil {
			return fmt.Errorf("message filter sender reference is invalid: %w", err)
		}
		if _, exists := seen[sender]; exists {
			return fmt.Errorf("message filter sender references must be unique")
		}
		seen[sender] = struct{}{}
	}
	return nil
}

func validateMessageShowFilter(filter MessageFilter) error {
	if len(filter.Senders) != 0 || len(filter.Contains) != 0 || filter.Period != (MessagePeriod{}) || filter.StartIndex != 0 || filter.Count != 0 {
		return fmt.Errorf("messages.show context does not accept sender, body-term, period, or index selection")
	}
	switch filter.Context {
	case "", MessageContextNone, MessageContextReplies:
		return nil
	default:
		return fmt.Errorf("messages.show context is invalid")
	}
}

func messageFilterActive(filter MessageFilter) bool {
	return len(filter.Senders) > 0 || len(filter.Contains) > 0 || filter.Period != (MessagePeriod{}) || filter.Context != "" || filter.StartIndex > 0 || filter.Count > 0
}

func (t Task) Valid() bool {
	switch t {
	case TaskAccountShow, TaskAccountStatus, TaskPersonalTasksList, TaskContactsList,
		TaskRoomsList, TaskRoomsCreate, TaskRoomsShow, TaskRoomsUpdate, TaskRoomsLeave,
		TaskRoomsDelete, TaskMembersFind, TaskMembersList, TaskMembersReplace, TaskMessagesList, TaskMessagesResources,
		TaskMessagesSend, TaskMessagesReconcileSend, TaskMessagesMarkRead, TaskMessagesMarkUnread, TaskMessagesShow,
		TaskMessagesUpdate, TaskMessagesDelete, TaskRoomTasksList, TaskRoomTasksCreate,
		TaskRoomTasksShow, TaskRoomTasksSetStatus, TaskFilesList, TaskFilesUpload,
		TaskFilesShow, TaskInviteLinkShow, TaskInviteLinkCreate, TaskInviteLinkUpdate,
		TaskInviteLinkDelete, TaskContactRequestsList, TaskContactRequestsAccept,
		TaskContactRequestsReject:
		return true
	default:
		return false
	}
}

func validateText(name, value string, limit int) error {
	if !utf8.ValidString(value) || len(value) > limit {
		return fmt.Errorf("%s must be valid UTF-8 within %d bytes", name, limit)
	}
	if strings.IndexByte(value, 0) >= 0 {
		return fmt.Errorf("%s must not contain NUL", name)
	}
	return nil
}

type Account struct {
	Ref              Reference
	Room             Reference
	Name             string
	ChatworkID       string
	OrganizationID   string
	OrganizationName string
	Department       string
	Title            string
	URL              string
	Introduction     string
	Mail             string
	Telephone        string
	Extension        string
	Mobile           string
	Skype            string
	Facebook         string
	Twitter          string
	AvatarURL        string
	LoginMail        string
	Role             string
}

type Status struct {
	UnreadRooms  int64
	MentionRooms int64
	TaskRooms    int64
	Unread       int64
	Mentions     int64
	Tasks        int64
}

type Room struct {
	Ref            Reference
	Name           string
	Type           string
	Role           string
	Sticky         bool
	Unread         int64
	Mentions       int64
	MyTasks        int64
	Messages       int64
	Files          int64
	Tasks          int64
	IconURL        string
	LastUpdateTime int64
	Description    string
}

type Message struct {
	Ref                  Reference
	Room                 Reference
	Sender               Account
	Body                 string
	BodySegments         *MessageBodySegments
	BodyPatternCandidate MessageBodyPatternCandidate
	CompletionEvidence   *MessageCompletionEvidence
	SendTime             int64
	UpdateTime           *int64
	RelationState        MessageRelationState
	Recipients           []Reference
	Replies              []Relation
	Quotes               []Relation
	QuoteMatches         []MessageQuoteMatch
}

// MessageCompletionEvidence is untrusted content used only to compare candidates.
type MessageCompletionEvidence struct {
	AssigneeText string
	TaskBody     string
}

// MessageBodyPatternCandidate describes an unverified shape of external text.
type MessageBodyPatternCandidate string

const (
	MessageBodyPatternTaskAdded    MessageBodyPatternCandidate = "unverified:task-added"
	MessageBodyPatternTaskDone     MessageBodyPatternCandidate = "unverified:task-done"
	MessageBodyPatternTaskReverted MessageBodyPatternCandidate = "unverified:task-reverted"
	MessageBodyPatternTaskEdited   MessageBodyPatternCandidate = "unverified:task-edited"
	MessageBodyPatternFileUploaded MessageBodyPatternCandidate = "unverified:file-uploaded"
)

// MessageBodySegments retains the order and kind of semantic body content.
// A nil pointer means the provider notation was not understood completely.
type MessageBodySegments struct {
	Segments []MessageBodySegment
	Removed  []MessageBodyRemovedSpan
}

// MessageBodyRemovedSpan records recognized notation omitted from the semantic text.
// Classification is the adapter's responsibility; offsets alone cannot prove grammar.
type MessageBodyRemovedSpan struct {
	SourceStart int
	SourceEnd   int
}

type MessageBodySegmentKind string

const (
	MessageBodyText  MessageBodySegmentKind = "text"
	MessageBodyQuote MessageBodySegmentKind = "quote"
	MessageBodyCode  MessageBodySegmentKind = "code"
)

// SourceStart and SourceEnd are half-open byte offsets into the exact source body.
type MessageBodySegment struct {
	Kind        MessageBodySegmentKind
	Text        string
	SourceStart int
	SourceEnd   int
	Quote       *MessageBodyQuoteMetadata
}

type MessageBodyQuoteMetadata struct {
	Author    Reference
	Timestamp string
}

// MessageRelationState records whether the complete reviewed relation set was
// derived from provider notation. The zero value is complete so existing
// provider-independent fixtures cannot accidentally claim uncertainty. An
// unknown state carries no partial relation facts: retaining a few facts after
// one malformed tag would overstate what the notation proved.
type MessageRelationState uint8

const (
	MessageRelationsComplete MessageRelationState = iota
	MessageRelationsUnknown
)

type Relation struct {
	Kind       string
	Target     Reference
	Resolved   bool
	ExternalID string
}

type WorkTask struct {
	Ref        Reference
	Room       Room
	Account    Account
	AssignedBy Account
	Message    Reference
	Body       string
	LimitTime  *int64
	Status     string
	LimitType  *string
}

type File struct {
	Ref         Reference
	Room        Reference
	Account     Account
	Message     Reference
	Name        string
	Size        int64
	UploadTime  int64
	DownloadURL string
}

type InviteLink struct {
	Ref           Reference
	Public        bool
	URL           string
	NeedsApproval bool
	Description   string
}

type ContactRequest struct {
	Ref     Reference
	Account Account
	Message string
}

// RoomScopedCreation preserves both newly created object identities and the
// exact room scope supplied by the caller. The parent is part of the task
// result rather than presentation reconstruction.
type RoomScopedCreation struct {
	Refs       []Reference
	ParentRoom Reference
}

// ReadState represents the provider-confirmed room counters after a read-state
// mutation. A pointer on Result distinguishes an explicit 0/0 state from a
// task that did not return read-state facts.
type ReadState struct {
	Unread   int64
	Mentions int64
}

// Acknowledgement records a provider-confirmed empty-body mutation and the
// exact target supplied by the caller.
type Acknowledgement struct {
	Acknowledged bool
	Target       Reference
}

// MembershipCounts is the typed members.replace outcome. Its fields use
// provider-independent task vocabulary instead of wire response keys.
type MembershipCounts struct {
	Administrators int64
	Members        int64
	Readonly       int64
}

type Coverage struct {
	Kind        string
	Limit       int
	Complete    bool
	Description string
}

// MessageAccessLimitation is the provider-authored completeness signal for one
// messages.list invocation. It is independent from Coverage: a recent or
// differential window is bounded even when no messages inside that window are
// access-restricted.
type MessageAccessLimitation uint8

const (
	MessageAccessNone MessageAccessLimitation = iota
	MessageAccessPartial
	MessageAccessAll
)

// MessageSelection records how an application-owned filter projected one
// provider message window. Source sequences retain their original one-based
// positions even when filtering creates gaps. Anchor sequences identify the
// direct filter matches; other displayed sequences are bounded reply context.
type MessageSelection struct {
	Filter          MessageFilter
	SourceCount     int
	CandidateCount  int
	ItemsPerPage    int
	NextStartIndex  int
	SourceSequences []int
	AnchorSequences []int
}

// MemberSelection records how the application projected one complete room
// member collection by display-name query. A result remains a candidate set;
// it never declares that one matching external name is the selected identity.
type MemberSelection struct {
	Query       string
	SourceCount int
}

// RoomSelection records how the application projected the complete joined-room
// collection by a case-insensitive display-name query. CandidateCount is kept
// explicit so presentation does not have to infer provenance from the result
// slice. A result remains a candidate set even when it contains one room.
type RoomSelection struct {
	Query          string
	SourceCount    int
	CandidateCount int
}

// Result is a typed semantic union. Only fields relevant to Task are populated.
type Result struct {
	Task     Task
	Coverage Coverage
	// MessageRoom is the exact room scope of a messages.list window. It remains
	// present when Messages is an explicitly empty collection so presentation
	// never has to reconstruct the requested room from an item.
	MessageRoom               Reference
	MessageAccess             MessageAccessLimitation
	Account                   *Account
	Status                    *Status
	Rooms                     []Room
	Accounts                  []Account
	Messages                  []Message
	Tasks                     []WorkTask
	Files                     []File
	InviteLink                *InviteLink
	Requests                  []ContactRequest
	Created                   []Reference
	Affected                  []Reference
	CreatedInRoom             *RoomScopedCreation
	ReadState                 *ReadState
	Acknowledgement           *Acknowledgement
	MembershipCounts          *MembershipCounts
	MemberSelection           *MemberSelection
	RoomSelection             *RoomSelection
	MessageSelection          *MessageSelection
	MessageReachability       *MessageReachability
	MessageRelationResolution *MessageRelationResolution
	MessageShowContext        *MessageShowContext
	MessageShowAround         *MessageShowAround
	MessageSendReconciliation *MessageSendReconciliation
	MessageResources          *MessageResources
}

// Validate proves that the semantic union uses the one result variant owned by
// Task. It deliberately validates provider-independent result shape here so a
// renderer cannot guess whether a zero value was absent or explicitly
// returned.
func (r Result) Validate() error {
	if !r.Task.Valid() {
		return fmt.Errorf("Chatwork result task is missing or invalid")
	}
	if r.Task != TaskMessagesList && r.Task != TaskMessagesReconcileSend && r.MessageRoom != (Reference{}) {
		return fmt.Errorf("Chatwork result message room is only valid for messages.list or messages.reconcile-send")
	}
	if r.Task != TaskMessagesList && r.Task != TaskMessagesReconcileSend && r.MessageAccess != MessageAccessNone {
		return fmt.Errorf("Chatwork result message access limitation is only valid for messages.list or messages.reconcile-send")
	}
	if r.Task != TaskMessagesList && r.MessageSelection != nil {
		return fmt.Errorf("Chatwork result message selection is only valid for messages.list")
	}
	if r.Task != TaskMessagesList && r.MessageReachability != nil {
		return fmt.Errorf("Chatwork result message reachability is only valid for messages.list")
	}
	if r.Task != TaskMessagesList && r.Task != TaskMessagesShow && r.MessageRelationResolution != nil {
		return fmt.Errorf("Chatwork result message relation resolution is only valid for messages.list or messages.show")
	}
	if r.Task != TaskMessagesShow && r.MessageShowContext != nil {
		return fmt.Errorf("Chatwork result exact-message context is only valid for messages.show")
	}
	if r.Task != TaskMessagesShow && r.MessageShowAround != nil {
		return fmt.Errorf("Chatwork result exact-message around context is only valid for messages.show")
	}
	if r.Task != TaskMembersFind && r.MemberSelection != nil {
		return fmt.Errorf("Chatwork result member selection is only valid for members.find")
	}
	if r.Task != TaskRoomsList && r.RoomSelection != nil {
		return fmt.Errorf("Chatwork result room selection is only valid for rooms.list")
	}
	if r.Task != TaskMessagesReconcileSend && r.MessageSendReconciliation != nil {
		return fmt.Errorf("Chatwork send reconciliation result is only valid for messages.reconcile-send")
	}
	if r.Task != TaskMessagesResources && r.MessageResources != nil {
		return fmt.Errorf("Chatwork message resources result is only valid for messages.resources")
	}
	if r.Coverage.Limit < 0 {
		return fmt.Errorf("Chatwork result coverage limit must not be negative")
	}

	variant := r.resultVariant()
	want := ""
	switch r.Task {
	case TaskAccountShow, TaskContactRequestsAccept:
		want = "account"
	case TaskAccountStatus:
		want = "status"
	case TaskPersonalTasksList, TaskRoomTasksList, TaskRoomTasksShow:
		want = "tasks"
	case TaskContactsList, TaskMembersFind, TaskMembersList:
		want = "accounts"
	case TaskRoomsList, TaskRoomsShow:
		want = "rooms"
	case TaskRoomsCreate:
		want = "created"
	case TaskRoomsUpdate, TaskMessagesUpdate, TaskMessagesDelete, TaskRoomTasksSetStatus:
		want = "affected"
	case TaskRoomsLeave, TaskRoomsDelete, TaskContactRequestsReject:
		want = "acknowledgement"
	case TaskMembersReplace:
		want = "membership-counts"
	case TaskMessagesList, TaskMessagesShow:
		want = "messages"
	case TaskMessagesReconcileSend:
		want = "message-send-reconciliation"
	case TaskMessagesResources:
		want = "message-resources"
	case TaskMessagesSend, TaskRoomTasksCreate, TaskFilesUpload:
		want = "room-scoped-creation"
	case TaskMessagesMarkRead, TaskMessagesMarkUnread:
		want = "read-state"
	case TaskFilesList, TaskFilesShow:
		want = "files"
	case TaskInviteLinkShow, TaskInviteLinkCreate, TaskInviteLinkUpdate, TaskInviteLinkDelete:
		want = "invite-link"
	case TaskContactRequestsList:
		want = "contact-requests"
	}
	if variant != want {
		return fmt.Errorf("Chatwork result variant is %q, want %q for %s", variant, want, r.Task)
	}

	switch r.Task {
	case TaskRoomsList:
		if r.RoomSelection != nil {
			if err := validateText("room selection query", r.RoomSelection.Query, 255); err != nil || r.RoomSelection.Query == "" {
				return fmt.Errorf("rooms.list result query is invalid")
			}
			if r.RoomSelection.SourceCount < 0 || r.RoomSelection.CandidateCount < 0 {
				return fmt.Errorf("rooms.list result selection counts must not be negative")
			}
			if r.RoomSelection.CandidateCount != len(r.Rooms) {
				return fmt.Errorf("rooms.list candidate count does not match its rooms")
			}
			if r.RoomSelection.SourceCount < r.RoomSelection.CandidateCount {
				return fmt.Errorf("rooms.list source count is smaller than its candidate count")
			}
			if !r.Coverage.Complete {
				return fmt.Errorf("queried rooms.list requires a complete joined-room source")
			}
		}
	case TaskMembersFind:
		if r.MemberSelection == nil {
			return fmt.Errorf("members.find result is missing selection metadata")
		}
		if err := validateText("member selection query", r.MemberSelection.Query, 255); err != nil || r.MemberSelection.Query == "" {
			return fmt.Errorf("members.find result query is invalid")
		}
		if r.MemberSelection.SourceCount < len(r.Accounts) {
			return fmt.Errorf("members.find source count is smaller than its candidate count")
		}
		if !r.Coverage.Complete {
			return fmt.Errorf("members.find requires a complete room member source")
		}
	case TaskRoomsShow:
		if len(r.Rooms) != 1 {
			return fmt.Errorf("rooms.show result must contain exactly one room")
		}
	case TaskMessagesShow:
		if len(r.Messages) != 1 {
			return fmt.Errorf("messages.show result must contain exactly one message")
		}
	case TaskMessagesReconcileSend:
		if r.MessageSendReconciliation == nil {
			return fmt.Errorf("messages.reconcile-send result is missing reconciliation metadata")
		}
	case TaskMessagesResources:
		if r.Coverage != (Coverage{}) {
			return fmt.Errorf("messages.resources must declare bounds on its selected source records")
		}
	case TaskRoomTasksShow:
		if len(r.Tasks) != 1 {
			return fmt.Errorf("room-tasks.show result must contain exactly one task")
		}
	case TaskFilesShow:
		if len(r.Files) != 1 {
			return fmt.Errorf("files.show result must contain exactly one file")
		}
	}

	if err := r.validateVariantFacts(); err != nil {
		return err
	}
	return r.validateMessageQuoteCandidateBindings()
}

// ValidateFor additionally binds result identities to the exact validated
// request. A structurally valid result for another parent or target is not a
// valid outcome of this invocation.
func (r Result) ValidateFor(request Request) error {
	if err := request.Validate(); err != nil {
		return fmt.Errorf("Chatwork result request is invalid: %w", err)
	}
	if r.Task != request.Task {
		return fmt.Errorf("Chatwork result task is %s, want %s", r.Task, request.Task)
	}
	if err := r.Validate(); err != nil {
		return err
	}

	switch r.Task {
	case TaskMessagesResources:
		if r.MessageResources == nil || r.MessageResources.Room != request.Room || r.MessageResources.Message != request.Message || r.MessageResources.Kind != request.MessageResourcesKind || (r.MessageResources.Candidates != nil) != request.MessageTaskCandidates {
			return fmt.Errorf("Chatwork message resources result does not match the exact room, message, and selected kind")
		}
		return nil
	case TaskRoomsList:
		if request.RoomQuery != "" {
			if r.RoomSelection == nil || r.RoomSelection.Query != request.RoomQuery {
				return fmt.Errorf("rooms.list result query does not match the request")
			}
			for _, room := range r.Rooms {
				if !ContainsFold(room.Name, request.RoomQuery) {
					return fmt.Errorf("rooms.list result contains a non-matching room")
				}
			}
		} else if r.RoomSelection != nil {
			return fmt.Errorf("unqueried rooms.list result must not contain selection metadata")
		}
	case TaskMembersFind:
		if r.MemberSelection.Query != request.MemberQuery {
			return fmt.Errorf("members.find result query does not match the request")
		}
		for _, account := range r.Accounts {
			if !strings.Contains(account.Name, request.MemberQuery) {
				return fmt.Errorf("members.find result contains a non-matching account")
			}
		}
	case TaskMessagesList:
		if r.MessageRoom != request.Room {
			return fmt.Errorf("Chatwork result message room does not match the request")
		}
		if messageFilterActive(request.MessageFilter) {
			if r.MessageSelection == nil {
				return fmt.Errorf("Chatwork filtered message result is missing selection metadata")
			}
			if !equalMessageFilters(r.MessageSelection.Filter, request.MessageFilter) {
				return fmt.Errorf("Chatwork result message filter does not match the request")
			}
		} else if r.MessageSelection != nil {
			return fmt.Errorf("Chatwork unfiltered message result must not contain selection metadata")
		}
		if request.MessageFilter.Period != (MessagePeriod{}) {
			if r.MessageReachability == nil || r.MessageReachability.PeriodReachability == "" {
				return fmt.Errorf("Chatwork period-selected message result is missing reachability metadata")
			}
		} else if r.MessageReachability != nil && r.MessageReachability.PeriodReachability != "" {
			return fmt.Errorf("Chatwork message result without a period must not declare period reachability")
		}
		if request.MessageRelationFetchLimit > 0 {
			if r.MessageRelationResolution == nil || r.MessageRelationResolution.FetchLimit != request.MessageRelationFetchLimit {
				return fmt.Errorf("Chatwork message relation resolution does not match the request budget")
			}
		} else if r.MessageRelationResolution != nil {
			return fmt.Errorf("Chatwork message result without a relation budget must not declare relation resolution")
		}
	case TaskMessagesReconcileSend:
		if r.MessageRoom != request.Room || r.MessageSendReconciliation == nil || r.MessageSendReconciliation.Room != request.Room {
			return fmt.Errorf("Chatwork send reconciliation room does not match the request")
		}
	case TaskMessagesShow:
		if len(r.Messages) != 1 || r.Messages[0].Room != request.Room || r.Messages[0].Ref != request.Message {
			return fmt.Errorf("Chatwork exact message result does not match the requested room and message")
		}
		if request.MessageFilter.Context == MessageContextReplies {
			if r.MessageShowContext == nil || r.MessageShowContext.Anchor != request.Message {
				return fmt.Errorf("Chatwork exact message reply context does not match the request")
			}
		} else if r.MessageShowContext != nil {
			return fmt.Errorf("Chatwork exact message result without replies context must not contain reply children")
		}
		if request.MessageAround != nil {
			if r.MessageShowAround == nil || r.MessageShowAround.Anchor != request.Message || r.MessageShowAround.Requested != request.MessageAround.Count {
				return fmt.Errorf("Chatwork exact message around context does not match the request")
			}
		} else if r.MessageShowAround != nil {
			return fmt.Errorf("Chatwork exact message result without around input must not contain around context")
		}
		if request.MessageRelationFetchLimit > 0 {
			if r.MessageRelationResolution == nil || r.MessageRelationResolution.FetchLimit != request.MessageRelationFetchLimit {
				return fmt.Errorf("Chatwork exact message relation resolution does not match the request budget")
			}
		} else if r.MessageRelationResolution != nil {
			return fmt.Errorf("Chatwork exact message result without a relation budget must not declare relation resolution")
		}
	case TaskMessagesSend, TaskRoomTasksCreate, TaskFilesUpload:
		if r.CreatedInRoom.ParentRoom != request.Room {
			return fmt.Errorf("Chatwork result parent room does not match the request")
		}
	case TaskRoomsLeave, TaskRoomsDelete:
		if r.Acknowledgement.Target != request.Room {
			return fmt.Errorf("Chatwork result acknowledged room does not match the request")
		}
	case TaskContactRequestsReject:
		if r.Acknowledgement.Target != request.Request {
			return fmt.Errorf("Chatwork result acknowledged contact request does not match the request")
		}
	case TaskRoomsUpdate:
		if len(r.Affected) != 1 || r.Affected[0] != request.Room {
			return fmt.Errorf("Chatwork result affected room does not match the request")
		}
	case TaskMessagesUpdate, TaskMessagesDelete:
		if len(r.Affected) != 1 || r.Affected[0] != request.Message {
			return fmt.Errorf("Chatwork result affected message does not match the request")
		}
	case TaskRoomTasksSetStatus:
		if len(r.Affected) != 1 || r.Affected[0] != request.TaskRef {
			return fmt.Errorf("Chatwork result affected task does not match the request")
		}
	case TaskInviteLinkUpdate, TaskInviteLinkDelete:
		if r.InviteLink.Ref != request.Invite {
			return fmt.Errorf("Chatwork result invite link does not match the request")
		}
	}
	return nil
}

func (r Result) resultVariant() string {
	variants := make([]string, 0, 16)
	add := func(name string, present bool) {
		if present {
			variants = append(variants, name)
		}
	}
	add("account", r.Account != nil)
	add("status", r.Status != nil)
	add("rooms", r.Rooms != nil)
	add("accounts", r.Accounts != nil)
	add("messages", r.Messages != nil)
	add("message-send-reconciliation", r.MessageSendReconciliation != nil)
	add("message-resources", r.MessageResources != nil)
	add("tasks", r.Tasks != nil)
	add("files", r.Files != nil)
	add("invite-link", r.InviteLink != nil)
	add("contact-requests", r.Requests != nil)
	add("created", r.Created != nil)
	add("affected", r.Affected != nil)
	add("room-scoped-creation", r.CreatedInRoom != nil)
	add("read-state", r.ReadState != nil)
	add("acknowledgement", r.Acknowledgement != nil)
	add("membership-counts", r.MembershipCounts != nil)
	if len(variants) == 1 {
		return variants[0]
	}
	if len(variants) == 0 {
		return "absent"
	}
	return strings.Join(variants, "+")
}

func (r Result) validateVariantFacts() error {
	validateRefs := func(refs []Reference, kind ReferenceKind, allowMany bool) error {
		if len(refs) == 0 || (!allowMany && len(refs) != 1) {
			return fmt.Errorf("Chatwork result must contain the declared %s reference cardinality", kind)
		}
		seen := make(map[Reference]struct{}, len(refs))
		for _, ref := range refs {
			if err := validateResultReference("mutation identity", ref, kind, false); err != nil {
				return err
			}
			if _, exists := seen[ref]; exists {
				return fmt.Errorf("Chatwork result contains a duplicate %s reference", kind)
			}
			seen[ref] = struct{}{}
		}
		return nil
	}

	switch r.Task {
	case TaskAccountShow, TaskContactRequestsAccept:
		return validateResultAccount("account", *r.Account, false)
	case TaskContactsList, TaskMembersFind, TaskMembersList:
		for index, account := range r.Accounts {
			if err := validateResultAccount(fmt.Sprintf("account[%d]", index), account, false); err != nil {
				return err
			}
		}
	case TaskRoomsList, TaskRoomsShow:
		for index, room := range r.Rooms {
			if err := validateResultRoom(fmt.Sprintf("room[%d]", index), room); err != nil {
				return err
			}
		}
	case TaskMessagesResources:
		return validateMessageResources(*r.MessageResources)
	case TaskMessagesList, TaskMessagesShow:
		if r.Task == TaskMessagesList {
			if r.MessageAccess != MessageAccessNone && r.MessageAccess != MessageAccessPartial && r.MessageAccess != MessageAccessAll {
				return fmt.Errorf("Chatwork message access limitation is invalid")
			}
			if r.MessageAccess == MessageAccessPartial && len(r.Messages) == 0 &&
				(r.MessageSelection == nil || r.MessageSelection.SourceCount == 0) {
				return fmt.Errorf("Chatwork partially restricted message result must retain at least one visible message")
			}
			if r.MessageAccess == MessageAccessAll && len(r.Messages) != 0 {
				return fmt.Errorf("Chatwork fully restricted message result must not contain visible messages")
			}
			if err := validateResultReference("message window room", r.MessageRoom, ReferenceRoom, false); err != nil {
				return err
			}
			if r.Coverage.Limit <= 0 {
				return fmt.Errorf("Chatwork message window requires a positive source limit")
			}
			if r.Coverage.Limit > MaxMessageSelectionCount {
				return fmt.Errorf("Chatwork message window exceeds the provider source-limit contract")
			}
			if len(r.Messages) > r.Coverage.Limit {
				return fmt.Errorf("Chatwork message window exceeds its declared source limit")
			}
		}
		for index, message := range r.Messages {
			if err := validateResultMessage(fmt.Sprintf("message[%d]", index), message); err != nil {
				return err
			}
			if r.Task == TaskMessagesList && message.Room != r.MessageRoom {
				return fmt.Errorf("Chatwork result message[%d] room does not match the message window", index)
			}
		}
		if r.Task == TaskMessagesList && r.MessageSelection != nil {
			if err := validateMessageSelection(*r.MessageSelection, r.Messages, r.Coverage); err != nil {
				return err
			}
		}
		if r.Task == TaskMessagesList && r.MessageReachability != nil {
			if err := validateMessageReachability(*r.MessageReachability, r.MessageSelection); err != nil {
				return err
			}
		}
		if r.MessageRelationResolution != nil {
			room := r.MessageRoom
			if r.Task == TaskMessagesShow {
				room = r.Messages[0].Room
			}
			if err := validateMessageRelationResolution(*r.MessageRelationResolution, r.Messages, room); err != nil {
				return err
			}
		}
		if r.Task == TaskMessagesShow && r.MessageShowContext != nil {
			if err := validateMessageShowContext(*r.MessageShowContext, r.Messages[0], r.MessageRelationResolution, r.MessageShowAround); err != nil {
				return err
			}
		}
		if r.Task == TaskMessagesShow && r.MessageShowAround != nil {
			if err := validateMessageShowAround(*r.MessageShowAround, r.Messages[0], r.MessageShowContext); err != nil {
				return err
			}
		}
	case TaskMessagesReconcileSend:
		if err := validateResultReference("send reconciliation room", r.MessageRoom, ReferenceRoom, false); err != nil {
			return err
		}
		if r.MessageAccess != MessageAccessNone && r.MessageAccess != MessageAccessPartial && r.MessageAccess != MessageAccessAll {
			return fmt.Errorf("messages.reconcile-send result access limitation is invalid")
		}
		if r.Coverage.Kind != "latest_window" || r.Coverage.Limit != MaxMessageSelectionCount || r.Coverage.Complete {
			return fmt.Errorf("messages.reconcile-send requires the bounded latest message window")
		}
		if err := validateMessageSendReconciliation(*r.MessageSendReconciliation, r.MessageRoom, r.Coverage, r.MessageAccess); err != nil {
			return err
		}
	case TaskPersonalTasksList, TaskRoomTasksList, TaskRoomTasksShow:
		accountOptional := r.Task == TaskPersonalTasksList
		for index, task := range r.Tasks {
			if err := validateResultWorkTask(fmt.Sprintf("task[%d]", index), task, accountOptional); err != nil {
				return err
			}
		}
	case TaskFilesList, TaskFilesShow:
		for index, file := range r.Files {
			if err := validateResultFile(fmt.Sprintf("file[%d]", index), file); err != nil {
				return err
			}
		}
	case TaskInviteLinkShow, TaskInviteLinkCreate, TaskInviteLinkUpdate, TaskInviteLinkDelete:
		return validateResultReference("invite link", r.InviteLink.Ref, ReferenceInvite, false)
	case TaskContactRequestsList:
		for index, request := range r.Requests {
			if err := validateResultContactRequest(fmt.Sprintf("contact request[%d]", index), request); err != nil {
				return err
			}
		}
	case TaskRoomsCreate:
		return validateRefs(r.Created, ReferenceRoom, false)
	case TaskRoomsUpdate:
		return validateRefs(r.Affected, ReferenceRoom, false)
	case TaskMessagesUpdate, TaskMessagesDelete:
		return validateRefs(r.Affected, ReferenceMessage, false)
	case TaskRoomTasksSetStatus:
		return validateRefs(r.Affected, ReferenceTask, false)
	case TaskMessagesSend:
		if err := validateRefs(r.CreatedInRoom.Refs, ReferenceMessage, false); err != nil {
			return err
		}
		return validateResultReference("parent room", r.CreatedInRoom.ParentRoom, ReferenceRoom, false)
	case TaskRoomTasksCreate:
		if err := validateRefs(r.CreatedInRoom.Refs, ReferenceTask, true); err != nil {
			return err
		}
		return validateResultReference("parent room", r.CreatedInRoom.ParentRoom, ReferenceRoom, false)
	case TaskFilesUpload:
		if err := validateRefs(r.CreatedInRoom.Refs, ReferenceFile, false); err != nil {
			return err
		}
		return validateResultReference("parent room", r.CreatedInRoom.ParentRoom, ReferenceRoom, false)
	case TaskMessagesMarkRead, TaskMessagesMarkUnread:
		if r.ReadState.Unread < 0 || r.ReadState.Mentions < 0 {
			return fmt.Errorf("Chatwork read-state counts must not be negative")
		}
	case TaskRoomsLeave, TaskRoomsDelete:
		if !r.Acknowledgement.Acknowledged {
			return fmt.Errorf("Chatwork room acknowledgement must be explicit")
		}
		return validateResultReference("acknowledged room", r.Acknowledgement.Target, ReferenceRoom, false)
	case TaskContactRequestsReject:
		if !r.Acknowledgement.Acknowledged {
			return fmt.Errorf("Chatwork contact-request acknowledgement must be explicit")
		}
		return validateResultReference("acknowledged contact request", r.Acknowledgement.Target, ReferenceRequest, false)
	case TaskMembersReplace:
		if r.MembershipCounts.Administrators < 0 || r.MembershipCounts.Members < 0 || r.MembershipCounts.Readonly < 0 {
			return fmt.Errorf("Chatwork membership counts must not be negative")
		}
	}
	return nil
}

func validateMessageSelection(selection MessageSelection, messages []Message, coverage Coverage) error {
	if !messageFilterActive(selection.Filter) {
		return fmt.Errorf("Chatwork message selection requires an active filter")
	}
	if err := validateMessageFilter(selection.Filter); err != nil {
		return fmt.Errorf("Chatwork message selection filter is invalid: %w", err)
	}
	if coverage.Limit <= 0 {
		return fmt.Errorf("Chatwork message selection requires a positive source limit")
	}
	if selection.SourceCount < len(messages) || selection.SourceCount > coverage.Limit {
		return fmt.Errorf("Chatwork message selection source count is outside its declared bound")
	}
	if selection.CandidateCount < 0 || selection.CandidateCount > selection.SourceCount {
		return fmt.Errorf("Chatwork message selection candidate count is outside its source window")
	}
	if len(selection.Filter.Senders) == 0 && len(selection.Filter.Contains) == 0 && selection.Filter.Period == (MessagePeriod{}) && selection.CandidateCount != selection.SourceCount {
		return fmt.Errorf("Chatwork message selection without primary predicates must consider every source message")
	}
	if selection.SourceSequences == nil || selection.AnchorSequences == nil {
		return fmt.Errorf("Chatwork message selection provenance must be explicit")
	}
	if len(selection.SourceSequences) != len(messages) {
		return fmt.Errorf("Chatwork message selection sequence count does not match displayed messages")
	}
	previous := 0
	sequenceSet := make(map[int]struct{}, len(selection.SourceSequences))
	for _, sequence := range selection.SourceSequences {
		if sequence <= previous || sequence > selection.SourceCount {
			return fmt.Errorf("Chatwork message source sequences must be strictly increasing within the source window")
		}
		previous = sequence
		sequenceSet[sequence] = struct{}{}
	}
	previous = 0
	anchorSet := make(map[int]struct{}, len(selection.AnchorSequences))
	for _, sequence := range selection.AnchorSequences {
		if sequence <= previous {
			return fmt.Errorf("Chatwork message anchor sequences must be strictly increasing")
		}
		if _, exists := sequenceSet[sequence]; !exists {
			return fmt.Errorf("Chatwork message anchor sequence is not displayed")
		}
		previous = sequence
		anchorSet[sequence] = struct{}{}
	}
	startOffset := 0
	if selection.Filter.StartIndex > 0 {
		startOffset = selection.Filter.StartIndex - 1
	}
	wantAnchors := selection.CandidateCount - startOffset
	if wantAnchors < 0 {
		wantAnchors = 0
	}
	if selection.Filter.Count > 0 && wantAnchors > selection.Filter.Count {
		wantAnchors = selection.Filter.Count
	}
	if len(selection.AnchorSequences) != wantAnchors {
		return fmt.Errorf("Chatwork message selection anchor count does not match its start index and requested count")
	}
	indexed := selection.Filter.StartIndex > 0 || selection.Filter.Count > 0
	if indexed && selection.ItemsPerPage != wantAnchors {
		return fmt.Errorf("Chatwork message selection items-per-page does not match its primary anchors")
	}
	if !indexed && selection.ItemsPerPage != 0 {
		return fmt.Errorf("Chatwork sender-only message selection must not declare page metadata")
	}
	wantNextStartIndex := 0
	if selection.Filter.Count > 0 && startOffset+wantAnchors < selection.CandidateCount {
		wantNextStartIndex = selection.Filter.StartIndex + wantAnchors
	}
	if selection.NextStartIndex != wantNextStartIndex {
		return fmt.Errorf("Chatwork message selection next start index does not match its remaining candidates")
	}
	if selection.Filter.Context == MessageContextNone && !equalSequences(selection.AnchorSequences, selection.SourceSequences) {
		return fmt.Errorf("Chatwork message selection without context must mark every displayed message as an anchor")
	}

	senderSet := make(map[Reference]struct{}, len(selection.Filter.Senders))
	for _, sender := range selection.Filter.Senders {
		senderSet[sender] = struct{}{}
	}
	anchorRefs := make(map[Reference]struct{}, len(anchorSet))
	anchorMessages := make([]Message, 0, len(anchorSet))
	for index, message := range messages {
		_, senderMatches := senderSet[message.Sender.Ref]
		_, markedAnchor := anchorSet[selection.SourceSequences[index]]
		if markedAnchor && len(senderSet) > 0 && !senderMatches {
			return fmt.Errorf("Chatwork message selection anchor does not match its sender filter")
		}
		if markedAnchor && !selection.Filter.Period.Contains(message.SendTime) {
			return fmt.Errorf("Chatwork message selection anchor does not match its period filter")
		}
		if markedAnchor && len(selection.Filter.Contains) > 0 {
			matched := false
			for _, term := range selection.Filter.Contains {
				if strings.Contains(message.Body, term) {
					matched = true
					break
				}
			}
			if !matched {
				return fmt.Errorf("Chatwork message selection anchor does not match its body-term filter")
			}
		}
		if markedAnchor {
			anchorRefs[message.Ref] = struct{}{}
			anchorMessages = append(anchorMessages, message)
		}
	}
	if selection.Filter.Context == MessageContextReplies {
		for index, message := range messages {
			if _, anchor := anchorSet[selection.SourceSequences[index]]; anchor {
				continue
			}
			direct := false
			for _, reply := range message.Replies {
				if reply.Resolved {
					_, direct = anchorRefs[reply.Target]
				}
				if direct {
					break
				}
			}
			if !direct {
				for _, anchor := range anchorMessages {
					for _, reply := range anchor.Replies {
						if reply.Resolved && reply.Target == message.Ref {
							direct = true
							break
						}
					}
					if direct {
						break
					}
				}
			}
			if !direct {
				return fmt.Errorf("Chatwork message selection context is not a direct resolved reply neighbor of an anchor")
			}
		}
	}
	return nil
}

// DeriveMessageReachability computes only the lower-bound facts proved by a
// non-limited latest window. Differential, empty, access-limited, or invalid-
// time sources deliberately yield unknown period reachability.
func DeriveMessageReachability(coverage Coverage, access MessageAccessLimitation, source []Message, period MessagePeriod) (MessageReachability, error) {
	if err := validateMessagePeriod(period); err != nil {
		return MessageReachability{}, err
	}
	result := MessageReachability{}
	latest := coverage.Kind == "latest_window" || coverage.Kind == "recent-window"
	if latest && access == MessageAccessNone && len(source) > 0 {
		oldest := source[0]
		for _, message := range source[1:] {
			if message.SendTime < oldest.SendTime {
				oldest = message
			}
		}
		if oldest.SendTime > 0 && oldest.Ref.Kind == ReferenceMessage && ValidateReference(ReferenceMessage, oldest.Ref.Value) == nil {
			result.OldestMessage = oldest.Ref
			result.OldestSendTime = oldest.SendTime
		}
	}
	if period == (MessagePeriod{}) {
		return result, nil
	}
	if result.OldestMessage == (Reference{}) {
		result.PeriodReachability = MessagePeriodReachabilityUnknown
		return result, nil
	}
	result.PeriodReachability = classifyMessagePeriodReachability(period, result.OldestSendTime)
	return result, nil
}

func classifyMessagePeriodReachability(period MessagePeriod, oldest int64) MessagePeriodReachability {
	if period.Until > 0 && period.Until <= oldest {
		return MessagePeriodOutsideReachableWindow
	}
	if period.Since == 0 || period.Since < oldest {
		return MessagePeriodPartiallyOutsideReachable
	}
	return MessagePeriodWithinReachableWindow
}

func validateMessageReachability(reachability MessageReachability, selection *MessageSelection) error {
	oldestPresent := reachability.OldestMessage != (Reference{})
	if oldestPresent {
		if err := validateResultReference("oldest reachable message", reachability.OldestMessage, ReferenceMessage, false); err != nil {
			return err
		}
		if reachability.OldestSendTime <= 0 {
			return fmt.Errorf("Chatwork oldest reachable message requires a positive send time")
		}
	} else if reachability.OldestSendTime != 0 {
		return fmt.Errorf("Chatwork oldest reachable send time requires a message reference")
	}
	period := MessagePeriod{}
	if selection != nil {
		period = selection.Filter.Period
	}
	if period == (MessagePeriod{}) {
		if reachability.PeriodReachability != "" {
			return fmt.Errorf("Chatwork message reachability without a period must not classify the period")
		}
		return nil
	}
	if reachability.PeriodReachability == MessagePeriodReachabilityUnknown {
		if oldestPresent {
			return fmt.Errorf("Chatwork unknown period reachability must not claim an oldest reachable boundary")
		}
		return nil
	}
	if !oldestPresent {
		return fmt.Errorf("Chatwork classified period reachability requires an oldest reachable boundary")
	}
	if reachability.PeriodReachability != classifyMessagePeriodReachability(period, reachability.OldestSendTime) {
		return fmt.Errorf("Chatwork period reachability does not match its oldest reachable boundary")
	}
	return nil
}

func validateMessageRelationResolution(resolution MessageRelationResolution, messages []Message, room Reference) error {
	if resolution.FetchLimit < 1 || resolution.FetchLimit > MaxMessageRelationFetches {
		return fmt.Errorf("Chatwork message relation fetch limit is outside its declared bound")
	}
	if resolution.FetchAttempts < 0 || resolution.FetchAttempts > resolution.FetchLimit {
		return fmt.Errorf("Chatwork message relation fetch attempts exceed their declared limit")
	}
	if resolution.Targets == nil {
		return fmt.Errorf("Chatwork message relation resolution targets must be explicit")
	}
	displayed := make(map[Reference]struct{}, len(messages))
	available := make(map[Reference]struct{}, len(messages)+len(resolution.Targets))
	for _, message := range messages {
		displayed[message.Ref] = struct{}{}
		available[message.Ref] = struct{}{}
	}
	wanted := make([]Reference, 0)
	wantedSet := make(map[Reference]struct{}, len(messages)+len(resolution.Targets))
	for ref := range displayed {
		wantedSet[ref] = struct{}{}
	}
	appendWanted := func(message Message) {
		for _, reply := range message.Replies {
			if reply.Kind != "reply" || reply.ExternalID != room.Value {
				continue
			}
			if _, seen := wantedSet[reply.Target]; !seen {
				wantedSet[reply.Target] = struct{}{}
				wanted = append(wanted, reply.Target)
			}
		}
	}
	for _, message := range messages {
		appendWanted(message)
	}
	attempts := 0
	seen := make(map[Reference]struct{}, len(resolution.Targets))
	for index, target := range resolution.Targets {
		if index >= len(wanted) {
			return fmt.Errorf("Chatwork message relation resolution contains a target not reached from displayed reply chains")
		}
		if target.Target != wanted[index] {
			return fmt.Errorf("Chatwork message relation targets do not preserve first-reference order")
		}
		if err := validateResultReference("message relation target", target.Target, ReferenceMessage, false); err != nil {
			return err
		}
		if _, duplicate := seen[target.Target]; duplicate {
			return fmt.Errorf("Chatwork message relation resolution contains a duplicate target")
		}
		seen[target.Target] = struct{}{}
		resolved := target.State == MessageRelationResolvedFromSource || target.State == MessageRelationResolvedByFetch
		switch target.State {
		case MessageRelationResolvedFromSource:
		case MessageRelationResolvedByFetch, MessageRelationNotFound, MessageRelationRestricted:
			attempts++
		case MessageRelationBudgetExhausted:
			if resolution.FetchAttempts != resolution.FetchLimit {
				return fmt.Errorf("Chatwork relation budget exhaustion requires every fetch slot to be consumed")
			}
		default:
			return fmt.Errorf("Chatwork message relation resolution state is invalid")
		}
		if resolved {
			if target.Message == nil {
				return fmt.Errorf("Chatwork resolved message relation target requires context")
			}
			if target.Message.Ref != target.Target || target.Message.Room != room {
				return fmt.Errorf("Chatwork resolved message relation context does not match its target and room")
			}
			if _, present := displayed[target.Message.Ref]; present {
				return fmt.Errorf("Chatwork supplemental relation context duplicates a displayed source message")
			}
			if err := validateResultMessage("message relation context", *target.Message); err != nil {
				return err
			}
			available[target.Message.Ref] = struct{}{}
			appendWanted(*target.Message)
		} else if target.Message != nil {
			return fmt.Errorf("Chatwork unresolved message relation target must not carry context")
		}
	}
	if len(wanted) != len(resolution.Targets) {
		return fmt.Errorf("Chatwork message relation resolution does not cover each unique reachable reply target")
	}
	if attempts != resolution.FetchAttempts {
		return fmt.Errorf("Chatwork message relation fetch attempt count does not match target outcomes")
	}
	checkReplyState := func(message Message) error {
		for _, reply := range message.Replies {
			if reply.Kind != "reply" || reply.ExternalID != room.Value {
				continue
			}
			_, resolved := available[reply.Target]
			if reply.Resolved != resolved {
				return fmt.Errorf("Chatwork reply state does not match relation resolution evidence")
			}
		}
		return nil
	}
	for _, message := range messages {
		if err := checkReplyState(message); err != nil {
			return err
		}
	}
	for _, target := range resolution.Targets {
		if target.Message != nil {
			if err := checkReplyState(*target.Message); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateMessageShowContext(context MessageShowContext, anchor Message, resolution *MessageRelationResolution, around *MessageShowAround) error {
	if context.Anchor != anchor.Ref {
		return fmt.Errorf("Chatwork exact-message context anchor does not match the displayed message")
	}
	if context.Children == nil || context.SourceSequences == nil {
		return fmt.Errorf("Chatwork exact-message reply children and provenance must be explicit")
	}
	if context.Coverage.Kind != "latest_window" && context.Coverage.Kind != "recent-window" {
		return fmt.Errorf("Chatwork exact-message context must come from a latest message window")
	}
	if context.Coverage.Limit < 1 || context.Coverage.Limit > MaxMessageSelectionCount {
		return fmt.Errorf("Chatwork exact-message context source limit is outside its declared bound")
	}
	if context.SourceCount < 0 || context.SourceCount > context.Coverage.Limit || len(context.Children) > context.SourceCount {
		return fmt.Errorf("Chatwork exact-message context source count is outside its bounded window")
	}
	if len(context.SourceSequences) != len(context.Children) {
		return fmt.Errorf("Chatwork exact-message child provenance does not match its children")
	}
	if context.Access != MessageAccessNone && context.Access != MessageAccessPartial && context.Access != MessageAccessAll {
		return fmt.Errorf("Chatwork exact-message context access limitation is invalid")
	}
	if context.Access == MessageAccessAll && context.SourceCount != 0 {
		return fmt.Errorf("Chatwork fully restricted exact-message context must not claim visible source messages")
	}
	if context.Access == MessageAccessPartial && context.SourceCount == 0 {
		return fmt.Errorf("Chatwork partially restricted exact-message context must retain a visible source message")
	}
	previousSequence := 0
	seen := make(map[Reference]struct{}, len(context.Children))
	available := make(map[Reference]struct{}, len(context.Children)+1)
	available[anchor.Ref] = struct{}{}
	for _, child := range context.Children {
		available[child.Ref] = struct{}{}
	}
	if around != nil {
		for _, message := range append(append([]Message(nil), around.Before...), around.After...) {
			available[message.Ref] = struct{}{}
		}
	}
	checkVisibleResolution := func(message Message) error {
		for _, reply := range message.Replies {
			if reply.Kind != "reply" || reply.ExternalID != anchor.Room.Value || !reply.Resolved {
				continue
			}
			if _, visible := available[reply.Target]; !visible {
				return fmt.Errorf("Chatwork exact-message context marks a hidden reply target as resolved")
			}
		}
		return nil
	}
	if resolution == nil {
		if err := checkVisibleResolution(anchor); err != nil {
			return err
		}
	}
	for index, child := range context.Children {
		sequence := context.SourceSequences[index]
		if sequence <= previousSequence || sequence > context.SourceCount {
			return fmt.Errorf("Chatwork exact-message child sequences must preserve provider order")
		}
		previousSequence = sequence
		if child.Ref == anchor.Ref || child.Room != anchor.Room {
			return fmt.Errorf("Chatwork exact-message reply child does not belong to the anchor room")
		}
		if _, duplicate := seen[child.Ref]; duplicate {
			return fmt.Errorf("Chatwork exact-message context contains a duplicate reply child")
		}
		seen[child.Ref] = struct{}{}
		if err := validateResultMessage(fmt.Sprintf("message reply child[%d]", index), child); err != nil {
			return err
		}
		direct := false
		for _, reply := range child.Replies {
			if reply.Kind == "reply" && reply.ExternalID == anchor.Room.Value && reply.Target == anchor.Ref && reply.Resolved {
				direct = true
				break
			}
		}
		if !direct {
			return fmt.Errorf("Chatwork exact-message context contains a message without a typed direct reply to its anchor")
		}
		if err := checkVisibleResolution(child); err != nil {
			return err
		}
	}
	return nil
}

func validateMessageShowAround(around MessageShowAround, anchor Message, replyContext *MessageShowContext) error {
	if around.Anchor != anchor.Ref {
		return fmt.Errorf("Chatwork exact-message around anchor does not match the displayed message")
	}
	if around.Requested < 0 || around.Requested > MaxMessageAroundCount {
		return fmt.Errorf("Chatwork exact-message around request is outside its declared bound")
	}
	if around.Before == nil || around.BeforeSequences == nil || around.After == nil || around.AfterSequences == nil {
		return fmt.Errorf("Chatwork exact-message around messages and positions must be explicit")
	}
	if around.Coverage.Kind != "latest_window" && around.Coverage.Kind != "recent-window" {
		return fmt.Errorf("Chatwork exact-message around source must be a latest message window")
	}
	if around.Coverage.Limit < 1 || around.Coverage.Limit > MaxMessageSelectionCount {
		return fmt.Errorf("Chatwork exact-message around source limit is outside its declared bound")
	}
	if around.SourceCount < 0 || around.SourceCount > around.Coverage.Limit || len(around.Before) > around.SourceCount || len(around.After) > around.SourceCount {
		return fmt.Errorf("Chatwork exact-message around source count is outside its bounded window")
	}
	if around.Access != MessageAccessNone && around.Access != MessageAccessPartial && around.Access != MessageAccessAll {
		return fmt.Errorf("Chatwork exact-message around access limitation is invalid")
	}
	if around.Access == MessageAccessAll && around.SourceCount != 0 {
		return fmt.Errorf("Chatwork fully restricted exact-message around source must not claim visible records")
	}
	if around.Access == MessageAccessPartial && around.SourceCount == 0 {
		return fmt.Errorf("Chatwork partially restricted exact-message around source must retain a visible record")
	}
	if around.ActualBefore != len(around.Before) || around.ActualAfter != len(around.After) ||
		around.ActualBefore > around.Requested || around.ActualAfter > around.Requested {
		return fmt.Errorf("Chatwork exact-message around counts do not match its bounded positions")
	}
	if len(around.BeforeSequences) != len(around.Before) || len(around.AfterSequences) != len(around.After) {
		return fmt.Errorf("Chatwork exact-message around positions do not match their messages")
	}

	switch around.AnchorState {
	case MessageAroundAnchorInWindow:
		if around.AnchorSourceSequence < 1 || around.AnchorSourceSequence > around.SourceCount {
			return fmt.Errorf("Chatwork in-window anchor position is outside the source")
		}
	case MessageAroundAnchorOutside:
		if around.Access != MessageAccessNone || around.AnchorSourceSequence != 0 || len(around.Before) != 0 || len(around.After) != 0 {
			return fmt.Errorf("Chatwork outside-window anchor requires an unrestricted source and no neighbors")
		}
	case MessageAroundAnchorUnknown:
		if around.Access == MessageAccessNone || around.AnchorSourceSequence != 0 || len(around.Before) != 0 || len(around.After) != 0 {
			return fmt.Errorf("Chatwork unknown anchor position requires restricted access and no neighbors")
		}
	default:
		return fmt.Errorf("Chatwork exact-message around anchor state is invalid")
	}

	available := map[Reference]struct{}{anchor.Ref: {}}
	if replyContext != nil {
		for _, child := range replyContext.Children {
			available[child.Ref] = struct{}{}
		}
	}
	seen := map[Reference]struct{}{anchor.Ref: {}}
	validateSide := func(side string, messages []Message, sequences []int, before bool) error {
		previous := 0
		for index, message := range messages {
			sequence := sequences[index]
			if sequence <= previous || sequence < 1 || sequence > around.SourceCount {
				return fmt.Errorf("Chatwork exact-message around %s positions must preserve provider order", side)
			}
			if around.AnchorState != MessageAroundAnchorInWindow || (before && sequence >= around.AnchorSourceSequence) || (!before && sequence <= around.AnchorSourceSequence) {
				return fmt.Errorf("Chatwork exact-message around %s position is on the wrong side of its anchor", side)
			}
			previous = sequence
			if message.Ref == anchor.Ref || message.Room != anchor.Room {
				return fmt.Errorf("Chatwork exact-message around record does not belong beside the anchor")
			}
			if _, duplicate := seen[message.Ref]; duplicate {
				return fmt.Errorf("Chatwork exact-message around contains a duplicate record")
			}
			seen[message.Ref] = struct{}{}
			available[message.Ref] = struct{}{}
			if err := validateResultMessage(fmt.Sprintf("message around %s[%d]", side, index), message); err != nil {
				return err
			}
		}
		return nil
	}
	if err := validateSide("before", around.Before, around.BeforeSequences, true); err != nil {
		return err
	}
	if err := validateSide("after", around.After, around.AfterSequences, false); err != nil {
		return err
	}
	for _, message := range append(append([]Message(nil), around.Before...), around.After...) {
		for _, reply := range message.Replies {
			if reply.Kind != "reply" || reply.ExternalID != anchor.Room.Value || !reply.Resolved {
				continue
			}
			if _, visible := available[reply.Target]; !visible {
				return fmt.Errorf("Chatwork exact-message around marks a hidden reply target as resolved")
			}
		}
	}
	return nil
}

func equalSequences(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func equalMessageFilters(left, right MessageFilter) bool {
	if left.Period != right.Period || left.Context != right.Context || left.StartIndex != right.StartIndex || left.Count != right.Count || len(left.Senders) != len(right.Senders) || len(left.Contains) != len(right.Contains) {
		return false
	}
	for index := range left.Senders {
		if left.Senders[index] != right.Senders[index] {
			return false
		}
	}
	for index := range left.Contains {
		if left.Contains[index] != right.Contains[index] {
			return false
		}
	}
	return true
}

func validateResultReference(field string, ref Reference, kind ReferenceKind, optional bool) error {
	if optional && ref == (Reference{}) {
		return nil
	}
	if ref.Kind != kind {
		return fmt.Errorf("Chatwork result %s reference kind is %s, want %s", field, ref.Kind, kind)
	}
	if err := ValidateReference(ref.Kind, ref.Value); err != nil {
		return fmt.Errorf("Chatwork result %s reference is invalid: %w", field, err)
	}
	return nil
}

func validateResultRoom(field string, room Room) error {
	return validateResultReference(field, room.Ref, ReferenceRoom, false)
}

func validateResultAccount(field string, account Account, optional bool) error {
	if err := validateResultReference(field, account.Ref, ReferenceAccount, optional); err != nil {
		return err
	}
	return validateResultReference(field+" room", account.Room, ReferenceRoom, true)
}

func validateResultMessage(field string, message Message) error {
	switch message.BodyPatternCandidate {
	case "", MessageBodyPatternTaskAdded, MessageBodyPatternTaskDone, MessageBodyPatternTaskReverted, MessageBodyPatternTaskEdited, MessageBodyPatternFileUploaded:
	default:
		return fmt.Errorf("Chatwork result %s body-pattern candidate is invalid", field)
	}
	if message.BodyPatternCandidate != "" && (message.BodySegments == nil || message.RelationState != MessageRelationsComplete || len(message.BodySegments.Removed) != 0 || len(message.BodySegments.Segments) != 1 || message.BodySegments.Segments[0].Kind != MessageBodyText || message.BodySegments.Segments[0].SourceStart != 0 || message.BodySegments.Segments[0].SourceEnd != len(message.Body) || message.BodySegments.Segments[0].Text != message.Body) {
		return fmt.Errorf("Chatwork result %s body-pattern candidate requires complete segmentation", field)
	}
	if message.CompletionEvidence != nil && (message.BodyPatternCandidate != MessageBodyPatternTaskDone || ValidateReference(ReferenceAccount, message.CompletionEvidence.AssigneeText) != nil) {
		return fmt.Errorf("Chatwork result %s completion evidence is invalid", field)
	}
	if err := validateResultReference(field, message.Ref, ReferenceMessage, false); err != nil {
		return err
	}
	if err := validateResultReference(field+" room", message.Room, ReferenceRoom, false); err != nil {
		return err
	}
	if err := validateResultAccount(field+" sender", message.Sender, false); err != nil {
		return err
	}
	if message.RelationState != MessageRelationsComplete && message.RelationState != MessageRelationsUnknown {
		return fmt.Errorf("Chatwork result %s relation state is invalid", field)
	}
	if message.RelationState == MessageRelationsUnknown &&
		(len(message.Recipients) != 0 || len(message.Replies) != 0 || len(message.Quotes) != 0 || message.QuoteMatches != nil || message.BodySegments != nil) {
		return fmt.Errorf("Chatwork result %s has partial facts for an unknown relation set", field)
	}
	for index, recipient := range message.Recipients {
		if err := validateResultReference(fmt.Sprintf("%s recipient[%d]", field, index), recipient, ReferenceAccount, false); err != nil {
			return err
		}
	}
	for index, reply := range message.Replies {
		if reply.Kind != "reply" {
			return fmt.Errorf("Chatwork result %s reply[%d] relation kind is %q, want %q", field, index, reply.Kind, "reply")
		}
		if err := validateResultReference(fmt.Sprintf("%s reply[%d] target", field, index), reply.Target, ReferenceMessage, !reply.Resolved); err != nil {
			return err
		}
	}
	for index, quote := range message.Quotes {
		if quote.Kind != "quote" {
			return fmt.Errorf("Chatwork result %s quote[%d] relation kind is %q, want %q", field, index, quote.Kind, "quote")
		}
		if quote.Resolved {
			return fmt.Errorf("Chatwork result %s quote[%d] cannot be resolved from quote metadata", field, index)
		}
		if err := validateResultReference(fmt.Sprintf("%s quote[%d] target", field, index), quote.Target, ReferenceAccount, true); err != nil {
			return err
		}
	}
	if message.BodySegments != nil {
		lastEnd, quoteIndex := 0, 0
		for _, segment := range message.BodySegments.Segments {
			if segment.SourceStart < lastEnd || segment.SourceEnd < segment.SourceStart || segment.SourceEnd > len(message.Body) || message.Body[segment.SourceStart:segment.SourceEnd] != segment.Text {
				return fmt.Errorf("Chatwork result %s body segment source span is invalid", field)
			}
			lastEnd = segment.SourceEnd
			switch segment.Kind {
			case MessageBodyText, MessageBodyCode:
				if segment.Quote != nil || segment.Text == "" {
					return fmt.Errorf("Chatwork result %s body segment metadata is invalid", field)
				}
			case MessageBodyQuote:
				if segment.Quote == nil || quoteIndex >= len(message.Quotes) || segment.Quote.Author != message.Quotes[quoteIndex].Target || segment.Quote.Timestamp != message.Quotes[quoteIndex].ExternalID {
					return fmt.Errorf("Chatwork result %s body quote does not match relation", field)
				}
				quoteIndex++
			default:
				return fmt.Errorf("Chatwork result %s body segment kind is invalid", field)
			}
		}
		spans := make([]MessageBodyRemovedSpan, 0, len(message.BodySegments.Segments)+len(message.BodySegments.Removed))
		for _, segment := range message.BodySegments.Segments {
			if segment.SourceStart != segment.SourceEnd {
				spans = append(spans, MessageBodyRemovedSpan{SourceStart: segment.SourceStart, SourceEnd: segment.SourceEnd})
			}
		}
		for _, removed := range message.BodySegments.Removed {
			if removed.SourceStart < 0 || removed.SourceEnd <= removed.SourceStart || removed.SourceEnd > len(message.Body) {
				return fmt.Errorf("Chatwork result %s removed body span is invalid", field)
			}
			spans = append(spans, removed)
		}
		sort.Slice(spans, func(i, j int) bool { return spans[i].SourceStart < spans[j].SourceStart })
		end := 0
		for _, span := range spans {
			if span.SourceStart != end {
				return fmt.Errorf("Chatwork result %s body spans do not cover the source", field)
			}
			end = span.SourceEnd
		}
		if end != len(message.Body) {
			return fmt.Errorf("Chatwork result %s body spans do not cover the source", field)
		}
		if quoteIndex != len(message.Quotes) {
			return fmt.Errorf("Chatwork result %s body quote count does not match relations", field)
		}
	}
	if message.QuoteMatches != nil {
		if len(message.QuoteMatches) != len(message.Quotes) {
			return fmt.Errorf("Chatwork result %s quote candidate count does not match its quote relations", field)
		}
		for index, match := range message.QuoteMatches {
			if err := validateMessageQuoteMatch(fmt.Sprintf("%s quote[%d]", field, index), message.Room, message.Quotes[index], match); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateMessageQuoteMatch(field string, room Reference, quote Relation, match MessageQuoteMatch) error {
	if quote.Kind != "quote" || quote.Resolved {
		return fmt.Errorf("Chatwork result %s is bound to a non-quote or resolved relation", field)
	}
	validCandidates := func(minimum int) error {
		if len(match.Candidates) < minimum {
			return fmt.Errorf("Chatwork result %s has too few source-window candidates", field)
		}
		for index, candidate := range match.Candidates {
			if err := validateResultReference(fmt.Sprintf("%s candidate[%d] message", field, index), candidate.MessageRef, ReferenceMessage, false); err != nil {
				return err
			}
			if err := validateResultReference(fmt.Sprintf("%s candidate[%d] room", field, index), candidate.Room, ReferenceRoom, false); err != nil {
				return err
			}
			if err := validateResultReference(fmt.Sprintf("%s candidate[%d] author", field, index), candidate.Author, ReferenceAccount, false); err != nil {
				return err
			}
			if candidate.Sequence < 0 || candidate.Sequence > MaxMessageSelectionCount || candidate.Scope != MessageQuoteCandidateSourceWindow || candidate.IdentityProven {
				return fmt.Errorf("Chatwork result %s candidate[%d] has invalid scope, sequence, or identity claim", field, index)
			}
			if quote.Target != candidate.Author || room != candidate.Room || candidate.SendTime < 0 ||
				quote.ExternalID == "" || quote.ExternalID != strconv.FormatInt(candidate.SendTime, 10) {
				return fmt.Errorf("Chatwork result %s candidate[%d] does not match exact same-room author and send-time evidence", field, index)
			}
			for earlier := 0; earlier < index; earlier++ {
				if match.Candidates[earlier].MessageRef == candidate.MessageRef {
					return fmt.Errorf("Chatwork result %s repeats a source-window candidate", field)
				}
			}
		}
		return nil
	}
	switch match.State {
	case MessageQuoteCandidateUniqueWindow:
		if err := validCandidates(1); err != nil {
			return err
		}
		if len(match.Candidates) != 1 {
			return fmt.Errorf("Chatwork result %s unique-window state must carry exactly one candidate", field)
		}
	case MessageQuoteCandidateAmbiguous:
		if err := validCandidates(2); err != nil {
			return err
		}
	case MessageQuoteCandidateNoMatch, MessageQuoteCandidateMissingTime, MessageQuoteCandidateUnknown:
		if len(match.Candidates) != 0 {
			return fmt.Errorf("Chatwork result %s unresolved state must not carry quote candidates", field)
		}
	default:
		return fmt.Errorf("Chatwork result %s quote candidate state is missing or invalid", field)
	}
	if quote.ExternalID == "" && match.State != MessageQuoteCandidateMissingTime {
		return fmt.Errorf("Chatwork result %s must mark a quote without timestamp as missing time", field)
	}
	if quote.ExternalID != "" && match.State == MessageQuoteCandidateMissingTime {
		return fmt.Errorf("Chatwork result %s marks a timestamped quote as missing time", field)
	}
	if match.State == MessageQuoteCandidateNoMatch && quote.ExternalID == "" {
		return fmt.Errorf("Chatwork result %s marks a quote without timestamp as no-match", field)
	}
	return nil
}

func validateResultWorkTask(field string, task WorkTask, accountOptional bool) error {
	if err := validateResultReference(field, task.Ref, ReferenceTask, false); err != nil {
		return err
	}
	if err := validateResultRoom(field+" room", task.Room); err != nil {
		return err
	}
	if err := validateResultAccount(field+" account", task.Account, accountOptional); err != nil {
		return err
	}
	if err := validateResultAccount(field+" assigned by", task.AssignedBy, false); err != nil {
		return err
	}
	return validateResultReference(field+" message", task.Message, ReferenceMessage, false)
}

func validateResultFile(field string, file File) error {
	if err := validateResultReference(field, file.Ref, ReferenceFile, false); err != nil {
		return err
	}
	if err := validateResultReference(field+" room", file.Room, ReferenceRoom, false); err != nil {
		return err
	}
	if err := validateResultAccount(field+" account", file.Account, false); err != nil {
		return err
	}
	return validateResultReference(field+" message", file.Message, ReferenceMessage, true)
}

func validateResultContactRequest(field string, request ContactRequest) error {
	if err := validateResultReference(field, request.Ref, ReferenceRequest, false); err != nil {
		return err
	}
	return validateResultAccount(field+" account", request.Account, false)
}
