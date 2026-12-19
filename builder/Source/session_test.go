//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func steamFixture(t *testing.T, body string) string {
	t.Helper()
	root := t.TempDir()
	t.Setenv("TEST_STEAM", root)
	t.Setenv("TEST_STEAM_RUNNING", "")
	p := filepath.Join(root, "userdata", "123", "config", "localconfig.vdf")
	check(os.MkdirAll(filepath.Dir(p), 0755))
	b := "\ufeff\"UserLocalConfigStore\" { // keep me\r\n\"Software\" { \"valve\" { \"Steam\" { \"Apps\" { \"1234\" { \"LaunchOptions\" \"-custom\" } \"8930\" {\r\n\t\t\"LastPlayed\" \"1234\"\r\n" + body + "\t}\r\n } } } }\r\n \"Other\" \"value\" }"
	save(p, []byte(b))
	return p
}
func TestLauncherSteamConfig(t *testing.T) {
	for _, what := range []string{"new", "old", "existing", "corrupt", "two", "running", "noApp", "duplicate", "optout"} {
		t.Run(what, func(t *testing.T) {
			g, f := launchFixture(t)
			deploy(g, f, profile, false, true)
			p := steamFixture(t, "")
			previous := get(p, 4096)
			switch what {
			case "old":
				replaceOption(p, previous, readSteamField(previous), launchOption(appPath(g)))
			case "existing":
				replaceOption(p, previous, readSteamField(previous), "-custom")
			case "two":
				q := strings.Replace(p, "/123/", "/124/", 1)
				check(os.MkdirAll(filepath.Dir(q), 0755))
				save(q, previous)
			case "running":
				t.Setenv("TEST_STEAM_RUNNING", "yes")
			case "corrupt":
				check(os.WriteFile(p, previous[:len(previous)-1], 0600))
			case "noApp":
				check(os.WriteFile(p, bytes.ReplaceAll(previous, []byte("8930"), []byte("9999")), 0600))
			case "duplicate":
				check(os.WriteFile(p, bytes.ReplaceAll(previous, []byte("\"8930\""), []byte("\"8930\" {} \"8930\"")), 0600))
			}
			before := get(p, 4096)
			s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile}
			act := "launcher"
			if what == "optout" {
				act += "-local"
			}
			v := s.handle(action{Action: act, Game: g, Stamp: s.inspect(g).Stamp})
			require(v.Match && v.LauncherReady && v.Error == "", "setup failed %v", v.Error)
			if what == "running" {
				require(!v.SteamReady && bytes.Equal(get(p, 4096), before), "running Steam affected")
				t.Setenv("TEST_STEAM_RUNNING", "")
				v = s.handle(action{Action: "launcher", Game: g, Stamp: v.Stamp})
			}
			if what == "new" || what == "old" || what == "running" {
				after := get(p, 4096)
				field := readSteamField(after)
				require(v.SteamReady && field.value == steamOption(g), "option error %s", v.LaunchNote)
				require(bytes.Contains(after, []byte("\"1234\" { \"LaunchOptions\" \"-custom\" }")), "other game")
				ok, _ := steamLink(g, "connect")
				require(ok && bytes.Equal(after, get(p, 4096)), "idempotency")
				v = choose(g, "uninstall")
				require(v.Error == "" && readSteamField(get(p, 4096)).value == "", "uninstall")
			} else {
				require(!v.SteamReady && bytes.Equal(get(p, 4096), before), "Steam configuration modified")
			}
		})
	}
}
func TestLauncherSession(t *testing.T) {
	for _, what := range []string{"exit", "crash", "handoff", "failedChild", "cancelled", "unwrapped", "missing", "removed", "tamper", "missingPack"} {
		t.Run(what, func(t *testing.T) {
			g, f := setupFixture(t)
			args := verifyTarget(g, []string{"--steam", "CivilizationV.exe"})
			s := welcomeScreen{Game: g, launcher: true}
			if what == "exit" || what == "crash" {
				s.steamArgs = args
			}
			r := s.handle(action{Action: "standard", Stamp: inspectModes(g).Stamp})
			require(r.Error == "" && exists(parkedPack(g)), "did not start %v", r.Error)
			switch what {
			case "exit":
				s.finishLaunch()
			case "crash":
				c := make(chan error, 1)
				c <- errors.New("game exit")
				s.done = c
				func() { defer func() { require(recover() != nil, "missing error") }(); s.finishLaunch() }()
			case "handoff":
				d := useTicket(g, args)
				s.finishLaunch()
				require(d != nil && <-d == nil, "handoff")
			case "failedChild":
				t.Setenv("TEST_GAME_FAIL", "yes")
				func() { defer func() { require(recover() != nil, "expected launch failure") }(); useTicket(g, args) }()
				s.finishLaunch()
			case "cancelled":
				past := time.Now().Add(-time.Minute)
				check(os.Chtimes(ticketPath(g), past, past))
				s.finishLaunch()
			case "unwrapped":
				t.Setenv("TEST_GAME_RUNNING", "yes")
				quit := make(chan bool)
				go func() { s.finishLaunch(); close(quit) }()
				for i := 0; i < 100 && exists(ticketPath(g)); i++ {
					time.Sleep(5 * time.Millisecond)
				}
				require(exists(parkedPack(g)), "restored under live game")
				t.Setenv("TEST_GAME_RUNNING", "")
				<-quit
			case "missing", "removed", "tamper", "missingPack":
				check(os.Remove(ticketPath(g)))
				require(chooserAvailable(g), "missing chooser")
				check(os.Remove(appPath(g)))
				require(!chooserAvailable(g), "bad chooser check")
				if what == "removed" {
					require(choose(g, "uninstall").Error == "", "uninstall")
				}
				log := filepath.Join(t.TempDir(), "started")
				t.Setenv("TEST_COMMAND_LOG", log)
				if what == "tamper" || what == "missingPack" {
					if what == "tamper" {
						save(filepath.Join(parkedPack(g), "extra"), []byte("modified"))
					} else {
						shift(parkedPack(g), filepath.Join(g, "elsewhere"))
					}
					func() { defer func() { require(recover() != nil, "allowed unsafe fallback") }(); defaultGame(g, args) }()
					require(!exists(log), "started with missing or unverified pack")
					return
				}
				defaultGame(g, args)
				require(exists(log), "not launched")
				if what == "removed" {
					require(!exists(pathInGame(g)), "re-enabled after removal")
					return
				}
			}
			require(!exists(ticketPath(g)) && exists(pathInGame(g)) && !exists(parkedPack(g)), "did not return to Ultimate")
			validateInstalled(g, f)
		})
	}
}
func TestLauncherPriorVersion(t *testing.T) {
	p := os.Getenv("PREVIOUS_LAUNCHER")
	if p == "" {
		t.Skip()
	}
	g, f := setupFixture(t)
	require(choose(g, "standard").Error == "", "park")
	check(os.WriteFile(appPath(g), get(p, 64<<20), 0755))
	s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile}
	v := s.handle(action{Action: "launcher", Game: g, Stamp: s.inspect(g).Stamp})
	require(v.LauncherReady && !v.Parked && launcherInstalled(g) && exists(pathInGame(g)), "Test 1 upgrade %s", v.LaunchNote)
	check(os.WriteFile(appPath(g), []byte("custom"), 0755))
	v = s.handle(action{Action: "launcher", Game: g, Stamp: s.inspect(g).Stamp})
	require(!v.LauncherReady && string(get(appPath(g), 1024)) == "custom", "overwrote another file")
}

func TestLauncherOptionalConnection(t *testing.T) {
	for _, scenario := range []string{"fresh", "upgradeTest2", "custom", "unavailable", "alreadyConnected", "stale", "removed", "missingHelper"} {
		t.Run(scenario, func(t *testing.T) {
			g, f := launchFixture(t)
			cfg := steamFixture(t, "")
			switch scenario {
			case "upgradeTest2":
				old := os.Getenv("TEST2_LAUNCHER")
				if old == "" {
					t.Skip("Supply TEST2_LAUNCHER")
				}
				data := get(old, 64<<20)
				deploy(g, f, profile, false, true)
				directory(appFolder(g))
				save(steamPath(g), data)
				save(appPath(g), data)
			case "custom", "alreadyConnected":
				b := get(cfg, 4096)
				option := "-windowed"
				if scenario == "alreadyConnected" {
					option = steamOption(g)
				}
				replaceOption(cfg, b, readSteamField(b), option)
			case "unavailable":
				t.Setenv("TEST_STEAM", t.TempDir())
			}
			before := get(cfg, 4096)
			t.Setenv("TEST_STEAM_RUNNING", "yes")
			installer := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile, loggingOff: true}
			prior := installer.inspect(g)
			what := "install"
			if prior.Match {
				what = "launcher"
			}
			v := installer.handle(action{Action: what, Game: g, Stamp: prior.Stamp})
			require(v.Error == "" && v.LauncherReady && v.Match && !v.Parked && launcherInstalled(g) && exists(pathInGame(g)), "setup failed %s %s", v.LaunchNote, v.Error)
			require(exists(filepath.Join(os.Getenv("TEST_DESKTOP"), "Civilization 5 Ultimate.lnk")), "no desktop link")
			require(bytes.Equal(before, get(cfg, 4096)), "install modified running Steam")
			launcher := welcomeScreen{Game: g, launcher: true}
			first := launcher.handle(action{Action: "start"})
			ask := action{Action: "connect-steam", Stamp: first.Stamp}
			active := launcher.handle(ask)
			require(active.SteamReady == (scenario == "alreadyConnected") && bytes.Equal(before, get(cfg, 4096)) && !launcher.launched, "changed while open")
			t.Setenv("TEST_STEAM_RUNNING", "")
			switch scenario {
			case "stale":
				ask.Stamp = "old"
			case "removed":
				require(choose(g, "uninstall").Error == "", "uninstall failed")
			case "missingHelper":
				check(os.Remove(steamPath(g)))
			}
			_, receipt := lastTransaction(filepath.Dir(parkedPack(g)))
			later := launcher.handle(ask)
			require(!launcher.launched, "started game on connect")
			_, after := lastTransaction(filepath.Dir(parkedPack(g)))
			require(receipt.After == after.After, "pack receipt changed")
			if scenario != "removed" {
				validateInstalled(g, f)
				require(exists(pathInGame(g)), "pack parked during connection")
			}
			switch scenario {
			case "fresh", "upgradeTest2", "alreadyConnected":
				require(later.SteamReady && later.Error == "" && readSteamField(get(cfg, 4096)).value == steamOption(g), "late connection error %s %s", later.Error, later.LaunchNote)
				require(launcher.handle(action{Action: "steam-status", Stamp: first.Stamp}).SteamReady, "status failed")
			default:
				require(!later.SteamReady && bytes.Equal(before, get(cfg, 4096)), "unexpected configuration change")
			}
		})
	}
}
