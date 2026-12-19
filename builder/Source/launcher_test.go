//go:build player && linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func launchFixture(t *testing.T) (string, tree) {
	t.Helper()
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_DESKTOP", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	root := filepath.Join(t.TempDir(), "Sid Meier's Civilization V")
	for _, p := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe", "Assets/DLC/Expansion/Expansion1.Civ5Pkg", "Assets/DLC/Expansion/CvGameCore_Expansion1.dll", "Assets/DLC/Expansion2/Expansion2.Civ5Pkg", "Assets/DLC/Expansion2/CvGameCore_Expansion2.dll", "Assets/DLC/DLC_01/Official"} {
		name := filepath.Join(root, p)
		check(os.MkdirAll(filepath.Dir(name), 0755))
		save(name, []byte("untouched"))
	}
	files := tree{descriptor: pkg(), "Mods/Units/test.lua": []byte("active"), "CvGameCore_Expansion2.dll": []byte("DLL")}
	return root, files
}
func setupFixture(t *testing.T) (string, tree) {
	g, f := launchFixture(t)
	deploy(g, f, profile, false, true)
	s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile}
	v := s.inspect(g)
	require(v.Match && !v.LauncherReady, "expected prior Test 5 installation")
	v = s.handle(action{Action: "launcher", Game: g, Stamp: v.Stamp})
	require(v.LauncherReady && v.Match && v.Error == "", "install failed %s %s", v.LaunchNote, v.Error)
	require(exists(filepath.Join(os.Getenv("TEST_DESKTOP"), "Civilization 5 Ultimate.lnk")), "no link")
	return g, f
}
func choose(g, what string) status {
	s := welcomeScreen{Game: g, launcher: true, steamArgs: []string{filepath.Join(g, "CivilizationV.exe")}}
	start := s.handle(action{Action: "start"})
	return s.handle(action{Action: what, Stamp: start.Stamp})
}
func TestLauncherCycle(t *testing.T) {
	g, f := setupFixture(t)
	for i := 0; i < 4; i++ {
		for _, mode := range []string{"standard", "standard", "ultimate", "ultimate"} {
			r := choose(g, mode)
			require(r.Error == "", "%s", r.Error)
			require(exists(pathInGame(g)) == (mode == "ultimate") && exists(parkedPack(g)) == (mode == "standard"), "wrong state")
			validateInstalled(g, f)
		}
	}
	require(string(get(filepath.Join(g, "Assets/DLC/DLC_01/Official"), 80)) == "untouched", "unrelated DLC modified")
}
func TestLauncherUninstall(t *testing.T) {
	for _, park := range []bool{true, false} {
		g, f := launchFixture(t)
		old := tree{descriptor: pkg(), "Mods/old.txt": []byte("original")}
		writeTree(pathInGame(g), old)
		s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile, loggingOff: true}
		v := s.handle(action{Action: "install", Stamp: s.inspect(g).Stamp, Game: g})
		require(v.Match && v.LauncherReady, "failed to install %s %s", v.Error, v.LaunchNote)
		prev, _ := lastTransaction(filepath.Dir(parkedPack(g)))
		logs := archiveFolder()
		check(os.MkdirAll(logs, 0755))
		save(filepath.Join(logs, "keep.txt"), []byte("keep"))
		if park {
			require(choose(g, "standard").Error == "", "parking failed")
		}
		r := choose(g, "uninstall")
		require(r.Error == "" && !r.Match && !exists(parkedPack(g)) && !exists(pathInGame(g)), "uninstall failed %s", r.Error)
		require(strings.Contains(r.LaunchNote, "off") && exists(filepath.Join(logs, "keep.txt")), "log settings %v", r.LaunchNote)
		d, _ := lastTransaction(filepath.Dir(parkedPack(g)))
		require(digest(readTree(filepath.Join(d, "retired"))) == digest(f) && digest(readTree(filepath.Join(prev, "previous"))) == digest(old), "backup mismatch")
		require(choose(g, "standard").Error == "" && choose(g, "ultimate").Error != "", "uninstalled launch")
		deploy(g, f, profile, false, true)
		require(choose(g, "ultimate").Error == "", "reinstall")
	}
}
func TestLauncherUpdates(t *testing.T) {
	g, f := setupFixture(t)
	require(choose(g, "standard").Error == "", "park")
	n := tree{descriptor: pkg(), "Mods/New/unit": []byte("new")}
	deploy(g, n, profile, false, true)
	validateInstalled(g, n)
	require(!exists(parkedPack(g)) && choose(g, "standard").Error == "", "update")
	deploy(g, nil, "", true, true)
	validateInstalled(g, f)
	require(exists(pathInGame(g)) && !exists(parkedPack(g)), "restore")
}
func TestLauncherGuards(t *testing.T) {
	for _, k := range []string{"tamper", "playing", "busy", "duplicate", "both", "failedSteam", "stale", "wrongAction", "symlink"} {
		t.Run(k, func(t *testing.T) {
			g, _ := setupFixture(t)
			s := welcomeScreen{Game: g, launcher: true}
			a := action{Action: "standard", Stamp: inspectModes(g).Stamp}
			switch k {
			case "tamper":
				save(filepath.Join(pathInGame(g), "changed"), []byte("extra"))
			case "playing":
				t.Setenv("TEST_GAME_RUNNING", "yes")
			case "busy":
				directory(filepath.Join(g, "Civ5PackBackups", "in-progress"))
			case "duplicate":
				directory(filepath.Join(g, "Assets", "Maps"))
				writeTree(filepath.Join(g, "Assets", "Maps", pack), tree{descriptor: pkg(), "Mods/old": []byte("old")})
			case "both":
				directory(parkedPack(g))
			case "failedSteam":
				t.Setenv("TEST_STEAM_FAIL", "yes")
			case "stale":
				a.Stamp = "old"
			case "wrongAction":
				a.Action = "restore"
			case "symlink":
				check(os.Symlink(t.TempDir(), parkedPack(g)))
			}
			v := s.handle(a)
			require(v.Error != "" && exists(pathInGame(g)) && !s.launched && !exists(ticketPath(g)), "guard %s", k)
		})
	}
}
func TestLauncherSteam(t *testing.T) {
	g, _ := setupFixture(t)
	for _, n := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe"} {
		a := verifyTarget(g, []string{"--steam", filepath.Join(g, n), "-test argument"})
		require(len(a) == 2 && a[1] == "-test argument", "arguments lost")
	}
	for _, q := range []string{"cmd.exe", "../CivilizationV.exe", appPath(g)} {
		func() {
			defer func() { require(recover() != nil, "invalid command allowed") }()
			verifyTarget(g, []string{"--steam", q})
		}()
	}
	s := welcomeScreen{Game: g, launcher: true}
	log := filepath.Join(t.TempDir(), "command")
	t.Setenv("TEST_COMMAND_LOG", log)
	v := s.handle(action{Action: "standard", Stamp: inspectModes(g).Stamp})
	require(v.Error == "" && pending(g) && s.launched, "Steam handoff %s", v.Error)
	require(s.handle(action{Action: "ultimate"}).Error != "", "repeated order")
	cmd := verifyTarget(g, []string{"--steam", "CivilizationV_DX11.exe"})
	d := useTicket(g, cmd)
	require(d != nil && <-d == nil && useTicket(g, cmd) == nil && string(get(log, 1024)) == cmd[0], "handoff replay")
	save(ticketPath(g), []byte("expired"))
	past := time.Now().Add(-time.Minute)
	check(os.Chtimes(ticketPath(g), past, past))
	require(!pending(g) && useTicket(g, cmd) == nil, "expired request")
}
func TestLauncherPreview(t *testing.T) {
	if os.Getenv("LAUNCH_PREVIEW") == "" {
		t.Skip()
	}
	g, f := setupFixture(t)
	fmt.Println("PREVIEW", g)
	os.Args = os.Args[:1]
	runScreen(f, profile, g, "Civilization 5 Ultimate", nil, false, true)
}

func TestLauncherExistingNoReceipt(t *testing.T) {
	g, f := launchFixture(t)
	writeTree(pathInGame(g), f)
	s := welcomeScreen{Game: g, Files: f, Sum: digest(f), Label: profile}
	v := s.inspect(g)
	require(v.Match && !v.Restore, "manual pack should match")
	r := s.handle(action{Action: "launcher", Stamp: v.Stamp, Game: g})
	require(r.LauncherReady && choose(g, "standard").Error == "", "manual adoption")
	require(s.inspect(g).Parked && s.inspect(g).Match, "parked manual check")
	r = s.handle(action{Action: "restore", Stamp: s.inspect(g).Stamp, Game: g})
	require(r.Error == "" && !exists(parkedPack(g)) && !exists(pathInGame(g)), "restore manual %s", r.Error)
}

func TestFullLauncherPreview(t *testing.T) {
	if os.Getenv("FULL_PREVIEW") == "" {
		t.Skip()
	}
	g, _ := launchFixture(t)
	desktop := os.Getenv("TEST_DESKTOP")
	oldLink := filepath.Join(desktop, "Sid Meier's Civilization V.url")
	updatedLink := filepath.Join(desktop, "Sid Meier's Civilization V.lnk")
	original := []byte("[InternetShortcut]\r\nURL=steam://rungameid/8930\r\nIconIndex=0\r\n")
	save(oldLink, original)
	_, programs, _ := fixtureMenu(t)
	normal := filepath.Join(programs, "Steam", "Sid Meier's Civilization V.url")
	redirected := filepath.Join(programs, "Steam", "Sid Meier's Civilization V.lnk")
	save(normal, original)
	cfg := steamFixture(t, "")
	initial := get(cfg, 4096)
	open := os.Getenv("OPEN_PREVIEW") != ""
	if open {
		t.Setenv("TEST_STEAM_RUNNING", "yes")
	}
	data := get(os.Getenv("FULL_PREVIEW"), 160<<20)
	b := embedded(data)
	f := unpack(b, kind(b))
	makeMenus(g)
	if !open {
		deploy(g, setupMenus(g, f), kind(b), false, true)
	}
	os.Args = os.Args[:1]
	runScreen(f, kind(b), g, installerName(data, b), nil, false, false)
	require(launcherInstalled(g), "Installer did not add launcher")
	require(!exists(normal) && !exists(redirected) && launcherTarget(g, filepath.Join(programs, chooserLink)), "Start menu did not connect")
	require(!exists(oldLink) && !exists(updatedLink) && launcherTarget(g, filepath.Join(desktop, chooserLink)), "missing desktop redirection")
	if open {
		require(string(initial) == string(get(cfg, 4096)), "wrote live settings")
		t.Setenv("TEST_STEAM_RUNNING", "")
	} else {
		require(readSteamField(get(cfg, 4096)).value == steamOption(g), "not connected")
	}
	require(inspectModes(g).Match && !inspectModes(g).Parked, "not active")
	runScreen(nil, "", g, "", nil, false, true)
	require(!exists(updatedLink) && string(get(oldLink, 4096)) == string(original), "original desktop shortcut not restored")
	require(!exists(redirected) && string(get(normal, 4096)) == string(original) && !exists(filepath.Join(programs, chooserLink)), "Start shortcut not restored")
	fmt.Println("PASS original Steam Start menu and desktop shortcuts restored after launcher uninstall")
}
func makeMenus(root string) {
	for _, rel := range []string{"Multiplayer/StagingRoom.xml", "Multiplayer/GameSetup/MPGameSetupScreen.xml", "GameSetup/AdvancedSetup.xml", "Multiplayer/GameSetup/MPGameOptions.lua", "GameSetup/AdvancedSetup.lua"} {
		p := filepath.Join(root, "Assets/UI/FrontEnd", rel)
		check(os.MkdirAll(filepath.Dir(p), 0755))
		content := `<Context><Stack ID="GameOptionsStack" /></Context>`
		if filepath.Ext(rel) == ".lua" {
			content = "function CanEditGameOptions() return true end\nfunction SendGameOptionChanged() end\nfunction RefreshGameOptions() end\nfunction RefreshCheckBoxGameOptions() end"
		}
		save(p, []byte(content))
	}
}
