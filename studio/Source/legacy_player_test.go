//go:build player && linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWelcomeLegacyPack(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	root := t.TempDir()
	for _, p := range []string{"CivilizationV.exe", "Assets/DLC/Expansion/Expansion1.Civ5Pkg", "Assets/DLC/Expansion/CvGameCore_Expansion1.dll", "Assets/DLC/Expansion2/Expansion2.Civ5Pkg", "Assets/DLC/Expansion2/CvGameCore_Expansion2.dll"} {
		path := filepath.Join(root, p)
		check(os.MkdirAll(filepath.Dir(path), 0755))
		save(path, []byte("file"))
	}
	files := tree{descriptor: pkg(), eraPath: []byte("custom")}
	s := welcomeScreen{Files: files, Label: profile, Sum: digest(files)}
	writeTree(pathInGame(root), files)
	rel := "Assets/Maps/MP_MODSPACK"
	old := filepath.Join(root, rel)
	check(os.MkdirAll(filepath.Dir(old), 0755))
	writeTree(old, tree{descriptor: pkg(), "Mods/legacy.lua": {1}})
	v := s.inspect(root)
	if !v.Ready || v.Match || len(v.ExtraPaths) != 1 || v.ExtraPaths[0] != rel || v.Backups != 2 {
		t.Fatal(v)
	}
	save(filepath.Join(old, "changed"), []byte("changed"))
	stale := s.handle(action{Action: "install", Game: root, Stamp: v.Stamp})
	if stale.Error == "" || !exists(old) {
		t.Fatal("changed copy moved before review")
	}
	v = s.inspect(root)
	v = s.handle(action{Action: "install", Game: root, Stamp: v.Stamp})
	if !v.Match || !v.Restore || exists(old) || len(v.ExtraPaths) != 1 || v.ExtraPaths[0] != rel {
		t.Fatal(v)
	}
	v = s.handle(action{Action: "restore", Game: root, Stamp: v.Stamp})
	if v.Error != "" || !exists(filepath.Join(old, "changed")) {
		t.Fatal(v)
	}
	validateInstalled(root, files)
}
