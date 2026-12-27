package urn

import (
	"errors"
	"testing"
)

// The root word `server` is reserved for the platform's own root
// (cor:urn:010:01, Holger 2026-11-10 R3): registration validators refuse it
// case-insensitively, as a root only (urn-lib-go#21).
func TestReservedServerRoot(t *testing.T) {
	validators := map[string]func(string) error{
		"ValidateOrgSlug":    ValidateOrgSlug,
		"ValidateUserHandle": ValidateUserHandle,
	}
	for name, v := range validators {
		for _, in := range []string{"server", "SERVER", "Server", "sErVeR"} {
			err := v(in)
			var pe *ParseError
			if !errors.As(err, &pe) || pe.Reason != ReasonReservedWordSlug {
				t.Errorf("%s(%q): want reserved-word-slug, got %v", name, in, err)
			}
		}
	}
}

// Root-only: `server` stays legal as a resource slug, and near-misses stay legal roots.
func TestServerNotReservedOutsideRoot(t *testing.T) {
	if err := ValidateUserSlug("server"); err != nil {
		t.Errorf("ValidateUserSlug(server) must stay accepted (root-only reservation): %v", err)
	}
	for _, in := range []string{"servers", "myserver", "server-1"} {
		if err := ValidateOrgSlug(in); err != nil {
			t.Errorf("ValidateOrgSlug(%q) refused: %v", in, err)
		}
	}
}

// The root prefix `tmp-` is not takeable (QAHQ = a, cor:urn:010:01, urn-lib-go#69): a root whose lower-cased form starts with
// it is refused with reserved-word-slug, tested before the shape check, so a bare `tmp-` and `TMP-x` do not answer
// invalid-charset or slug-not-lowercase. Roots only; the shared corpus pins the same rows (v42).
func TestTmpPrefixRootRefused(t *testing.T) {
	validators := map[string]func(string) error{
		"ValidateOrgSlug":    ValidateOrgSlug,
		"ValidateUserHandle": ValidateUserHandle,
	}
	for name, v := range validators {
		for _, in := range []string{"tmp-x", "TMP-x", "Tmp-X", "tmp-", "TMP-", "tmp-ab-cd", "tmp-x.com"} {
			err := v(in)
			var pe *ParseError
			if !errors.As(err, &pe) || pe.Reason != ReasonReservedWordSlug || pe.OffendingSegment != in {
				t.Errorf("%s(%q): want reserved-word-slug naming the input, got %v", name, in, err)
			}
		}
		for _, in := range []string{"tmpx", "tm-p-x", "x-tmp-y"} {
			if err := v(in); err != nil {
				t.Errorf("%s(%q) refused: %v", name, in, err)
			}
		}
	}
}

// Root-only: the resource-slug validator keeps accepting `tmp-x`, and a URN whose root is `tmp-ab-cd` still qualifies.
func TestTmpPrefixNotReservedOutsideRoot(t *testing.T) {
	for _, in := range []string{"tmp-x", "tmp-ab-cd"} {
		if err := ValidateUserSlug(in); err != nil {
			t.Errorf("ValidateUserSlug(%q) must stay accepted: %v", in, err)
		}
	}
	if err := AssertFullyQualifiedUrn("ama:node:tmp-ab-cd:mem:loc", "node"); err != nil {
		t.Errorf("a tmp- root still qualifies: %v", err)
	}
}
