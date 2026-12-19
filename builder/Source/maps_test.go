//go:build !player

package main

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func suggestedMaps(t *testing.T) tree {
	root, e := filepath.Abs("../MapPacks")
	check(e)
	rows := mapCatalog(root)
	var ids []string
	for _, r := range rows {
		if r.Tier == 0 {
			ids = append(ids, r.ID)
		}
	}
	if len(ids) != 10 {
		t.Fatal("Expected ten maps")
	}
	return selectedMaps(root, ids)
}
func TestCustomMaps(t *testing.T) {
	maps := suggestedMaps(t)
	require(len(maps) == 11 && len(mapTitles(maps)) == 10, "Missing map files")
	require(bytes.Equal(withMaps([]byte("stub"), nil), []byte("stub")), "Empty selection changed output")
	pkg := withMaps([]byte("stub"), maps)
	core, p := splitMaps(pkg)
	require(string(core) == "stub" && digest(maps) == digest(p), "Packaging changed files")
	pkg[7] ^= 1
	mustFail(t, func() { splitMaps(pkg) })
	delete(maps, sixHelper)
	mustFail(t, func() { validateMaps(maps) })
}
func TestMapSelection(t *testing.T) {
	root := t.TempDir()
	maps := suggestedMaps(t)
	path := filepath.Join(root, "Land.Civ5Map")
	check(os.WriteFile(path, maps["CrazyHouse.Civ5Map"], 0644))
	one := mapCatalog(root)
	chosen := []string{one[0].ID}
	require(len(selectedMaps(root, chosen)) == 1, "Single selection")
	check(os.WriteFile(path, maps["WaterWheel.Civ5Map"], 0644))
	mustFail(t, func() { selectedMaps(root, chosen) })
	save(filepath.Join(root, "Extra.zip"), mapZip(tree{"Land.Civ5Map": maps["WaterWheel.Civ5Map"]}))
	rows := mapCatalog(root)
	mustFail(t, func() { selectedMaps(root, []string{rows[0].ID, rows[1].ID}) })
}
func TestMapRejections(t *testing.T) {
	maps := suggestedMaps(t)
	for _, k := range []string{"../Bad.Civ5Map", "/Bad.Civ5Map", "file.exe", "Other.lua", "bad:one.Civ5Map", "bad\\a.Civ5Map"} {
		mustFail(t, func() { mapFile(k, maps["CrazyHouse.Civ5Map"]) })
	}
	mustFail(t, func() { mapFile(sixScript, []byte("changed")) })
	mustFail(t, func() { mapFile("invalid.Civ5Map", make([]byte, 120)) })
	mustFail(t, func() {
		validateMaps(tree{"A.Civ5Map": maps["CrazyHouse.Civ5Map"], "a.civ5map": maps["CrazyHouse.Civ5Map"]})
	})
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	f, e := w.Create("../foo.Civ5Map")
	check(e)
	_, e = f.Write(maps["WaterWheel.Civ5Map"])
	check(e)
	check(w.Close())
	mustFail(t, func() { readMaps(b.Bytes(), true) })
}
func TestMapRelease(t *testing.T) {
	p := os.Getenv("CIV5_REFERENCE")
	if p == "" {
		t.Skip("Needs original ZIP")
	}
	maps := suggestedMaps(t)
	ref := get(p, 32<<20)
	out := t.TempDir()
	dir := publishMaps(out, player, ref, &inputs{}, nil, "", maps)
	exe := get(filepath.Join(dir, "Civ5-Pack-Setup.exe"), 160<<20)
	core, extra := splitMaps(exe)
	require(bytes.Equal(embedded(core), ref) && compare(unpack(embedded(core), original)).Identical, "DLC content changed")
	require(digest(extra) == digest(maps) && digest(readMaps(get(filepath.Join(dir, "Admin", "Maps.zip"), 32<<20), false)) == digest(maps), "Map files changed")
	if dest := os.Getenv("CIV5_MAP_TEST_OUTPUT"); dest != "" {
		check(os.WriteFile(dest, exe, 0644))
	}
}

func TestCustomMapsHundred(t *testing.T) {
	root, e := filepath.Abs("../MapPacks")
	check(e)
	rows := mapCatalog(root)
	if len(rows) != 100 {
		t.Fatal(len(rows))
	}
	var ids []string
	for i, r := range rows {
		if i < 10 && r.Tier != 0 || i >= 10 && r.Tier != 1 {
			t.Fatal(r.Title)
		}
		ids = append(ids, r.ID)
		if len(mapTitles(selectedMaps(root, []string{r.ID}))) != 1 {
			t.Fatal(r.Title)
		}
	}
	all := selectedMaps(root, ids)
	core, extras := splitMaps(withMaps([]byte("test"), all))
	if string(core) != "test" || len(mapCodes(extras)) != 100 || digest(extras) != digest(all) {
		t.Fatal("map mismatch")
	}
}
