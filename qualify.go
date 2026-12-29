package urn

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// API-boundary URN qualification (spec 022). Ported verbatim from amalit-server
// src/lib/urn.ts. AssertFullyQualifiedUrn / SplitNodeUrn return a
// *NotQualifiedError (distinct from *ParseError) — the boundary gate.

var minHierarchySegments = map[string]int{
	"org": 1, "memory": 2, "agent": 2, "app": 2, "node": 3, "edge": 3, "user": 1,
	// secret: the v1 `::` form is <root>::<name> (2); the #679 app/memory arm
	// is refused by the parser (cor:urn:010:01 r81).
	"secret": 2,
}

// Hints name the v2 grammar the platform emits (cor:urn:010:01); a node or edge example keeps its typed prefix because a
// bare v2 node URN is ambiguous. org and user have no hierarchy and carry no v1 note. urn-lib-js carries the same text.
var minSegmentsHint = map[string]string{
	"org":    `1 hierarchy segment (e.g., "acme.com")`,
	"memory": `2 hierarchy segments (org:memory, e.g., "ama:mem:acme.com:mmdata")`,
	"agent":  `2 hierarchy segments (org:agent-slug, e.g., "ama:agent:acme.com:coding-agent")`,
	"app":    `2 hierarchy segments (org:app-slug, e.g., "ama:app:acme.com:dev-app")`,
	"node":   `3 hierarchy segments (org:memory:loc, e.g., "ama:node:acme.com:mmdata:review:sort-imports")`,
	"edge":   `3 hierarchy segments (org:memory:loc, e.g., "ama:edge:acme.com:mmdata:intro:next")`,
	"user":   `1 hierarchy segment (the handle, e.g., "holger")`,
	"secret": `2 hierarchy segments (owner root:name, e.g., "ama:secret:acme.com:stripe-key"); an App secret is spelled ama:secret:<root>:app:<app-slug>:<name>`,
}

// v1StillAccepted is said after every hint that is not for org or user, so the v2 example does not read as a refusal of v1 input.
const v1StillAccepted = " The v1 double-colon form is still accepted on input."

var nodeRoleAliases = map[string]bool{
	"abstract": true, "partial": true, "parent": true, "plan": true, "prompt": true,
	"record": true, "task": true, "review": true, "chat": true, "chat-message": true,
	"config": true, "conversation": true, "event": true, "goal": true, "stage": true,
	"condition": true, "data": true,
}

// NotQualifiedError is returned when a non-ID-shaped input fails URN
// qualification. Code() returns the stable cross-language contract handle.
type NotQualifiedError struct {
	OffendingValue string
	ExpectedType   string
	// ParseCause is the parse refusal behind this error, when there is one:
	// today only the federation refusal (urn-lib-go#16), so a caller can tell
	// "names another server" from a qualification gap. Reached with errors.As
	// through Unwrap, or read directly.
	ParseCause *ParseError
}

// Unwrap exposes ParseCause to errors.Is / errors.As.
func (e *NotQualifiedError) Unwrap() error {
	if e.ParseCause == nil {
		return nil
	}
	return e.ParseCause
}

// Code is the stable contract handle (mirrors urn-lib-js UrnNotQualifiedError.code).
func (e *NotQualifiedError) Code() string { return "URN_NOT_QUALIFIED" }

func (e *NotQualifiedError) Error() string {
	// A federated `<urn>@<instance>` keeps the gate's framing and says what it
	// is (urn-lib-js#53).
	if e.ParseCause != nil && e.ParseCause.Reason == ReasonFederationNotSupported {
		return fmt.Sprintf("URN %q is not fully qualified: %s", e.OffendingValue, e.ParseCause.Error())
	}
	fixHint := `Use the canonical form "ama:<type>:<root>[:<segment>...]", for example "ama:mem:acme.com:mmdata" — the owner root is mandatory at the API boundary.` + v1StillAccepted
	if e.ExpectedType != "" {
		fixHint = fmt.Sprintf("Expected a %s URN with at least %s.", e.ExpectedType, minSegmentsHint[e.ExpectedType])
		if e.ExpectedType != "org" && e.ExpectedType != "user" {
			fixHint += v1StillAccepted
		}
	}
	return fmt.Sprintf("URN %q is not fully qualified. %s", e.OffendingValue, fixHint)
}

// parserFederationCause returns the ReasonFederationNotSupported refusal ParseUrn
// gives input, or nil (and any error from ParseUrn that is not a *ParseError,
// which is a defect). A bare input (no ama:/urn: prefix, which this gate
// accepts) is judged as the expected type: `<root>::<mem>::<loc>@other.example`
// for a node is `ama:node:<root>::<mem>::<loc>@other.example`.
// A flat bare memory takes the v2 type word `mem`, the only one ParseUrn reads
// flat (#37).
func parserFederationCause(input, expectedType string) (*ParseError, error) {
	if !strings.Contains(input, "@") {
		return nil, nil
	}
	candidate := input
	if !HasSchemePrefix(input) {
		typeWord := expectedType
		if expectedType == "memory" && !strings.Contains(input, "::") {
			typeWord = "mem"
		}
		candidate = CanonicalScheme + ":" + typeWord + ":" + input
	}
	_, err := ParseUrn(candidate)
	if err == nil {
		return nil, nil
	}
	var pe *ParseError
	if !errors.As(err, &pe) {
		return nil, err // a defect, not a refusal: propagate it
	}
	if pe.Reason != ReasonFederationNotSupported {
		return nil, nil
	}
	if candidate == input {
		return pe, nil
	}
	return &ParseError{Input: input, Reason: pe.Reason, OffendingSegment: pe.OffendingSegment}, nil
}

// An `@` straight after the type word is the `@<handle>` owner sigil, not a
// suffix (nor is a leading one).
var beforeSigilRe = regexp.MustCompile(`^(?:ama|hrn|urn):[a-z][a-z0-9-]*:$`)

// suffixStart is the index of the `@` of a trailing `@<instance>` suffix, or -1.
func suffixStart(input string) int {
	at := strings.LastIndexByte(input, '@')
	if at <= 0 || !instanceRe.MatchString(input[at+1:]) || beforeSigilRe.MatchString(input[:at]) {
		return -1
	}
	return at
}

// suffixFederationRefusal refuses `<urn>@<instance>` by the gate's own
// acceptance of the text before the last `@` (#41): ParseUrn refuses some
// spellings the gate accepts, so its verdict alone let them pass as local. The
// grammar allows one suffix, so a text that itself ends in one is refused
// outright, with no federation cause. It returns nil when the shape rules are
// left to answer.
func suffixFederationRefusal(input, expectedType string) *NotQualifiedError {
	at := suffixStart(input)
	if at == -1 {
		return nil
	}
	refusal := &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	core := input[:at]
	if suffixStart(core) != -1 {
		return refusal
	}
	if assertQualifiedShape(core, expectedType) != nil {
		return nil
	}
	refusal.ParseCause = &ParseError{Input: input, Reason: ReasonFederationNotSupported, OffendingSegment: input[at:]}
	return refusal
}

var qualPrefixRe = regexp.MustCompile(`^(?:ama|hrn|urn):([a-z][a-z0-9-]*):(.+)$`)
var qualPrefixStripRe = regexp.MustCompile(`^(?:ama|hrn|urn):[a-z][a-z0-9-]*:(.+)$`)
var tripleColonRe = regexp.MustCompile(`:{3,}`)

// schemeAnyCaseRe finds a scheme word in any case. It only finds a scheme to
// refuse; it qualifies nothing.
var schemeAnyCaseRe = regexp.MustCompile(`(?i)^(?:ama|hrn|urn):`)

// ownerSigilRe finds the `@<handle>` owner sigil where a root stands: at the
// start of bare input, or right after a type prefix.
var ownerSigilRe = regexp.MustCompile(`^(?:(?:ama|hrn|urn):[a-z][a-z0-9-]*:)?@`)

// refusesOwnerSigil reports an `@` owner sigil that is not followed by an ASCII
// letter or digit, what a handle begins with (cor:urn:010:01; urn-lib-go#58).
func refusesOwnerSigil(input string) bool {
	sigil := ownerSigilRe.FindString(input)
	return sigil != "" && !startsAlnum(input[len(sigil):])
}

// bareSchemeWordOwnerRe finds a bare input that begins `@ama:`, `@hrn:` or `@urn:`: the scheme word, whole, in any case,
// as the owner (urn-lib-go#58 item 2, the twin of urn-lib-js#81). Bare input only: after a type prefix
// (`ama:node:@ama:notes:x`) it is unchanged, and `@amanda:` is not this word. The word list is the one of schemeAnyCaseRe,
// anchored after the `@`; keep the two in step.
var bareSchemeWordOwnerRe = regexp.MustCompile(`(?i)^@(?:ama|hrn|urn):`)

// startsAlnum reports that input starts with an ASCII letter or digit. The set
// is ASCII, so the first byte answers for the first rune.
func startsAlnum(input string) bool {
	if input == "" {
		return false
	}
	c := input[0]
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

// startsAllowed reports that input starts with what a scheme, a root or the
// legacy `@<handle>` owner may start with (cor:urn:010:01).
func startsAllowed(input string) bool {
	return startsAlnum(input) || (input != "" && input[0] == '@')
}

// refusesNonLowerScheme reports an `ama`, `hrn` or `urn` scheme that is not
// written in lower case (urn-lib-go#54).
func refusesNonLowerScheme(input string) bool {
	return schemeAnyCaseRe.MatchString(input) && !HasSchemePrefix(input)
}

// isTrailingWhiteSpace reports a character a URN may not END with (urn-lib-go#63, the twin of urn-lib-js#80). The list is
// written out, not `\s`: Go's `\s` is ASCII only and JavaScript's misses U+0085, so a shorthand would make the two
// libraries differ. It names the characters the census in urn-lib-js#80 counted (the issue's comments): tab, newline, U+000B, form feed, carriage return, space,
// U+0085, U+00A0, U+1680, U+2000 to U+200A, U+2028, U+2029, U+202F, U+205F, U+3000 and U+FEFF. It is NOT "must end in a
// letter or digit": stored locs can end in other characters, and a trailing U+200B is not covered by this rule (it is
// accepted, not endorsed: cor:urn:010:01 has a name end in a letter or digit; nobody has counted stored locs that do not).
func isTrailingWhiteSpace(r rune) bool {
	switch {
	case r == '\t', r == '\n', r == '\u000B', r == '\f', r == '\r', r == ' ',
		r == '\u0085', r == '\u00A0', r == '\u1680',
		r >= '\u2000' && r <= '\u200A',
		r == '\u2028', r == '\u2029', r == '\u202F', r == '\u205F', r == '\u3000', r == '\uFEFF':
		return true
	}
	return false
}

// refusesTrailingWhiteSpace reports a white space character at the very end of input. It judges the input AS GIVEN:
// `foo #data` is not trailing (the decomposers strip the fragment and name the text before it `foo `), and neither is
// white space before an `@<instance>`.
func refusesTrailingWhiteSpace(input string) bool {
	r, size := utf8.DecodeLastRuneInString(input)
	return size > 0 && r != utf8.RuneError && isTrailingWhiteSpace(r)
}

// AssertFullyQualifiedUrn rejects inputs that lack the fully-qualified shape for
// expectedType. Checks SHAPE, not full canonical grammar.
//
// A white space character at the very end of the input is refused for every expected type (urn-lib-go#63), with no
// ParseCause and before the federation check, like the start-of-input rules below.
func AssertFullyQualifiedUrn(input, expectedType string) error {
	if refusesTrailingWhiteSpace(input) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}
	return assertQualifiedBeforeEnd(input, expectedType)
}

// assertQualifiedBeforeEnd is every rule of AssertFullyQualifiedUrn except the end-of-input one. The decomposers call it on
// the text before a `#<fragment>`, whose last character is not the end of the input they were given.
func assertQualifiedBeforeEnd(input, expectedType string) error {
	// Anything else in front (white space, an invisible character, punctuation)
	// is refused, never read as part of the memory (urn-lib-go#56). A test of the
	// first character, not a white-space list: a list misses characters and
	// unicode.IsSpace differs from JavaScript's \s. Like the scheme rule below
	// it comes before the federation check, so there is no ParseCause.
	if !startsAllowed(input) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	// A scheme not written in lower case (`AMA:`, `Hrn:`) is refused, never read
	// as a bare path (urn-lib-go#54): the shape rules below would take `AMA:node` for the
	// memory. `ama`, `hrn` and `urn` are reserved roots in any case, so no bare
	// path is lost, and ParseUrn refuses these too. It comes before the
	// federation check, so `AMA:...@other.example` is refused for the scheme,
	// with no ParseCause. Do not fold this into qualPrefixRe with (?i): that
	// would accept them.
	if refusesNonLowerScheme(input) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	// After the `@` sigil comes the handle: a space, an invisible character or a
	// second `@` there was read as part of it (urn-lib-go#58). No ParseCause, and
	// before the federation check, like the two rules above.
	if refusesOwnerSigil(input) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	// A bare `@ama:`, `@hrn:` or `@urn:` (urn-lib-go#58 item 2): the scheme word is not a handle. No ParseCause, and before the
	// federation check, like the rules above.
	if bareSchemeWordOwnerRe.MatchString(input) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	// `<urn>@<instance>` (#16): the shape check below never looks at the atom
	// charset, so on its own it would pass a federated URN as local (and the
	// decomposers would report `loc@other.example` as the loc). Refuse it here,
	// with the federation refusal as ParseCause, before any shape rule.
	cause, err := parserFederationCause(input, expectedType)
	if err != nil {
		return err
	}
	if cause != nil {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType, ParseCause: cause}
	}
	if refusal := suffixFederationRefusal(input, expectedType); refusal != nil {
		return refusal
	}
	return assertQualifiedShape(input, expectedType)
}

// assertQualifiedShape holds the shape rules alone, with no federation check.
func assertQualifiedShape(input, expectedType string) error {
	path := input
	prefixType := ""
	if m := qualPrefixRe.FindStringSubmatch(input); m != nil {
		prefixType = m[1]
		path = m[2]
	} else if HasSchemePrefix(input) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	if prefixType == "loc" {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	if prefixType != "" && prefixType != expectedType {
		isNodeRoleAlias := expectedType == "node" && nodeRoleAliases[prefixType]
		// The grammar-v2 `mem` type word aliases `memory` at the boundary (#697
		// emission flip), so a v2-emitted ama:mem:root:slug qualifies as a memory.
		isMemoryAlias := expectedType == "memory" && prefixType == "mem"
		if !isNodeRoleAlias && !isMemoryAlias {
			return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
		}
	}

	if tripleColonRe.MatchString(path) {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}

	var segments []string
	if strings.Contains(path, "::") {
		segments = strings.Split(path, "::")
	} else {
		segments = strings.Split(path, ":")
	}
	for _, s := range segments {
		if s == "" {
			return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
		}
	}
	if len(segments) < minHierarchySegments[expectedType] {
		return &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}
	return nil
}

// NodeLikeURNParts is the result of SplitNodeUrn / SplitEdgeUrn (node and edge
// share one shape). JSON tags match the corpus.
//
// Loc is GRAMMAR-NORMALIZED: both ama:node:acme.com::specs::cor:urn and
// ama:node:acme.com:specs:cor:urn yield "cor:urn", so a caller never has to
// know which grammar it was handed. That is the reason to prefer these
// decomposers over ParsedURN.PathSegments, which is a RAW split whose shape
// follows the input grammar (urn-lib-js#12).
type NodeLikeURNParts struct {
	// MemoryURN is the bare <org>:<memorySlug>, or the full path for a
	// multi-segment memory (<org>:<app>:<agent>:<role>).
	MemoryURN string `json:"memoryUrn"`
	Loc       string `json:"loc"`
	// Fragment is set only when the input carried a #<fragment> suffix (v2
	// #data). Omitted otherwise so existing corpus cases keep matching.
	Fragment string `json:"fragment,omitempty"`
}

// splitNodeLikeUrn is shared by SplitNodeUrn and SplitEdgeUrn — node and edge
// have the same <root>::<mem>::<loc...> shape, and an edge loc is an opaque
// terminal (never re-split into source:target).
func splitNodeLikeUrn(input, expectedType string) (NodeLikeURNParts, error) {
	// Strip an optional trailing #<fragment> FIRST (urn-lib-js#13). v2 spells
	// node-data as a #data fragment of its parent, and the decomposition below
	// is purely positional — left in place the fragment would ride along into
	// the terminal atom and produce Loc "cor:urn#data", which is not a loc: no
	// memory contains it, # is outside the atom charset, and a caller using it
	// as a lookup key gets a silent miss. The v1 spelling of the same resource
	// (ama:data:<root>::<mem>::<loc>) yields a clean loc, so folding the
	// fragment in would make one resource decompose two different ways.
	fragment := ""
	urn := input
	if i := strings.Index(input, "#"); i != -1 {
		fragment = input[i+1:]
		urn = input[:i]
		// Validate the fragment against the SAME rules ParseUrnV2 enforces, before
		// stripping it. Otherwise these decomposers — self-validating by contract —
		// would be more permissive than ParseUrn for the same input, silently
		// accepting #bogus (not a registered fragment word) or a fragment on an
		// edge (only node/apprun may parent one) and handing back a clean loc.
		if !v2Fragments[fragment] || !v2FragmentParentTypes[expectedType] {
			return NodeLikeURNParts{}, &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
		}
	}

	// The end of the input as given, not of the text before a `#<fragment>` (urn-lib-go#63): `foo #data` is not trailing white space.
	if refusesTrailingWhiteSpace(input) {
		return NodeLikeURNParts{}, &NotQualifiedError{OffendingValue: input, ExpectedType: expectedType}
	}
	if err := assertQualifiedBeforeEnd(urn, expectedType); err != nil {
		return NodeLikeURNParts{}, err
	}
	path := urn
	if m := qualPrefixStripRe.FindStringSubmatch(urn); m != nil {
		path = m[1]
	}

	// v1 hierarchy (`::`) vs flat v2 (single `:`) — and the two grammars put the
	// memory/loc boundary in DIFFERENT places, so they can't share one rule:
	//
	//   v1: the TERMINAL `::` segment is the opaque loc and everything before it
	//       is the memory path, which may be multi-segment
	//       (<org>::<app>::<agent>::<role>::<loc> — in the parser only the final
	//       segment is unbounded). Slicing a fixed two segments here silently
	//       moved most of a multi-segment memory into the loc.
	//   v2: ama:<type>:<root>:<mem>:<loc...> — the memory is exactly ONE atom
	//       after the root, and everything past it is the loc.
	//
	// Both still normalize to the same Loc for the common 3-part case, which is
	// the whole point of preferring these over PathSegments.
	if strings.Contains(path, "::") {
		parts := strings.Split(path, "::")
		return NodeLikeURNParts{
			MemoryURN: strings.Join(parts[:len(parts)-1], ":"),
			Loc:       parts[len(parts)-1],
			Fragment:  fragment,
		}, nil
	}
	atoms := strings.Split(path, ":")
	return NodeLikeURNParts{
		MemoryURN: atoms[0] + ":" + atoms[1],
		Loc:       strings.Join(atoms[2:], ":"),
		Fragment:  fragment,
	}, nil
}

// SplitNodeUrn splits a fully-qualified node URN into its memory URN and loc.
// Self-validating (AssertFullyQualifiedUrn(input, "node")). A #data fragment is
// reported separately rather than folded into Loc (urn-lib-js#13).
func SplitNodeUrn(input string) (NodeLikeURNParts, error) {
	return splitNodeLikeUrn(input, "node")
}

// memoryMarkerTakesValue is the five registry role markers SplitMemoryUrn reads,
// and whether each takes a value (urn-lib-js#12). `anon` is a reserved prefix but
// not one of the five: it reads as ordinary path.
var memoryMarkerTakesValue = map[string]bool{
	"priv": true, "app-user": true, "group-mem": true, "system": false, "app-mem": false,
}

// MemoryURNParts is the decomposition of a memory URN. Grammar-normalized: the
// v1 `::` spelling and its flat v2 spelling return the same parts
// (cor:urn:010:04).
type MemoryURNParts struct {
	// MemoryURN is the bare memory URN, flat and colon-joined: <root>:<atom>...
	MemoryURN string `json:"memoryUrn"`
	// Container holds the atoms before the role marker; every atom of the path
	// when there is no marker.
	Container []string `json:"container"`
	// Marker is one of priv, app-user, group-mem, system, app-mem. Omitted when
	// the path has none.
	Marker string `json:"marker,omitempty"`
	// Value is the marker's value: the id of priv and app-user, the slug of
	// group-mem. Omitted for system, app-mem and when there is no marker.
	Value string `json:"value,omitempty"`
	// Trailing holds the atoms after the marker and its value; empty (never nil)
	// when there are none.
	Trailing []string `json:"trailing"`
}

// SplitMemoryUrn splits a fully-qualified memory URN into its container path,
// role marker and the marker's value (urn-lib-js#12, urn-lib-go#51).
// Self-validating (AssertFullyQualifiedUrn(input, "memory")), and a `#`
// fragment is refused.
//
// v1 spells a valued marker as ONE `::` segment with an internal `:`
// (mm.org::app1::ag1::app-user:sb) and v2 spells every atom separately, so
// ParsedURN.PathSegments differs between the two. Here both are flattened to
// atoms first. The marker is the first atom after the root that is one of the
// five registry markers (a slug cannot be a marker word, so no container atom
// is mistaken for one). priv, app-user and group-mem take the next atom as their
// value; system and app-mem take none. A valued marker with nothing after it is
// still a marker, with no Value (never refused). An atom that is not one of the
// five is ordinary path, never an error (memory URNs are variable-length,
// cor:urn:010:04), so a misspelt marker reads as path and `anon` does too.
func SplitMemoryUrn(input string) (MemoryURNParts, error) {
	// A memory has no fragment and `#` is outside the atom charset, so
	// `priv:u1#data` would otherwise ride into the value. ParseUrn refuses it
	// too (fragment-unsupported). The refusal here is the qualification error
	// with NO ParseCause, as the node and edge decomposers give a fragment they
	// do not accept.
	if strings.Contains(input, "#") {
		return MemoryURNParts{}, &NotQualifiedError{OffendingValue: input, ExpectedType: "memory"}
	}
	if err := AssertFullyQualifiedUrn(input, "memory"); err != nil {
		return MemoryURNParts{}, err
	}
	path := input
	if m := qualPrefixStripRe.FindStringSubmatch(input); m != nil {
		path = m[1]
	}
	atoms := strings.Split(strings.ReplaceAll(path, "::", ":"), ":")

	out := MemoryURNParts{MemoryURN: strings.Join(atoms, ":"), Container: atoms, Trailing: []string{}}
	at := -1
	for i := 1; i < len(atoms); i++ {
		if _, ok := memoryMarkerTakesValue[atoms[i]]; ok {
			at = i
			break
		}
	}
	if at == -1 {
		return out, nil
	}
	out.Container = atoms[:at]
	out.Marker = atoms[at]
	next := at + 1
	if memoryMarkerTakesValue[out.Marker] && next < len(atoms) {
		out.Value = atoms[next]
		next++
	}
	out.Trailing = atoms[next:]
	return out, nil
}

// SplitEdgeUrn splits a fully-qualified edge URN into its memory URN and loc
// (urn-lib-js#12). Same shape as SplitNodeUrn — the edge loc is an OPAQUE
// terminal and is never re-split into source:target.
func SplitEdgeUrn(input string) (NodeLikeURNParts, error) {
	return splitNodeLikeUrn(input, "edge")
}
