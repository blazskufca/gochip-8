package main

import (
	"strings"
	"testing"
)

func TestEmbeddedROMsExcludeUnsupportedHiresPrograms(t *testing.T) {
	t.Parallel()

	for _, rom := range embeddedROMs() {
		if strings.HasPrefix(rom, "hires/") {
			t.Errorf("embeddedROMs() includes unsupported ROM %q", rom)
		}
	}
}
