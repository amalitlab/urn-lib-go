package urn

import (
	"errors"
	"testing"
)

// Pins for the lower-case-only scheme gate (urn-lib-go#54) that the shared
// corpus does not carry: what stays accepted, and that nothing in front of a
// scheme gets it past the gate. The refusals themselves are corpus rows shared
// with urn-lib-js#74 and #76.

func TestSchemeGateLeavesLowerCaseAndBarePathsAlone(t *testing.T) {
	// Each of these is judged by the shape rules as before the gate existed.
	accepted := []struct{ in, typ string }{
		{"ama:node:acme.com:specs:loc", "node"},
		{"hrn:node:acme.com:specs:loc", "node"},
		{"urn:node:acme.com:specs:loc", "node"},
		{"acme.com::specs::loc", "node"},
	}
	for _, c := range accepted {
		if err := AssertFullyQualifiedUrn(c.in, c.typ); err != nil {
			t.Errorf("%q: want accepted, got %v", c.in, err)
		}
	}
	// A bare path that only starts like a scheme word is not a scheme.
	for _, in := range []string{"amazon:node:acme.com:specs:loc", "urnfoo:node:acme.com:specs:loc", "hrnx:node:acme.com:specs:loc"} {
		if refusesNonLowerScheme(in) {
			t.Errorf("%q: a scheme-like word that is not a scheme must not be refused by the case gate", in)
		}
	}
}

func TestSchemeGateRefusesEveryCaseSpelling(t *testing.T) {
	for _, in := range []string{"aMA:node:a.com:m:l", "amA:node:a.com:m:l", "hRn:node:a.com:m:l", "uRN:node:a.com:m:l", "AMA:node:a.com:m:l"} {
		if err := AssertFullyQualifiedUrn(in, "node"); err == nil {
			t.Errorf("%q: want refused", in)
		}
	}
}

// Since urn-lib-go#56 the gate trims nothing: whatever stands before the scheme,
// white space in JavaScript's sense or not, is refused by the first-character
// test, so a lower-case scheme after it is refused too.
func TestGateRefusesAnythingBeforeAScheme(t *testing.T) {
	leads := map[string]string{
		"space": " ", "tab": "\t", "nbsp": "\u00a0", "line separator": "\u2028", "ideographic space": "\u3000", "bom": "\ufeff",
		"nel": "\u0085", "mongolian vowel separator": "\u180e", "zero width space": "\u200b",
	}
	for name, lead := range leads {
		for _, urn := range []string{"AMA:node:acme.com:specs:loc", "ama:node:acme.com:specs:loc"} {
			if err := AssertFullyQualifiedUrn(lead+urn, "node"); err == nil {
				t.Errorf("%s then %q must be refused", name, urn)
			}
		}
	}
}

// urn-lib-go#59 (BLIND F1 of #57): startsAllowed answers for the first rune by
// its first BYTE, so the inputs that tell a byte test from a rune or letter
// test are pinned: an empty string (no first byte), a lone continuation byte
// (a first byte that is not a rune start) and a first rune of four bytes that
// unicode.IsLetter counts (U+1D400, MATHEMATICAL BOLD CAPITAL A). A mutant that
// decodes the first rune and asks unicode.IsLetter or IsDigit accepts the last
// one; one that indexes input[0] without the empty test panics on the first.
// Every one is refused with no ParseCause, by the gate and by both decomposers.
func TestGateRefusesAFirstRuneThatIsNotAnAsciiLetterDigitOrAt(t *testing.T) {
	cases := []struct{ name, in string }{
		{"empty string", ""},
		{"lone continuation byte", "\x80node:acme.com:specs:loc"},
		{"lone continuation byte then a scheme", "\x80ama:node:acme.com:specs:loc"},
		{"four-byte letter then a scheme", "\U0001D400ama:node:acme.com:specs:loc"},
		{"four-byte letter then a bare path", "\U0001D400cme.com::specs::loc"},
		{"two-byte letter then a bare path", "\u00e9cme.com::specs::loc"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			checks := map[string]error{
				"AssertFullyQualifiedUrn": AssertFullyQualifiedUrn(c.in, "node"),
			}
			_, checks["SplitNodeUrn"] = SplitNodeUrn(c.in)
			_, checks["SplitEdgeUrn"] = SplitEdgeUrn(c.in)
			for fn, err := range checks {
				var nq *NotQualifiedError
				if !errors.As(err, &nq) {
					t.Errorf("%s(%q): want a *NotQualifiedError, got %v", fn, c.in, err)
					continue
				}
				if nq.ParseCause != nil {
					t.Errorf("%s(%q): want no ParseCause, got %v", fn, c.in, nq.ParseCause)
				}
			}
		})
	}
}
