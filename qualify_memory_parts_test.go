package urn

import "testing"

// Go-only pins for SplitMemoryUrn (urn-lib-go#51); the behaviour itself is the
// shared corpus's splitMemoryUrn rows.

// Empty is [], never nil, so it marshals as [] and not null.
func TestSplitMemoryUrnEmptySlicesAreNotNil(t *testing.T) {
	p, err := SplitMemoryUrn("ama:mem:acme.com:specs")
	if err != nil {
		t.Fatal(err)
	}
	if p.Container == nil || p.Trailing == nil || p.Marker != "" || p.Value != "" {
		t.Errorf("%+v", p)
	}
	if q, _ := SplitMemoryUrn("ama:mem:mm.org:app1:system"); q.Trailing == nil || q.Value != "" || q.Marker != "system" {
		t.Errorf("%+v", q)
	}
}
