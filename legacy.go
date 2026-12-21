package urn

import "regexp"

// Legacy (pre-spec-021) URN format/parse/validate surface. Ported verbatim from
// amalit-server src/lib/urn.ts. New code should prefer the canonical parser (a
// later increment); these exist for callers that predate it.

// LegacyParsedURN is the result of ParseUrnInput. JSON tags match the corpus.
type LegacyParsedURN struct {
	Type  string `json:"type"`
	Value string `json:"value"`
}

// `mem` is the grammar-v2 type word for a memory (v1 `memory` -> v2 `mem`, the
// #697 emission flip). Accepted on input so a v2-emitted ama:mem:... reference
// round-trips; `memory` stays accepted forever (#239). The `mem` alias is
// canonicalized to `memory` on parse so every `type == "memory"` consumer works.
var legacyURNRe = regexp.MustCompile(`^(?:ama|hrn|urn):(org|memory|mem|agent|app|node|edge|user):(.+)$`)
var locRe = regexp.MustCompile(`^loc:(.+)$`)

// ParseUrnInput strips the ama:/urn:<type>: or loc: prefix and returns the type
// and bare value. The v2 `mem` type word is normalized to `memory`. Unprefixed
// inputs are returned as type "unknown".
func ParseUrnInput(input string) LegacyParsedURN {
	if m := legacyURNRe.FindStringSubmatch(input); m != nil {
		t := m[1]
		if t == "mem" {
			t = "memory"
		}
		return LegacyParsedURN{Type: t, Value: m[2]}
	}
	if m := locRe.FindStringSubmatch(input); m != nil {
		return LegacyParsedURN{Type: "loc", Value: m[1]}
	}
	return LegacyParsedURN{Type: "unknown", Value: input}
}

// FormatUrn formats a bare value as a typed canonical URN string.
func FormatUrn(typ, value string) string {
	return CanonicalScheme + ":" + typ + ":" + value
}

// ValidateUrnType returns nil if the parsed type matches expected (with the
// unknown-always-ok and loc-where-node-expected exceptions), otherwise a pointer
// to the mismatch message. A *string (nil = ok) mirrors the JS `string | null`.
func ValidateUrnType(parsed LegacyParsedURN, expected string) *string {
	if parsed.Type == "unknown" {
		return nil
	}
	if parsed.Type == expected {
		return nil
	}
	if parsed.Type == "loc" && expected == "node" {
		return nil
	}
	msg := "Expected " + expected + " URN (" + refusalSpelling(expected) + "...), got " + refusalSpelling(parsed.Type) + "..."
	return &msg
}

// refusalSpelling is the prefix a refusal names a type by (#66): what a caller
// should write. The parsed type stays "memory", but the emitted scheme word is
// "mem", and a loc is written "loc:", since no ama:loc: URN exists.
func refusalSpelling(typ string) string {
	switch typ {
	case "loc":
		return "loc:"
	case "memory":
		typ = "mem"
	}
	return CanonicalScheme + ":" + typ + ":"
}
