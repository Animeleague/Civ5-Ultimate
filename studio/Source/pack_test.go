//go:build !player

package main

import (
	"bytes"
	"os"
	"path/filepath"

	"strings"
	"testing"
)

const mockXML = "<GameData>\r\n<!-- Leave this alone -->\r\n<Eras><Row><Type>ERA_ANCIENT</Type><StartingDefenseUnits>1</StartingDefenseUnits></Row><Row><Type>ERA_NEXT</Type><StartingDefenseUnits>3</StartingDefenseUnits></Row></Eras></GameData>\r\n"

func mustFail(t *testing.T, f func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected refusal")
		}
	}()
	f()
}
func game(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	check(os.MkdirAll(filepath.Join(dir, "Assets", "DLC", "Expansion2"), 0755))
	save(filepath.Join(dir, "CivilizationV.exe"), nil)
	base := filepath.Join(dir, "Assets", "Gameplay", "XML", "GameInfo")
	check(os.MkdirAll(base, 0755))
	save(filepath.Join(base, "CIV5Eras.xml"), []byte("base game must never be used"))
	folder := filepath.Join(dir, "Assets", "DLC", "Expansion2", "Gameplay", "XML", "GameInfo")
	check(os.MkdirAll(folder, 0755))
	save(filepath.Join(folder, "CIV5Eras.xml"), []byte(mockXML))
	for _, n := range []string{"Expansion1", "Expansion2"} {
		folder := filepath.Join(dir, "Assets", "DLC", strings.TrimSuffix(n, "1"))
		directory(folder)
		save(filepath.Join(folder, n+".Civ5Pkg"), []byte("<Civ5Package/>"))
		save(filepath.Join(folder, "CvGameCore_"+n+".dll"), []byte("MZmock"))
	}
	return validGame(dir)
}
func TestCompileRestore(t *testing.T) {
	g := game(t)
	a := mockPack(g)
	b := mockPack(g)
	if !bytes.Equal(makezip(a), makezip(b)) {
		t.Fatal("ZIP differs")
	}
	exe := combine([]byte("fake stub"), makezip(a))
	if digest(unpack(embedded(exe), profile)) != digest(a) {
		t.Fatal("wrong content")
	}
	exe[11] ^= 1
	mustFail(t, func() { embedded(exe) })
	old := tree{descriptor: pkg(), "Mods/my previous mod": {2, 3, 4}, "Override/empty.xml": {}}
	active := pathInGame(g)
	writeTree(active, old)
	deploy(g, a, profile, false, true)
	validateInstalled(g, a)
	deploy(g, a, profile, false, true)
	deploy(g, nil, "", true, true)
	validateInstalled(g, old)
	if string(get(eraFile(g), 8192)) != mockXML {
		t.Fatal("base XML edited")
	}
}
func TestEmptyAndChanged(t *testing.T) {
	g := game(t)
	a := mockPack(g)
	deploy(g, a, profile, false, true)
	deploy(g, nil, "", true, true)
	if exists(pathInGame(g)) {
		t.Fatal("should have no pack")
	}
	deploy(g, a, profile, false, true)
	save(filepath.Join(pathInGame(g), "other"), []byte("changed"))
	mustFail(t, func() { deploy(g, nil, "", true, true) })
	if !exists(filepath.Join(pathInGame(g), "other")) {
		t.Fatal("lost edits")
	}
}
func TestFailClosed(t *testing.T) {
	g := game(t)
	a := mockPack(g)
	mustFail(t, func() { unpack(makezip(tree{descriptor: pkg(), "../outside": {1}}), profile) })
	mustFail(t, func() { unpack(makezip(a), original) })
	mustFail(t, func() { unpack(makezip(tree{descriptor: pkg(), eraPath: a[eraPath], "extra.dll": {1}}), profile) })
	writeTree(pathInGame(g), tree{"fragile": {7}})
	mustFail(t, func() { deploy(g, a, profile, false, true) })
	if get(filepath.Join(pathInGame(g), "fragile"), 100)[0] != 7 {
		t.Fatal("unrecognised folder overwritten")
	}
}
func TestRollback(t *testing.T) {
	g := game(t)
	a := mockPack(g)
	stage := filepath.Join(g, "stage")
	saved := filepath.Join(g, "preserve")
	old := tree{descriptor: pkg(), "old": {8}}
	writeTree(pathInGame(g), old)
	writeTree(stage, a)
	for _, want := range []string{"fail digest", digest(a)} {
		mustFail(t, func() { switchPack(pathInGame(g), saved, stage, want, func() { panic("simulated receipt error") }) })
		validateInstalled(g, old)
		if digest(readTree(stage)) != digest(a) {
			t.Fatal("stage lost")
		}
	}
}
func TestOriginal(t *testing.T) {
	path := os.Getenv("CIV5_REFERENCE")
	if path == "" {
		t.Skip("Set CIV5_REFERENCE to original ZIP")
	}
	b := get(path, 24<<20)

	g := game(t)
	t1 := unpack(b, original)
	deploy(g, t1, original, false, true)
	validateInstalled(g, t1)
	scout := mockPack(g)
	deploy(g, scout, profile, false, true)
	deploy(g, nil, "", true, true)
	validateInstalled(g, t1)
	deploy(g, nil, "", true, true)
	require(!exists(pathInGame(g)), "Unexpected pack")
}

func mockPack(g string) tree {
	return tree{descriptor: pkg(), eraPath: patch(get(eraFile(g), 1<<20), []change{{"Eras", "ERA_ANCIENT", "StartingExploreUnits", "1", "test"}, {"Eras", "ERA_ANCIENT", "StartingDefenseUnits", "0", "test"}})}
}
