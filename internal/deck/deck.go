// Package deck stores the user's Packs in their config directory and
// assembles the Deck from them. The shipped Packs are embedded in the
// binary and copied into the config directory, where the user owns them.
package deck

import (
	"embed"
	"fmt"
	"strings"

	"github.com/chfourie/vimcards/internal/core"
)

//go:embed packs/*.yaml
var shippedPacks embed.FS

const basePackName = "vim"

func shippedYAML(name string) ([]byte, bool) {
	data, err := shippedPacks.ReadFile("packs/" + name + packFileExt)
	return data, err == nil
}

func layerOf(packName string) core.Layer {
	if packName == basePackName {
		return core.LayerBase
	}
	if _, shipped := shippedYAML(packName); shipped {
		return core.LayerShipped
	}
	return core.LayerOwn
}

// ShippedNames lists the Packs vimcards ships, by name.
func ShippedNames() []string {
	entries, _ := shippedPacks.ReadDir("packs")
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, strings.TrimSuffix(e.Name(), packFileExt))
	}
	return names
}

// Shipped returns the embedded version of the shipped Pack called name.
func Shipped(name string) (core.Pack, error) {
	data, ok := shippedYAML(name)
	if !ok {
		return core.Pack{}, fmt.Errorf("vimcards ships no Pack named %q", name)
	}
	return core.ParsePack(name, layerOf(name), data)
}
