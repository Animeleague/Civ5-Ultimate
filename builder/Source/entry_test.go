//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func TestLauncherRepair(t *testing.T) {
	if os.Getenv("TEST5_LAUNCHER") == "" {
		t.Skip("Supply Test 5 Play Civ V.exe")
	}
	prior := get(os.Getenv("TEST5_LAUNCHER"), 64<<20)
	require(hash(prior) == testFiveLauncher, "Wrong fixture")
	for _, what := range []string{"mixed", "locked", "temporary", "denied", "rollback", "unknown", "race", "idempotent"} {
		t.Run(what, func(t *testing.T) {
			g, f := launchFixture(t)
			deploy(g, f, profile, false, true)
			directory(appFolder(g))
			a, b := appPath(g), steamPath(g)
			oldA, oldB := prior, prior
			switch what {
			case "mixed", "locked":
				oldB = launcherImage
			case "unknown":
				oldB = []byte("custom app")
			case "idempotent":
				oldA, oldB = launcherImage, launcherImage
			}
			save(a, oldA)
			save(b, oldB)
			moves := 0
			move := func(from, to string) error {
				moves++
				if what == "temporary" && moves < 3 {
					return syscall.Errno(32)
				}
				if what == "denied" && from == a {
					return os.ErrPermission
				}
				if what == "rollback" && to == b && !strings.HasSuffix(from, ".previous") {
					return os.ErrPermission
				}
				if what == "race" && to == a {
					save(a, []byte("new occupant"))
				}
				return moveLink(from, to)
			}
			issue := ""
			func() {
				defer func() {
					if x := recover(); x != nil {
						issue = fmt.Sprint(x)
					}
				}()
				installEntries(g, move, func(name string) bool { return what == "locked" && name == appName })
			}()
			switch what {
			case "mixed", "temporary", "idempotent":
				require(issue == "" && launcherInstalled(g), "repair failed %s", issue)
				if what == "mixed" {
					require(moves == 2, "touched valid helper")
				}
				if what == "idempotent" {
					require(moves == 0, "already installed")
				}
			case "race":
				require(strings.Contains(issue, "rollback incomplete") && string(get(a, 64)) == "new occupant", "overwrote unexpected file")
				matches, _ := filepath.Glob(filepath.Join(appFolder(g), "setup-*", appName+".previous"))
				require(len(matches) == 1 && bytes.Equal(get(matches[0], 64<<20), prior), "missing recovery")
			default:
				require(issue != "" && bytes.Equal(get(a, 64<<20), oldA) && bytes.Equal(get(b, 64<<20), oldB), "prior files not restored %s", issue)
				if what == "locked" || what == "unknown" {
					require(moves == 0, "preflight modified files")
				}
				if what == "locked" {
					require(strings.Contains(issue, "still running"), "no actionable message")
				}
			}
			validateInstalled(g, f)
			if what != "race" {
				matches, _ := filepath.Glob(filepath.Join(appFolder(g), "setup-*"))
				require(len(matches) == 0, "staging left behind")
			}
		})
	}
}

func TestLauncherPartialUpgradeFullPack(t *testing.T) {
	if os.Getenv("TEST5_LAUNCHER") == "" || os.Getenv("TEST61_SETUP") == "" {
		t.Skip("Supply Test 5 chooser and Test 6.1 setup")
	}
	data := get(os.Getenv("TEST61_SETUP"), 160<<20)
	payload := embedded(data)
	files := unpack(payload, kind(payload))
	g, _ := launchFixture(t)
	makeMenus(g)
	_, programs, _ := fixtureMenu(t)
	steamFixture(t, "")
	t.Setenv("TEST_STEAM_RUNNING", "yes")
	deploy(g, setupMenus(g, files), kind(payload), false, true)
	directory(appFolder(g))
	save(appPath(g), get(os.Getenv("TEST5_LAUNCHER"), 64<<20))
	save(steamPath(g), launcherImage)
	setup := welcomeScreen{Game: g, Files: files, Sum: digest(files), Label: kind(payload), Edition: installerName(data, payload)}
	v := setup.inspect(g)
	require(v.Match && !v.LauncherReady && v.Count == 916 && len(v.Features) == 17, "unexpected starting state")
	t.Setenv("TEST_OPEN_CHOOSER", appName)
	r := setup.handle(action{Action: "launcher", Game: g, Stamp: v.Stamp})
	require(!r.LauncherReady && r.Match && strings.Contains(r.LaunchNote, "still running") && !exists(filepath.Join(programs, chooserLink)), "lock failed %s", r.LaunchNote)
	t.Setenv("TEST_OPEN_CHOOSER", "")
	r = setup.handle(action{Action: "launcher", Game: g, Stamp: r.Stamp})
	require(r.Match && r.LauncherReady && launcherInstalled(g) && launcherTarget(g, filepath.Join(programs, chooserLink)) && launcherTarget(g, filepath.Join(desktopRoot(), chooserLink)), "retry failed %s %s", r.Error, r.LaunchNote)
	validateInstalled(g, setupMenus(g, files))
	t.Log("17 features, 916 files verified. Mixed launcher repaired on retry with Start and desktop links.")
}
