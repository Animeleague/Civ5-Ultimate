//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestLauncherConsolidateTest5(t *testing.T) {
	p := os.Getenv("TEST5_LAUNCHER")
	if p == "" {
		t.Skip("Set TEST5_LAUNCHER to test migration")
	}
	for _, scenario := range []string{"clean", "edited", "collision", "corrupt"} {
		t.Run(scenario, func(t *testing.T) {
			g, f := launchFixture(t)
			desk := os.Getenv("TEST_DESKTOP")
			_, programs, _ := fixtureMenu(t)
			steamFixture(t, "")
			deploy(g, f, profile, false, true)
			directory(appFolder(g))
			for _, file := range []string{appPath(g), steamPath(g)} {
				save(file, get(p, 64<<20))
			}
			raw := []byte("[InternetShortcut]\r\nURL=steam://rungameid/8930\r\n")
			n := "Sid Meier's Civilization V.url"
			dirs := map[string]string{desk: desk, programs: filepath.Join(programs, "Steam")}
			for base, dir := range dirs {
				oldlink := filepath.Join(base, oldChooserLink)
				writeLink(g, oldlink)
				b := get(oldlink, maxLink)
				marker := filepath.Join(appFolder(g), "desktop.sha256")
				if base == programs {
					marker = filepath.Join(restoreRoot(g, programs), "menu.sha256")
				}
				check(os.MkdirAll(filepath.Dir(marker), 0700))
				save(marker, []byte(hash(b)))
				root := restoreRoot(g, dir)
				check(os.MkdirAll(root, 0700))
				rec := saveOriginal(root, n, raw, b)
				if scenario == "corrupt" {
					check(os.WriteFile(filepath.Join(rec, "original.bak"), []byte("changed"), 0600))
				}
				if scenario == "edited" {
					b = []byte("user edit")
				}
				if scenario == "collision" {
					save(filepath.Join(base, chooserLink), []byte("my shortcut"))
				}
				save(filepath.Join(dir, redirectedName(n)), b)
			}
			s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile, loggingOff: true}
			for i := 0; i < 2; i++ {
				v := s.handle(action{Action: "launcher", Game: g, Stamp: s.inspect(g).Stamp})
				require(v.Error == "" && v.LauncherReady, "upgrade failed %s", v.Error)
				for base, dir := range dirs {
					if scenario != "collision" {
						require(launcherTarget(g, filepath.Join(base, chooserLink)) && !exists(filepath.Join(base, oldChooserLink)), "chooser missing or duplicated")
					} else {
						require(string(get(filepath.Join(base, chooserLink), maxLink)) == "my shortcut" && exists(filepath.Join(base, oldChooserLink)), "name collision")
					}
					require(exists(filepath.Join(dir, redirectedName(n))) == (scenario != "clean") && !exists(filepath.Join(dir, n)), "alias handling %s", v.LaunchNote)
				}
			}
			v := choose(g, "uninstall")
			require(v.Error == "", "uninstall failed %s", v.Error)
			for base, dir := range dirs {
				require(!exists(filepath.Join(base, oldChooserLink)) && exists(filepath.Join(base, chooserLink)) == (scenario == "collision"), "chooser cleanup")
				switch scenario {
				case "edited":
					require(string(get(filepath.Join(dir, redirectedName(n)), maxLink)) == "user edit" && !exists(filepath.Join(dir, n)), "user change lost")
				case "corrupt":
					require(!exists(filepath.Join(dir, n)), "invalid backup restored")
				default:
					require(bytes.Equal(raw, get(filepath.Join(dir, n), maxLink)) && !exists(filepath.Join(dir, redirectedName(n))), "original not restored")
				}
			}
		})
	}
}
