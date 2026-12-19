//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestLauncherShortcutRecognition(t *testing.T) {
	original := "[InternetShortcut]\r\nURL=steam://rungameid/8930\r\nIconIndex=0\r\n"
	var wide bytes.Buffer
	check(binary.Write(&wide, binary.LittleEndian, utf16.Encode([]rune("\ufeff"+original))))
	require(civInternetLink(wide.Bytes()), "utf16")
	for _, s := range []string{original, "\ufeff" + original, "[InternetShortcut]\nurl = STEAM://RUN/8930/"} {
		require(civInternetLink([]byte(s)), "valid shortcut missed")
	}
	for _, s := range []string{"URL=steam://run/8930", original + "URL=https://example.com", original + original, original + "\x00", strings.Replace(original, "8930", "89300", 1), strings.Replace(original, "8930", "8930//-custom", 1), "[InternetShortcut]\nURL=steam://run/123"} {
		require(!civInternetLink([]byte(s)), "bad URL accepted")
	}
}
func TestLauncherShortcutRoundTrip(t *testing.T) {
	for _, scenario := range []string{"steamOpen", "steamClosed", "upgradeTest3", "setupRestore", "edited", "newConflict", "removed", "renamed", "tamper", "nameCollision", "unowned", "symlink"} {
		t.Run(scenario, func(t *testing.T) {
			g, f := launchFixture(t)
			cfg := steamFixture(t, "")
			client := filepath.Join(os.Getenv("TEST_STEAM"), "Steam.exe")
			save(client, []byte("mock"))
			if scenario != "steamClosed" {
				t.Setenv("TEST_STEAM_RUNNING", "yes")
			}
			desk := os.Getenv("TEST_DESKTOP")
			path := func(n string) string { return filepath.Join(desk, n) }
			steam := "Sid Meier's Civilization V.url"
			redirect := redirectedName(steam)
			raw := []byte("[InternetShortcut]\r\nURL=steam://rungameid/8930\r\nIconFile=C:\\Steam\\icons\\8930.ico\r\n")
			save(path(steam), raw)
			targets := map[string]string{"My DX11.lnk": filepath.Join(g, "CivilizationV_DX11.exe"), "Tablet.lnk": filepath.Join(g, "CivilizationV_Tablet.exe"), "renamed.lnk": filepath.Join(g, "CivilizationV.exe"), "Steam Civ.lnk": client + "\n-applaunch 8930", "Another Steam.lnk": client + "\nsteam://run/8930"}
			untouched := map[string]string{"Civ 5.url": "[InternetShortcut]\nURL=steam://rungameid/123", "Civ V.lnk": client + "\n-applaunch 89301", "custom.lnk": filepath.Join(g, "CivilizationV.exe") + "\n-custom", "customSteam.lnk": client + "\n-applaunch 8930 -test", "Civ V other.lnk": filepath.Join(t.TempDir(), "CivilizationV.exe"), "readme.txt": "test"}
			for n, v := range targets {
				save(path(n), []byte(v))
			}
			for n, v := range untouched {
				save(path(n), []byte(v))
			}
			if scenario == "symlink" {
				check(os.Symlink(path(steam), path("Sym.url")))
			}
			if scenario == "nameCollision" {
				save(path(redirect), []byte("other"))
			}
			if scenario == "unowned" {
				save(path(chooserLink), []byte("mine"))
			}
			if scenario == "upgradeTest3" {
				p := os.Getenv("TEST3_LAUNCHER")
				if p == "" {
					t.Skip("Supply TEST3_LAUNCHER")
				}
				deploy(g, f, profile, false, true)
				directory(appFolder(g))
				for _, file := range []string{appPath(g), steamPath(g)} {
					save(file, get(p, 64<<20))
				}
				writeLink(g, path(oldChooserLink))
				save(filepath.Join(appFolder(g), "desktop.sha256"), []byte(hash(get(path(oldChooserLink), maxLink))))
			}
			s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile, loggingOff: true}
			v := s.inspect(g)
			act := "install"
			if v.Match {
				act = "launcher"
			}
			v = s.handle(action{Action: act, Game: g, Stamp: v.Stamp})
			require(v.Match && v.LauncherReady && v.Error == "", "failed %s %s", v.Error, v.LaunchNote)
			if scenario != "nameCollision" && scenario != "unowned" {
				require(!exists(path(steam)) && !exists(path(redirect)), "duplicate shortcut %s", v.LaunchNote)
			}
			for n := range targets {
				require(exists(path(n)) == (scenario == "unowned"), "unexpected shortcut %s", n)
			}
			require(!exists(path(oldChooserLink)), "legacy chooser remained")
			if scenario != "unowned" {
				require(launcherTarget(g, path(chooserLink)), "missing chooser")
			}
			// Applying settings again cannot replace the saved originals.
			v = s.handle(action{Action: "launcher", Game: g, Stamp: v.Stamp})
			require(v.Error == "", "repeat setup %s", v.Error)
			root := restoreRoot(g, desk)
			backup := filepath.Join(root, shortcutID(steam), "original.bak")
			if scenario != "nameCollision" && scenario != "unowned" {
				require(bytes.Equal(get(backup, maxLink), raw), "lost original")
			}
			switch scenario {
			case "edited":
				check(os.WriteFile(path(redirect), []byte("user edit"), 0600))
			case "newConflict":
				save(path(steam), []byte("user URL"))
			case "removed":
				check(os.Remove(path(chooserLink)))
			case "renamed":
				check(os.Rename(path(chooserLink), path("Now renamed.lnk")))
			case "tamper":
				check(os.WriteFile(backup, []byte("changed"), 0600))
			}
			if scenario == "setupRestore" {
				v = s.handle(action{Action: "restore", Game: g, Stamp: v.Stamp})
			} else {
				v = choose(g, "uninstall")
			}
			require(v.Error == "", "uninstall %s", v.Error)
			for n, b := range targets {
				require(string(get(path(n), maxLink)) == b, "wrong original %s", n)
			}
			for n, b := range untouched {
				require(string(get(path(n), maxLink)) == b, "unrelated link changed %s", n)
			}
			if scenario == "unowned" {
				require(string(get(path(chooserLink), 1024)) == "mine", "replaced unowned shortcut")
			} else {
				require(!exists(path(chooserLink)), "left own link")
			}
			switch scenario {
			case "edited":
				require(string(get(path(redirect), 4096)) == "user edit" && exists(backup), "overwrote edit")
			case "newConflict":
				require(string(get(path(steam), 4096)) == "user URL" && exists(backup), "overwrote URL")
			case "tamper":
				require(!exists(path(steam)) && exists(backup), "restored corrupted backup")
			case "nameCollision":
				require(bytes.Equal(get(path(steam), 4096), raw) && string(get(path(redirect), 4096)) == "other", "name collision changed files")
			default:
				require(bytes.Equal(get(path(steam), 4096), raw) && !exists(path(redirect)) && !exists(backup), "failed restore %s", v.LaunchNote)
			}
			if scenario == "symlink" {
				_, err := os.Readlink(path("Sym.url"))
				check(err)
			}
			require(readSteamField(get(cfg, 4096)).value == "", "steam option left")
		})
	}
}
func TestLauncherShortcutRollback(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "normal.url")
	dest := filepath.Join(d, "normal.lnk")
	save(src, []byte("keep"))
	save(dest, []byte("already here"))
	func() {
		defer func() { require(recover() != nil, "expected collision") }()
		swapLink(src, dest, []byte("keep"), []byte("replace"))
	}()
	require(string(get(src, 128)) == "keep" && string(get(dest, 128)) == "already here", "rollback failed")
}
