package urn

import "testing"

// Pins for the lower-case-only scheme gate (urn-lib-go#54) that the shared
// corpus does not carry: what stays accepted, and exactly which characters count
// as leading white space. The refusals themselves are corpus rows shared with
// urn-lib-js#74.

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

// The characters the gate trims before looking for a scheme are those of
// JavaScript's \s, so urn-lib-js and this library refuse the same spellings.
func TestSchemeGateTrimsWhatJavaScriptTrims(t *testing.T) {
	const upper = "AMA:node:acme.com:specs:loc"
	for name, lead := range map[string]string{
		"space": " ", "tab": "\t", "nbsp": "\u00a0", "line separator": "\u2028", "ideographic space": "\u3000", "bom": "\ufeff",
	} {
		if !refusesNonLowerScheme(lead + upper) {
			t.Errorf("%s then an upper-case scheme must be refused", name)
		}
	}
	// Not white space in JavaScript, so the text is a bare path there and here.
	for name, lead := range map[string]string{"nel": "\u0085", "mongolian vowel separator": "\u180e", "zero width space": "\u200b"} {
		if refusesNonLowerScheme(lead + upper) {
			t.Errorf("%s is not white space for the gate; it must not be trimmed", name)
		}
	}
	// A lower-case scheme after leading white space is not refused by this gate.
	if refusesNonLowerScheme(" ama:node:acme.com:specs:loc") {
		t.Error("a lower-case scheme after white space must not be refused by the case gate")
	}
}
