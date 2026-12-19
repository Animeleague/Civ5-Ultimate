//go:build !player

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBusy(t *testing.T) {
	g := game(t)
	t.Setenv("TEST_GAME_RUNNING", "yes")
	mustFail(t, func() { deploy(g, mockPack(g), profile, false, true) })
	if exists(pathInGame(g)) {
		t.Fatal("busy")
	}
}
func TestSteam(t *testing.T) {
	g := game(t)
	s := t.TempDir()
	alt := t.TempDir()
	check(os.MkdirAll(filepath.Join(s, "steamapps"), 0755))
	app := filepath.Join(alt, "steamapps")
	check(os.MkdirAll(filepath.Join(app, "common"), 0755))
	save(filepath.Join(s, "steamapps", "libraryfolders.vdf"), []byte("\"path\"  \""+alt+"\"\n"))
	save(filepath.Join(app, "appmanifest_8930.acf"), []byte("\"installdir\"  \"Sid Civ\"\n"))
	check(os.Symlink(g, filepath.Join(app, "common", "Sid Civ")))
	t.Setenv("TEST_STEAM", s)
	if locate("") != g {
		t.Fatal("Steam discovery")
	}
}
