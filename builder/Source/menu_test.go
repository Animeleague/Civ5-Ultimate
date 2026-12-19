//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureMenu(t *testing.T) (string, string, string) {
	t.Helper()
	start := filepath.Join(t.TempDir(), "Start Menu")
	programs := filepath.Join(start, "Programs")
	startup := filepath.Join(programs, "Startup")
	for _, d := range []string{startup, filepath.Join(programs, "Steam")} {
		check(os.MkdirAll(d, 0755))
	}
	t.Setenv("TEST_MENU", start)
	t.Setenv("TEST_PROGRAMS", programs)
	t.Setenv("TEST_STARTUP", startup)
	return start, programs, startup
}

func TestLauncherMenuLinks(t *testing.T) {
	for _, scenario := range []string{"fresh", "steamOpen", "upgradeTest4", "restore", "edited", "conflict", "fallback", "duplicateNames", "symlink", "noStartup"} {
		t.Run(scenario, func(t *testing.T) {
			g, f := launchFixture(t)
			steamFixture(t, "")
			start, programs, startup := fixtureMenu(t)
			steam := filepath.Join(programs, "Steam")
			exe := filepath.Join(os.Getenv("TEST_STEAM"), "Steam.exe")
			save(exe, []byte("client"))
			old := filepath.Join(steam, "Sid Meier's Civilization V.url")
			updated := filepath.Join(steam, "Sid Meier's Civilization V.lnk")
			raw := []byte("[InternetShortcut]\r\nURL=steam://rungameid/8930\r\nIconIndex=0\r\n")
			menuApp := filepath.Join(programs, chooserLink)
			stale := filepath.Join(startup, "Civ V.lnk")
			if scenario == "noStartup" {
				check(os.Remove(startup))
			} else {
				save(stale, []byte(filepath.Join(g, "CivilizationV.exe")))
			}
			if scenario == "symlink" {
				other := t.TempDir()
				save(filepath.Join(other, "Game.url"), raw)
				check(os.Symlink(other, filepath.Join(programs, "other")))
			}
			normal := map[string]string{filepath.Join(start, "Civ.lnk"): filepath.Join(g, "CivilizationV.exe"), filepath.Join(programs, "Renamed.lnk"): exe + "\n-applaunch \"8930\"", filepath.Join(steam, "DX11.lnk"): filepath.Join(g, "CivilizationV_DX11.exe"), filepath.Join(steam, "Steam launch.lnk"): exe + "\n-applaunch 8930"}
			if scenario == "duplicateNames" {
				normal[filepath.Join(programs, "DX11.lnk")] = filepath.Join(g, "CivilizationV_Tablet.exe")
			}
			if scenario == "fallback" {
				normal = map[string]string{}
			} else {
				save(old, raw)
			}
			for n, v := range normal {
				save(n, []byte(v))
			}
			guards := map[string]string{filepath.Join(programs, "Civ V.lnk"): exe + "\n-applaunch 89300", filepath.Join(steam, "custom.lnk"): exe + "\n-applaunch 8930 -mod", filepath.Join(steam, "Wrong.url"): "[InternetShortcut]\nURL=steam://run/89309"}
			if scenario == "conflict" {
				guards[updated] = "Another program"
			}
			for n, v := range guards {
				save(n, []byte(v))
			}
			if scenario == "steamOpen" || scenario == "upgradeTest4" {
				t.Setenv("TEST_STEAM_RUNNING", "yes")
			}
			if scenario == "upgradeTest4" {
				src := os.Getenv("TEST4_LAUNCHER")
				if src == "" {
					t.Skip("Set TEST4_LAUNCHER to test the previous Windows release")
				}
				deploy(g, f, profile, false, true)
				directory(appFolder(g))
				for _, p := range []string{appPath(g), steamPath(g)} {
					save(p, get(src, 64<<20))
				}
				original := filepath.Join(os.Getenv("TEST_DESKTOP"), "Civ.url")
				save(original, raw)
				desktopChanges(g, false)
				require(!exists(original), "Test 4 fixture")
			}
			s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile, loggingOff: true}
			v := s.inspect(g)
			op := "install"
			if v.Match {
				op = "launcher"
			}
			v = s.handle(action{Action: op, Game: g, Stamp: v.Stamp})
			require(v.Error == "" && v.LauncherReady && launcherTarget(g, menuApp), "install %v %v", v.Error, v.LaunchNote)
			if scenario == "fallback" {
				require(strings.Contains(v.LaunchNote, "Search Start for Civilization 5 Ultimate"), "missing fallback cue")
			} else {
				require(strings.Contains(v.LaunchNote, "Start menu shortcuts backed up"), "unexpected message %s", v.LaunchNote)
			}
			for n := range normal {
				require(!exists(n), "duplicate %s", n)
			}
			if scenario != "conflict" && scenario != "fallback" {
				require(!exists(old) && !exists(updated), "Steam internet link")
			}
			if scenario == "symlink" {
				require(exists(filepath.Join(programs, "other", "Game.url")), "followed symlink")
			}
			if scenario == "edited" {
				check(os.WriteFile(updated, []byte("manual edit"), 0600))
			}
			if scenario == "restore" {
				v = s.handle(action{Action: "restore", Game: g, Stamp: v.Stamp})
			} else {
				v = choose(g, "uninstall")
			}
			require(v.Error == "" && !exists(menuApp), "removal %v %v", v.Error, v.LaunchNote)
			for n, v := range normal {
				require(string(get(n, maxLink)) == v, "changed original %s", n)
			}
			for n, v := range guards {
				require(string(get(n, maxLink)) == v, "unrelated shortcut %s", n)
			}
			if scenario == "edited" {
				require(string(get(updated, 100)) == "manual edit" && !exists(old), "edit lost")
			} else if scenario != "fallback" {
				require(bytes.Equal(raw, get(old, maxLink)), "original not restored")
			}
			if scenario == "upgradeTest4" {
				require(bytes.Equal(raw, get(filepath.Join(os.Getenv("TEST_DESKTOP"), "Civ.url"), maxLink)), "Test 4 desktop backup lost")
			}
			if scenario != "noStartup" {
				require(string(get(stale, maxLink)) == filepath.Join(g, "CivilizationV.exe"), "startup item modified")
			}
		})
	}
}
