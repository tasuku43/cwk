package chatwork

import (
	"errors"
	"strings"
)

const messageLinkPrefix = "https://www.chatwork.com/#!rid"
const MaxMessageLinkBytes = len(messageLinkPrefix) + 32 + 1 + 32

// MessageLinkReferences are syntactically extracted, not remotely verified.
type MessageLinkReferences struct {
	Room    Reference
	Message Reference
}

// ParseMessageLink accepts only the exact reviewed provider link form.
func ParseMessageLink(link string) (MessageLinkReferences, error) {
	invalid := errors.New("invalid message link")
	if len(link) > MaxMessageLinkBytes || !strings.HasPrefix(link, messageLinkPrefix) {
		return MessageLinkReferences{}, invalid
	}
	roomPart, messagePart, found := strings.Cut(strings.TrimPrefix(link, messageLinkPrefix), "-")
	if !found || strings.Contains(messagePart, "-") {
		return MessageLinkReferences{}, invalid
	}
	room, err := NewReference(ReferenceRoom, roomPart)
	if err != nil {
		return MessageLinkReferences{}, invalid
	}
	message, err := NewReference(ReferenceMessage, messagePart)
	if err != nil {
		return MessageLinkReferences{}, invalid
	}
	return MessageLinkReferences{Room: room, Message: message}, nil
}

// FormatMessageLink forms the reviewed link without checking membership or access.
func FormatMessageLink(refs MessageLinkReferences) (string, error) {
	if refs.Room.Kind != ReferenceRoom || refs.Message.Kind != ReferenceMessage ||
		ValidateReference(ReferenceRoom, refs.Room.Value) != nil || ValidateReference(ReferenceMessage, refs.Message.Value) != nil {
		return "", errors.New("invalid message link references")
	}
	return messageLinkPrefix + refs.Room.Value + "-" + refs.Message.Value, nil
}
