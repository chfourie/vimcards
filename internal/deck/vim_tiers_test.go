package deck

import (
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/chfourie/vimcards/internal/core"
)

// ParsePack defaults an absent tier to useful, so whether the Pack file
// states a Tier can only be seen in the raw YAML.
func TestEveryShippedVimCardStatesItsTier(t *testing.T) {
	data, ok := shippedYAML("vim")
	if !ok {
		t.Fatal("vimcards ships no vim Pack")
	}
	var raw struct {
		Cards []map[string]any `yaml:"cards"`
	}
	if err := yaml.Unmarshal(data, &raw); err != nil {
		t.Fatalf("vim Pack is not valid YAML: %v", err)
	}
	for _, card := range raw.Cards {
		if _, stated := card["tier"]; !stated {
			t.Errorf("vim card %v %q has no explicit tier", card["mode"], card["keys"])
		}
	}
}

func TestShippedVimPackHasACuratedEssentialSet(t *testing.T) {
	const minEssential, maxEssential = 60, 80
	essentialByCategory := map[string]int{}
	essential := 0
	for _, c := range shippedVimCards(t) {
		if c.Tier != core.TierEssential {
			continue
		}
		essential++
		for _, cat := range c.Categories {
			essentialByCategory[cat]++
		}
	}

	if essential < minEssential || essential > maxEssential {
		t.Errorf("vim Pack has %d essential cards, want %d to %d", essential, minEssential, maxEssential)
	}
	for _, cat := range []string{
		"motions",
		"editing",
		"insert mode",
		"text objects",
		"operators & counts",
		"visual mode",
		"search & replace",
		"windows/panes",
		"buffers & files",
	} {
		if essentialByCategory[cat] == 0 {
			t.Errorf("working-day category %q has no essential card", cat)
		}
	}
}
