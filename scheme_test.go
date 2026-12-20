package urn

import "testing"

func TestSchemeAcceptanceAndEmission(t *testing.T) {
	for _, in := range []string{"ama:mem:acme.com:specs", "hrn:mem:acme.com:specs", "urn:mem:acme.com:specs"} {
		if !HasSchemePrefix(in) {
			t.Errorf("HasSchemePrefix(%q) = false", in)
		}
		if got := NormalizeScheme(in); got != "ama:mem:acme.com:specs" {
			t.Errorf("NormalizeScheme(%q) = %q", in, got)
		}
		p, err := ParseUrnV2(in)
		if err != nil {
			t.Fatalf("ParseUrnV2(%q): %v", in, err)
		}
		if p.Scheme != CanonicalScheme {
			t.Errorf("ParseUrnV2(%q).Scheme = %q, want %q", in, p.Scheme, CanonicalScheme)
		}
	}
	if NormalizeScheme("acme.com::specs") != "acme.com::specs" {
		t.Error("a bare URN must pass through")
	}
}

func TestReservedRootsIncludeSchemeWords(t *testing.T) {
	for _, root := range []string{"ama", "hrn", "urn", "AMA", "HRN"} {
		if err := validatePrincipalRoot(root); err == nil {
			t.Errorf("validatePrincipalRoot(%q) accepted a reserved root", root)
		}
	}
}
