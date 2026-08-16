package main

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"slices"
	"strings"
)

//go:embed roms
var romFS embed.FS

const (
	romDir = "roms"
	romExt = ".ch8"
)

var errROMNotFound = errors.New("no such ROM")

func embeddedROMs() []string {
	var roms []string

	// The error is discarded because the only thing being walked is the
	// embedded FS, which cannot fail at runtime; the walk function itself
	// never returns an error.
	_ = fs.WalkDir(romFS, romDir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.EqualFold(path.Ext(p), romExt) {
			return nil
		}
		rel, err := filepathRel(p)
		if err != nil {
			return nil
		}
		// This interpreter only supports the original 64x32 display mode.
		if strings.HasPrefix(rel, "hires/") {
			return nil
		}
		roms = append(roms, rel)
		return nil
	})

	slices.Sort(roms)

	return roms
}

func filepathRel(p string) (string, error) {
	rel, ok := strings.CutPrefix(p, romDir+"/")
	if !ok {
		return "", fmt.Errorf("%q is not under %s/", p, romDir)
	}
	return rel, nil
}

// romData resolves a ROM name to its contents. A path to a real file on disk
// wins, so a local ROM can always be run regardless of what is embedded.
// Otherwise the name is matched against the embedded collection, first exactly
// and then as a case insensitive substring, so "pong" finds
// "games/Pong [Paul Vervalin, 1990].ch8" without the caller typing all of it.
//
// The returned string is the name the ROM was resolved to, for display.
func romData(name string) ([]byte, string, error) {
	// Any failure here means "not a file on disk", and the embedded collection
	// gets its turn. Testing specifically for fs.ErrNotExist would be wrong in
	// a browser: wasm_exec.js stubs out the filesystem so every open fails
	// with ENOSYS, which would otherwise turn every lookup into an error. The
	// read error is kept so it can be reported if nothing matches either.
	data, readErr := os.ReadFile(name)
	if readErr == nil {
		return data, path.Base(name), nil
	}

	all := embeddedROMs()

	// An exact match wins even when the name is also a substring of other
	// ROMs: "Puzzle" should start games/Puzzle.ch8 rather than complain that
	// it could also mean "15 Puzzle [Roger Ivie].ch8". Both the full relative
	// path and the bare file name count, each with or without the extension.
	for _, rom := range all {
		for _, candidate := range []string{rom, path.Base(rom)} {
			if strings.EqualFold(candidate, name) || strings.EqualFold(strings.TrimSuffix(candidate, romExt), name) {
				return readEmbedded(rom)
			}
		}
	}

	var matches []string
	for _, rom := range all {
		if strings.Contains(strings.ToLower(rom), strings.ToLower(name)) {
			matches = append(matches, rom)
		}
	}

	switch len(matches) {
	case 0:
		// Only now is the disk read worth mentioning: it is the reason the
		// name could not be resolved as a path, and it may well be something
		// more interesting than "no such file".
		if !errors.Is(readErr, fs.ErrNotExist) {
			return nil, "", fmt.Errorf("%w: %q (%v)", errROMNotFound, name, readErr)
		}
		return nil, "", fmt.Errorf("%w: %q, and no such file on disk", errROMNotFound, name)
	case 1:
		return readEmbedded(matches[0])
	default:
		return nil, "", fmt.Errorf("%q is ambiguous, it matches:\n%s", name, indentList(matches))
	}
}

func readEmbedded(rel string) ([]byte, string, error) {
	data, err := romFS.ReadFile(path.Join(romDir, rel))
	if err != nil {
		return nil, "", fmt.Errorf("reading embedded ROM %q: %w", rel, err)
	}
	return data, rel, nil
}

func romList() string {
	var b strings.Builder

	group := ""
	for _, rom := range embeddedROMs() {
		if dir := path.Dir(rom); dir != group {
			group = dir
			fmt.Fprintf(&b, "\n%s:\n", group)
		}
		fmt.Fprintf(&b, "  %s\n", strings.TrimSuffix(path.Base(rom), romExt))
	}

	return b.String()
}

func indentList(names []string) string {
	const max = 10

	var b strings.Builder
	for i, name := range names {
		if i == max {
			fmt.Fprintf(&b, "  ... and %d more\n", len(names)-max)
			break
		}
		fmt.Fprintf(&b, "  %s\n", name)
	}

	return strings.TrimRight(b.String(), "\n")
}
