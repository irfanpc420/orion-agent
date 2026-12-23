package tools

// A single tab can be the starting point of a navigation. With several
// tabs we need a unique origin match. Snapshot has no approved origin
// and must not select an unrelated page by enumeration order.

import (
	"errors"
	"strings"

	"github.com/irfan/orion/internal/browserargs"
)

var errAmbiguousTab = errors.New("cannot identify one browser tab safely, leave a single matching tab open before continuing")

// tabContext875 is one BiDi browsing context from getTree.
type tabContext875 struct {
	Context string `json:"context"`
	URL     string `json:"url"`
}

// approvedOrigin875 is the origin this action was already
// approved for, or "" when it carries none (snapshot).
func approvedOrigin875(a browserargs.Args) string {
	if a.ExpectOrigin != "" {
		return a.ExpectOrigin
	}
	if a.Action == "navigate" {
		if origin, err := browserargs.OriginOf(strings.TrimSpace(a.URL)); err == nil {
			return origin
		}
	}
	return ""
}

// An empty result means that the caller must stop before any action.
func chooseTab875(contexts []tabContext875, wantOrigin string) tabContext875 {
	if len(contexts) == 1 {
		return contexts[0]
	}
	if wantOrigin == "" {
		return tabContext875{}
	}
	match, matches := -1, 0
	for i, c := range contexts {
		if origin, err := browserargs.OriginOf(c.URL); err == nil && origin == wantOrigin {
			match, matches = i, matches+1
		}
	}
	if matches == 1 {
		return contexts[match]
	}
	return tabContext875{}
}
