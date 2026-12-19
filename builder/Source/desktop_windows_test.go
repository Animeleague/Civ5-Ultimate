//go:build player && windows && !gamelauncher

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// Exercise real Windows Shell links using only temporary paths. Nothing
// here starts a game, reads Steam profiles or modifies the real desktop.
func TestWindowsDesktopShortcutRoundTrip(t *testing.T) {
	desk := t.TempDir()
	g := filepath.Join(t.TempDir(), "Sid Meier's Civilization V")
	check(os.Mkdir(g, 0700))
	directory(appFolder(g))
	save(appPath(g), nil)
	game := filepath.Join(g, "CivilizationV_DX11.exe")
	save(game, nil)
	store := t.TempDir()
	chooser := filepath.Join(desk, chooserLink)
	writeLink(g, chooser)
	require(launcherTarget(g, chooser), "chooser creation")
	raw := get(chooser, maxLink)
	for _, name := range []string{"Civilization V.url", "Direct DX11.lnk"} {
		p := filepath.Join(desk, name)
		if filepath.Ext(name) == ".url" {
			save(p, []byte("[InternetShortcut]\r\nURL=steam://rungameid/8930\r\n"))
		} else {
			withShellLink(func(obj, file *comLink) { obj.set(20, game, 0); file.set(6, p, 1) })
		}
		original := get(p, maxLink)
		require(installShortcut(g, desk, store, name, raw), "redirect %s", name)
		require(!exists(p) && !exists(filepath.Join(desk, redirectedName(name))) && launcherTarget(g, chooser), "chooser destination")
		require(restoreShortcut(g, desk, store, shortcutID(name)), "restore")
		require(bytes.Equal(get(p, maxLink), original), "original changed")
	}
}
