//go:build !player && linux

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMapInstallAndRestore(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	root := mapsFolder()
	maps := suggestedMaps(t)
	check(os.MkdirAll(root, 0755))
	save(filepath.Join(root, "personal.Civ5Map"), []byte("mine"))
	save(filepath.Join(root, sixHelper), maps[sixHelper])
	g := game(t)
	pack := mockPack(g)
	mustFail(t, func() { installMaps(maps, func() { panic("receipt failure") }) })
	require(len(readTree(root)) == 2, "Map rollback changed existing files")
	save(filepath.Join(root, sixScript), []byte("edited"))
	mustFail(t, func() { deployMaps(g, pack, profile, false, true, maps) })
	require(!exists(pathInGame(g)) && string(get(filepath.Join(root, sixScript), 100)) == "edited", "Conflict overwrote files")
	check(os.Remove(filepath.Join(root, sixScript)))
	deploy(g, pack, profile, false, true)
	shelf := filepath.Join(g, "Civ5PackBackups")
	before, _ := lastTransaction(shelf)
	deployMaps(g, pack, profile, false, true, maps)
	deployMaps(g, pack, profile, false, true, maps)
	after, _ := lastTransaction(shelf)
	require(before == after && len(missingMaps(maps)) == 0, "Maps changed DLC history")
	deploy(g, nil, "", true, true)
	require(len(readTree(root)) == 12 && !exists(pathInGame(g)), "Map files lost on restore")
}

func TestTemporaryLogging(t *testing.T) {
	t.Setenv("TEST_DOCS", filepath.Join(t.TempDir(), "OneDrive", "Documents"))
	check(os.MkdirAll(rootDocs(), 0755))
	p := configFile()
	original := "\xef\xbb\xbf[CONFIG]\r\n; LoggingEnabled = 1\r\nLoggingEnabled = 0 ; test\r\nOther=4\r\n"
	save(p, []byte(original))
	require(!loggingOn(), "Wrong flag")
	t.Setenv("TEST_GAME_RUNNING", "yes")
	mustFail(t, func() { changeLogging(true) })
	t.Setenv("TEST_GAME_RUNNING", "")
	require(changeLogging(true) && loggingOn(), "Logging not enabled")
	require(!changeLogging(true), "Already-on flag changed")
	backups, e := filepath.Glob(p + ".before-export-*.bak")
	check(e)
	require(len(backups) == 1 && string(get(backups[0], 4096)) == original, "Wrong backup")
	check(os.WriteFile(p, append(get(p, 4096), []byte("Audio=2\r\n")...), 0644))
	require(changeLogging(false), "Did not restore")
	require(string(get(p, 4096)) == original+"Audio=2\r\n", "Lost other config changes")
	mustFail(t, func() { loggingOffset([]byte("LoggingEnabled = 0\nLoggingEnabled = 1")) })
}
