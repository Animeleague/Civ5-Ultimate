//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFoundationUpgrade(t *testing.T) {
	path := os.Getenv("FOUNDATION_SETUP")
	old := os.Getenv("OLD_ARCHIVE")
	if path == "" || old == "" {
		t.Skip("Set FOUNDATION_SETUP and OLD_ARCHIVE")
	}
	prev := get(old, 64<<20)
	require(hash(prev) == "1f1de2015efc4d83c7d4dba0a206e62953762fcb563db7f2f4318af4eabf97ba", "fixture is not Foundation Test 1")
	blob := get(path, 160<<20)
	payload := embedded(blob)
	base := unpack(payload, kind(payload))
	g, _ := launchFixture(t)
	makeMenus(g)
	addMainMenu(g)
	original := digest(readTree(filepath.Join(g, "Assets")))
	fixtureMenu(t)
	steamFixture(t, "")
	t.Setenv("TEST_STEAM_RUNNING", "yes")
	t.Setenv("TEST_GAME_RUNNING", "")
	before := setupMenus(g, unpack(prev, kind(prev)))
	require(len(before) == 952, "previous layout")
	deploy(g, before, kind(prev), false, true)
	directory(appFolder(g))
	save(appPath(g), launcherImage)
	save(steamPath(g), launcherImage)
	w := welcomeScreen{Game: g, Files: base, Sum: digest(base), Label: kind(payload), Edition: installerName(blob, payload), loggingOff: true}
	v := w.inspect(g)
	require(!v.Match && v.Ready && v.Count == 956 && len(v.Features) == 20, "unexpected initial state %v %d %s", v.Count, len(v.Features), v.Error)
	v = w.handle(action{Action: "install-local", Game: g, Stamp: v.Stamp})
	require(v.Match && v.LauncherReady && v.Ready && launcherInstalled(g), "install failed %s %s", v.Error, v.LaunchNote)
	now := readTree(pathInGame(g))
	for key, value := range before {
		if strings.HasPrefix(key, "FrontEnd/") || strings.HasSuffix(key, ".dll") {
			require(bytes.Equal(now[key], value), "branding or DLL changed %s", key)
		}
	}
	require(w.inspect(g).Match, "failed repeat verification")
	require(choose(g, "standard").Error == "" && original == digest(readTree(filepath.Join(g, "Assets"))), "Standard failed")
	require(choose(g, "ultimate").Error == "", "Ultimate failed")
	validateInstalled(g, now)
	require(choose(g, "uninstall").Error == "" && original == digest(readTree(filepath.Join(g, "Assets"))), "left files after uninstall")
	t.Log("Foundation Test 1 to Foundation Test 2, 20 features, 956 files, DLL and branding preserved, Standard clean, Ultimate restored, uninstall clean")
}

func TestFoundationSyncCheck(t *testing.T) {
	read := func(k string) *trace {
		return syncParse(syncExtract(strings.NewReader(string(get("Tests/Foundation/"+k+".log", 100000)))))
	}
	a := read("a")
	if msg := syncCompare(a, read("b")); !strings.Contains(msg, "MATCH ON RECORDED") {
		t.Fatal(msg)
	}
	for name, label := range map[string]string{"choice": "Territory/0/0 selection_hash", "history": "WarEconomy/0 history_hash", "marker": "WarCity/0/0 active", "razing": "Abandon/0/0 remaining_turns"} {
		if msg := syncCompare(a, read(name)); !strings.Contains(msg, label) {
			t.Fatal(name, msg)
		}
	}
}
