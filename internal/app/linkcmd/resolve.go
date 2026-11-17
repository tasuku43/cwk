// Package linkcmd interprets locally supplied message links without I/O.
package linkcmd

import (
	"context"

	"github.com/tasuku43/cwk/internal/domain/chatwork"
)

// Resolve returns syntactic references without checking a remote target.
func Resolve(ctx context.Context, link string) (chatwork.MessageLinkReferences, error) {
	if err := ctx.Err(); err != nil {
		return chatwork.MessageLinkReferences{}, err
	}
	return chatwork.ParseMessageLink(link)
}

// Format builds the reviewed link locally without checking the remote target.
func Format(ctx context.Context, refs chatwork.MessageLinkReferences) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	return chatwork.FormatMessageLink(refs)
}
