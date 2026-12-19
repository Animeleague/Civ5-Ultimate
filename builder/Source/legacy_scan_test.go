//go:build !player

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyPackScan(t *testing.T) {
	g := game(t)
	current := mockPack(g)
	old := tree{descriptor: pkg(), "Mods/old.lua": {1}}
	writeTree(pathInGame(g), current)
	base := filepath.Join(g, "Assets", "Maps")
	check(os.MkdirAll(filepath.Join(base, "Nested"), 0755))
	save(filepath.Join(base, "keep.Civ5Map"), []byte("map"))
	paths := []string{filepath.Join(base, pack), filepath.Join(base, "Nested", pack)}
	for _, p := range paths {
		writeTree(p, old)
	}
	copies := extraPacks(g)
	require(len(copies) == 2 && copies["Assets/Maps/MP_MODSPACK"] == digest(old), "Missed legacy copies")
	mustFail(t, func() { deployReviewed(g, current, profile, false, true, nil, map[string]string{}) })
	mustFail(t, func() { withCopies(g, t.TempDir(), copies, false, func() { panic("rollback") }) })
	for _, p := range paths {
		require(digest(readTree(p)) == digest(old), "Failed rollback")
	}
	deployReviewed(g, current, profile, false, true, nil, copies)
	validateInstalled(g, current)
	require(len(extraPacks(g)) == 0 && exists(filepath.Join(base, "keep.Civ5Map")), "Incorrect archive")
	deploy(g, nil, "", true, true)
	for _, p := range paths {
		require(digest(readTree(p)) == digest(old), "Lost legacy pack on restore")
	}
}

func TestLegacyPackBoundaries(t *testing.T) {
	for _, key := range []string{"Assets/../MP_MODSPACK", "Assets/DLC/MP_MODSPACK", "Assets/DLC/Expansion2/MP_MODSPACK", "Assets/Maps", "Assets//MP_MODSPACK", "Assets/Maps/Other"} {
		mustFail(t, func() { copyLocation(key) })
	}
	g := game(t)
	root := filepath.Join(g, "Assets", "Maps", pack)
	check(os.MkdirAll(filepath.Dir(root), 0755))
	writeTree(root, tree{descriptor: []byte("<Civ5Package/>")})
	mustFail(t, func() { extraPacks(g) })
	require(exists(root), "Moved unknown pack")
}

func TestLegacyScanInGeneratedPlayers(t *testing.T) {
	g := game(t)
	archive := makezip(mockPack(g))
	mustFail(t, func() { publish(t.TempDir(), []byte("old player"), archive, &inputs{}, nil) })
	for _, withMaps := range []bool{false, true} {
		var maps tree
		if withMaps {
			maps = suggestedMaps(t)
		}
		for _, off := range []bool{false, true} {
			dir := publishMaps(t.TempDir(), player, archive, &inputs{loggingOff: off}, nil, "Custom pack", maps)
			delivery, assets := splitMaps(get(filepath.Join(dir, "Civ5-Pack-Setup.exe"), 160<<20))
			require(bytes.HasPrefix(delivery, player), "Missing rebuilt installer")
			require(bytes.Contains(player, []byte("Extra packs changed. Check the folder again.")), "Missing pack recheck")
			require(digest(assets) == digest(maps) && testPreset(delivery, archive) != off, "Incorrect player options")
		}
	}
}

func TestLegacyMapsArchive(t *testing.T) {
	ref := os.Getenv("CIV5_REFERENCE")
	if ref == "" {
		t.Skip("Set CIV5_REFERENCE to the original eight-mod ZIP")
	}
	g := game(t)
	current := mockPack(g)
	writeTree(pathInGame(g), current)
	old := unpack(get(ref, 24<<20), original)
	legacy := filepath.Join(g, "Assets", "Maps", pack)
	check(os.MkdirAll(filepath.Dir(legacy), 0755))
	writeTree(legacy, old)
	copies := extraPacks(g)
	require(len(old) == 798 && copies["Assets/Maps/MP_MODSPACK"] == digest(old), "Original pack not identified")
	deployReviewed(g, current, profile, false, true, nil, copies)
	validateInstalled(g, current)
	require(!exists(legacy) && len(extraPacks(g)) == 0, "Original copy still in Assets")
	deploy(g, nil, "", true, true)
	require(digest(readTree(legacy)) == digest(old), "Original pack not restored intact")
	validateInstalled(g, current)
}
