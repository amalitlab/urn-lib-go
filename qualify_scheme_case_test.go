package urn

import "testing"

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
