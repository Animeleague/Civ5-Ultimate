//go:build player

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed launch.html
var launcherPage []byte

const appName = "Play Civ V.exe"

func appFolder(g string) string   { return filepath.Join(g, "Civ5Ultimate") }
func appPath(g string) string     { return filepath.Join(appFolder(g), appName) }
func steamOption(g string) string { return launchOption(steamPath(g)) }

func verifyTarget(g string, args []string) []string {
	if len(args) == 0 {
		return nil
	}
	require(len(args) >= 2 && args[0] == "--steam", "Use the launcher shortcut or the exact Steam launch option.")
	p := filepath.Clean(args[1])
	if !filepath.IsAbs(p) {
		p = filepath.Join(g, p)
	}
	name := filepath.Base(p)
	require(strings.EqualFold(filepath.Dir(p), g), "Steam selected a different game folder. Check the launch option.")
	for _, ok := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe"} {
		if strings.EqualFold(name, ok) {
			st, e := os.Lstat(p)
			check(e)
			require(st.Mode().IsRegular(), "Unexpected game executable.")
			return append([]string{p}, args[2:]...)
		}
	}
	panic("Unknown Steam command. Choose Civ V DirectX 9, DirectX 10/11 or Touch in Steam.")
}

func withPackLock(g string, fn func()) {
	shelf := filepath.Dir(parkedPack(g))
	directory(shelf)
	lock := filepath.Join(shelf, "in-progress")
	require(os.Mkdir(lock, 0755) == nil, "Setup or another launch is in progress. Close Civ V and retry.")
	defer os.Remove(lock)
	require(!playing(), "Close Civilization V before changing modes.")
	fn()
}

// The installer owns only its recognised pack. Never switch an arbitrary DLC.
func inspectModes(g string) (v status) {
	g = cleanGame(g)
	v.Game = g
	v.Edition = steamOption(g)
	require(!playing(), "Close Civilization V, then try again.")
	require(len(extraPacks(g)) == 0, "Extra multiplayer pack found. Run setup to review it first.")
	source := installedPack(g)
	v.Parked = source == parkedPack(g)
	if exists(source) {
		files := readTree(source)
		ensureSingle(files)
		sum := digest(files)
		shelf := filepath.Dir(parkedPack(g))
		_, rec := lastTransaction(shelf)
		require(rec.After == sum, "Pack files have changed. Run the installer to verify them. No files were moved.")
		v.Count = len(files)
		v.FoundationCover = isFoundationCover(files)
		v.MatchCode = gameCode(files)
		v.Match = true
		v.Stamp = hash([]byte(fmt.Sprint(sum, "/", v.Parked)))
	} else {
		_, rec := lastTransaction(filepath.Dir(parkedPack(g)))
		require(rec.After == "", "Ultimate is missing. Run setup before playing multiplayer.")
		v.Stamp = "standard-only"
	}
	v.Ready = true
	return
}

func setMode(g string, v status, ultimate bool, start func()) {
	require(!ultimate || v.Match, "Install Ultimate before playing this mode.")
	if ultimate {
		checkExpansions(g)
	}
	require(!playing(), "Civilization V is running.")
	if v.Match && ultimate == v.Parked {
		from, to := pathInGame(g), parkedPack(g)
		if ultimate {
			from, to = to, from
		}
		shift(from, to)
		defer func() {
			if x := recover(); x != nil {
				if !playing() {
					shift(to, from)
				}
				panic(x)
			}
		}()
		after := inspectModes(g)
		require(after.Match && after.Parked != ultimate, "The pack could not be verified after switching.")
	}
	require(!playing(), "Civilization V is already running.")
	start()
}

// Keep the retired payload for recovery, never restore an older pack as
// part of uninstall. A completed removal is a transaction boundary.
func removeUltimate(g string, v status) {
	require(v.Match, "Ultimate has already been removed.")
	shelf := filepath.Dir(parkedPack(g))
	now := time.Now().UTC()
	dir := filepath.Join(shelf, now.Format("20060102-150405-")+fmt.Sprintf("%09d", now.Nanosecond()))
	check(os.Mkdir(dir, 0755))
	b, e := json.Marshal(record{Label: "Ultimate removed"})
	check(e)
	save(filepath.Join(dir, "pending.json"), b)
	src := installedPack(g)
	require(!playing(), "Close Civilization V first.")
	switchPack(src, filepath.Join(dir, "retired"), "", "", func() {
		shift(filepath.Join(dir, "pending.json"), filepath.Join(dir, "receipt.json"))
	})
}

func (s *welcomeScreen) launchAction(a action) (v status) {
	require(!s.launched, "Steam has already been asked to start the game.")
	g := s.Game
	if a.Action == "start" {
		return inspectModes(g)
	}
	if a.Action == "folder" {
		openLauncherFolder(g)
		return inspectModes(g)
	}
	if a.Action == "steam-status" || a.Action == "connect-steam" {
		withPackLock(g, func() {
			require(!pending(g), "Wait for Steam to finish starting.")
			v = inspectModes(g)
			require(a.Stamp != "" && a.Stamp == v.Stamp && v.Match && !v.Parked, "Check the active Ultimate pack before connecting Steam.")
			require(chooserAvailable(g), "Run setup to repair the launcher before connecting Steam.")
			op := "check"
			if a.Action == "connect-steam" {
				op = "connect"
			}
			v.SteamReady, v.LaunchNote = steamLink(g, op)
			if v.SteamReady {
				v.LaunchNote = "Connected. Steam Play and Steam shortcuts open the chooser."
			} else if steamRunning() {
				v.LaunchNote = "You can play now. To add the chooser to Steam Play, click Connect Steam when Steam is closed."
			} else if v.LaunchNote == "" {
				v.LaunchNote = "Add this chooser to Steam Play and your Steam shortcuts. Your game files stay as they are."
			}
		})
		return v
	}
	require(a.Action == "ultimate" || a.Action == "standard" || a.Action == "uninstall", "Unknown launcher option.")
	withPackLock(g, func() {
		require(!pending(g), "Steam is starting. Wait for it to finish before changing modes.")
		v = inspectModes(g)
		require(a.Stamp != "" && a.Stamp == v.Stamp, "Game files changed. Check again before continuing.")
		if a.Action == "uninstall" {
			removeUltimate(g, v)
			v = inspectModes(g)
			_, msg := steamLink(g, "remove")
			v.LaunchNote = syncOptional(func() string { return configureAuto(false) }) + " " + msg + shortcutChanges(g, true)
			return
		}
		setMode(g, v, a.Action == "ultimate", func() { s.startGame(g) })
		s.launched = true
		v.LaunchNote = "Steam launch requested."
	})
	return
}

// A Steam shortcut may invoke this launcher again through %command%.
// A short-lived, single-use ticket avoids asking twice for the same launch.
func ticketPath(g string) string { return filepath.Join(appFolder(g), "steam.pending") }
func pending(g string) bool {
	p := ticketPath(g)
	st, e := os.Lstat(p)
	if os.IsNotExist(e) {
		return false
	}
	check(e)
	require(st.Mode().IsRegular(), "Unexpected Steam hand-off file.")
	age := time.Since(st.ModTime())
	return age >= 0 && age < 30*time.Second
}
func (s *welcomeScreen) startGame(g string) {
	v := inspectModes(g)
	if v.Parked {
		s.restoreStamp = v.Stamp
	}
	if len(s.steamArgs) > 0 {
		s.done = runGame(g, s.steamArgs)
		return
	}
	p := ticketPath(g)
	require(!pending(g), "Steam is still starting. Please wait a moment.")
	if exists(p) {
		check(os.Remove(p))
	}
	s.handoff = fmt.Sprintf("%s/%d", v.Stamp, time.Now().UnixNano())
	save(p, []byte(s.handoff))
	defer func() {
		if x := recover(); x != nil {
			os.Remove(p)
			panic(x)
		}
	}()
	steamPlay()
	s.pendingGame = g
}
func useTicket(g string, args []string) (done <-chan error) {
	if len(args) == 0 || !pending(g) {
		return
	}
	stamp := ""
	// A Steam child can arrive before ShellExecute returns.
	for i := 0; i < 50 && exists(filepath.Join(g, "Civ5PackBackups", "in-progress")); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	withPackLock(g, func() {
		if !pending(g) {
			return
		}
		p := ticketPath(g)
		value := string(get(p, 128))
		v := inspectModes(g)
		require(strings.HasPrefix(value, v.Stamp+"/"), "The selected mode changed while Steam was starting.")
		if v.Parked {
			stamp = v.Stamp
		}
		// Claim ownership before the game becomes visible to the desktop watcher.
		check(os.Remove(p))
		defer func() {
			if x := recover(); x != nil {
				if v.Parked && !playing() {
					setMode(g, inspectModes(g), true, func() {})
				}
				panic(x)
			}
		}()
		done = runGame(g, args)
	})
	return watchChild(g, stamp, done)
}

func launcherInstalled(g string) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	if len(launcherImage) == 0 || !exists(appPath(g)) {
		return false
	}
	expectDir(appFolder(g))
	return bytes.Equal(get(appPath(g), 64<<20), launcherImage) && bytes.Equal(get(steamPath(g), 64<<20), launcherImage)
}
func (v *status) provisionLauncher(t tree, connect bool) {
	defer func() {
		if x := recover(); x != nil {
			v.LaunchNote = "Launcher setup needs attention. " + fmt.Sprint(x) + " " + v.LaunchNote
		}
	}()
	g := v.Game
	withPackLock(g, func() {
		require(len(launcherImage) > 0, "Launcher files missing.")
		validateInstalled(g, t)
		directory(appFolder(g))
		require(!pending(g), "Wait for Steam to finish starting.")
		installEntries(g, moveLink, launcherProcess)
		require(launcherInstalled(g), "Another Play Civ V.exe exists. Keep it safe and check the Civ5Ultimate folder.")
		_, rec := lastTransaction(filepath.Dir(parkedPack(g)))
		if rec.After != digest(t) {
			// Register an already matching, manually installed pack. No prior
			// transaction is claimed as its backup.
			now := time.Now().UTC()
			d := filepath.Join(filepath.Dir(parkedPack(g)), now.Format("20060102-150405-")+fmt.Sprintf("%09d", now.Nanosecond()))
			check(os.Mkdir(d, 0755))
			info, e := json.Marshal(record{After: digest(t), Label: "Verified existing pack"})
			check(e)
			save(filepath.Join(d, "pending.json"), info)
			shift(filepath.Join(d, "pending.json"), filepath.Join(d, "receipt.json"))
		}
		m := inspectModes(g)
		require(m.Match, "The installed pack could not be verified.")
		if m.Parked {
			setMode(g, m, true, func() {})
			v.Parked = false
		}
		v.LauncherReady = true
		v.LaunchNote = "Ultimate active. Use the Civilization 5 Ultimate desktop shortcut."
		if connect {
			v.SteamReady, v.LaunchNote = steamLink(g, "setup")
		}
		v.LaunchNote += shortcutChanges(g, false)
	})
}
