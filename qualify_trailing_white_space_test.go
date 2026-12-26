package urn

import (
	"strings"
	"testing"
)

// urn-lib-go#63: the characters a URN may not END with, written out here a second time (independent of qualify.go) so a
// change to either list shows. The shared corpus pins the rows; this pins the exact set character by character.
var trailingRefused = []rune{
	'\t', '\n', '\u000B', '\f', '\r', ' ', '\u0085', '\u00A0', '\u1680',
	'\u2000', '\u2001', '\u2002', '\u2003', '\u2004', '\u2005', '\u2006', '\u2007', '\u2008', '\u2009', '\u200A',
	'\u2028', '\u2029', '\u202F', '\u205F', '\u3000', '\uFEFF',
}

// Neighbours of the list that are NOT white space for this rule: a zero-width space, the Mongolian vowel separator, the
// other side of each range, a control character that is not in the list.
var trailingAccepted = []rune{'\u200B', '\u180E', '\u0084', '\u0086', '\u00A1', '\u167F', '\u1681', '\u200C', '\u2027', '\u202E', '\u2030', '\u205E', '\u2060', '\u2FFF', '\u3001', '\uFEFE', '\u001F', '\u0001', '-', '.', '_', 'a'}

func TestTrailingWhiteSpaceListIsExact(t *testing.T) {
	for _, r := range trailingRefused {
		if !refusesTrailingWhiteSpace("a" + string(r)) {
			t.Errorf("U+%04X at the end must be refused", r)
		}
	}
	for _, r := range trailingAccepted {
		if refusesTrailingWhiteSpace("a" + string(r)) {
			t.Errorf("U+%04X at the end must not be refused", r)
		}
	}
	// Only the LAST character: the same character earlier, or inside, is not this rule's.
	for _, r := range trailingRefused {
		if refusesTrailingWhiteSpace(string(r) + "a") {
			t.Errorf("U+%04X at the start is not a trailing character", r)
		}
	}
	for _, in := range []string{"", "a"} {
		if refusesTrailingWhiteSpace(in) {
			t.Errorf("%q has no trailing white space", in)
		}
	}
	// A broken UTF-8 tail is no character from the list.
	if refusesTrailingWhiteSpace("a\xe2\x80") {
		t.Error("a truncated multi-byte tail is not white space")
	}
}

// Every expected type, every gate entry point, refuses a trailing space with a NotQualifiedError that carries no cause.
func TestTrailingWhiteSpaceRefusedOnEveryTypeWithNoCause(t *testing.T) {
	for _, expected := range []string{"node", "edge", "memory", "org", "user", "agent", "app", "secret"} {
		err := AssertFullyQualifiedUrn("ama:"+expected+":acme.com:specs:foo ", expected)
		nq, ok := err.(*NotQualifiedError)
		if !ok {
			t.Fatalf("%s: want *NotQualifiedError, got %v", expected, err)
		}
		if nq.ParseCause != nil {
			t.Errorf("%s: no ParseCause for this refusal, got %v", expected, nq.ParseCause)
		}
		if nq.OffendingValue != "ama:"+expected+":acme.com:specs:foo " || nq.ExpectedType != expected {
			t.Errorf("%s: %+v", expected, nq)
		}
	}
	if _, err := SplitNodeUrn("ama:node:acme.com:specs:foo\u00a0"); err == nil {
		t.Error("SplitNodeUrn must refuse a trailing U+00A0")
	}
	if _, err := SplitEdgeUrn("ama:edge:acme.com:specs:foo\n"); err == nil {
		t.Error("SplitEdgeUrn must refuse a trailing newline")
	}
	if _, err := SplitMemoryUrn("ama:mem:acme.com:specs\t"); err == nil {
		t.Error("SplitMemoryUrn must refuse a trailing tab")
	}
}

// The refusal comes before the federation check, so a federated input ending in white space has no ParseCause either.
func TestTrailingWhiteSpaceBeatsTheFederationCheck(t *testing.T) {
	err := AssertFullyQualifiedUrn("ama:node:acme.com:specs:foo@other.example ", "node")
	nq, ok := err.(*NotQualifiedError)
	if !ok || nq.ParseCause != nil {
		t.Fatalf("want a NotQualifiedError with no cause, got %#v", err)
	}
}

// The fragment is stripped by the decomposers, but the end of the input is judged as given.
func TestTrailingWhiteSpaceJudgesTheInputAsGiven(t *testing.T) {
	if p, err := SplitNodeUrn("ama:node:acme.com:specs:foo #data"); err != nil || p.Fragment != "data" || !strings.HasSuffix(p.Loc, "foo ") {
		t.Errorf("white space before a fragment is not trailing: %+v %v", p, err)
	}
	if _, err := SplitNodeUrn("ama:node:acme.com:specs:foo#data "); err == nil {
		t.Error("white space after the fragment is trailing and must be refused")
	}
}
