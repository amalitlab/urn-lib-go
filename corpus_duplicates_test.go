package urn

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// urn-lib-go#49 (item 3, with urn-lib-js#69): no two corpus cases call the same function with the same arguments. A repeat
// runs twice and proves nothing the first did not; the rename once left three (validateOrgSlug "HRN", hasSchemePrefix
// "hrn:node:...", normalizeScheme "hrn:memory:..."). The corpus file is shared byte for byte with urn-lib-js, which runs the
// same check, so a duplicate cannot enter through either language.
func TestCorpusHasNoDuplicateCases(t *testing.T) {
	data, err := os.ReadFile("fixtures/corpus.json")
	if err != nil {
		t.Fatal(err)
	}
	var corpus struct {
		Cases []struct {
			Fn string            `json:"fn"`
			In []json.RawMessage `json:"in"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &corpus); err != nil {
		t.Fatal(err)
	}
	seen := map[string]int{}
	for i, c := range corpus.Cases {
		args := make([]string, len(c.In))
		for j, a := range c.In {
			args[j] = string(a)
		}
		k := c.Fn + " [" + strings.Join(args, ",") + "]"
		if first, ok := seen[k]; ok {
			t.Errorf("case %d repeats case %d: %s", i, first, strings.TrimSpace(k))
			continue
		}
		seen[k] = i
	}
}
