//go:build player

package main

import (
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed welcome.html
var welcome []byte

//go:embed cover.png
var cover []byte

type welcomeScreen struct {
	launcher                             bool
	launched                             bool
	steamArgs                            []string
	done                                 <-chan error
	pendingGame, restoreStamp, handoff   string
	viewed                               atomic.Bool
	loggingOff                           bool
	Host, Key, Game, Label, Sum, Edition string
	Maps                                 tree
	skipMaps                             bool
	Files, prepared                      tree
	mu                                   sync.Mutex
	last                                 atomic.Int64
	stop                                 chan struct{}
	once                                 sync.Once
}
type status struct {
	MatchCode                                         string
	MapCodes                                          []string
	FoundationCover, UpdateLauncher                   bool
	Parked, SteamReady, LauncherReady                 bool
	LaunchNote                                        string
	ExtraPaths                                        []string
	reviewed                                          map[string]string
	loggingOff                                        bool
	LogDefault, Repair                                bool
	OldLogs                                           int
	LogStamp                                          string
	SyncNote, SyncFile, SyncData                      string
	SyncOn                                            bool
	Game, Error, Stamp, Edition                       string
	Features                                          []feature
	Maps                                              []string
	OnlyMaps, MapsReady, MapsSkipped                  bool
	Count, Backups                                    int
	GameOK, Gods, Brave, Ready, Match, Restore, Prior bool
}
type action struct {
	Action, Game, Stamp, DeleteStamp string
	Support                          reportOptions
}

func cleanGame(p string) string {
	p = strings.Trim(strings.TrimSpace(p), "\"")
	require(filepath.IsAbs(p) && !strings.HasPrefix(p, `\\`) && !strings.HasPrefix(p, "//"), "Choose a local Civilization V game folder.")
	return validGame(p)
}

// Read only. Use the R3 checker again at commit, even if all icons are green.
func (s *welcomeScreen) inspect(p string) (v status) {
	defer func() {
		if x := recover(); x != nil {
			v.Error = fmt.Sprint(x)
			v.Ready = false
			v.Restore = false
		}
	}()
	v.loggingOff = s.loggingOff
	defer v.logOptions()
	v.Maps = mapTitles(s.Maps)
	v.MapsSkipped = s.skipMaps
	v.Edition = s.Edition
	v.FoundationCover = isFoundationCover(s.Files)
	v.Game = p
	v.Count = len(s.Files)

	for _, k := range names(s.Files) {
		f := strings.Split(k, "/")
		if len(f) == 3 && f[0] == "Mods" && strings.HasSuffix(strings.ToLower(k), ".modinfo") {
			v.Features = append(v.Features, readFeature(f[1], s.Files[k]))
		}
	}
	if p == "" {
		v.Error = "Choose the folder containing CivilizationV.exe or CivilizationV_DX11.exe."
		return
	}
	g := cleanGame(p)
	v.Game = g
	v.GameOK = true
	v.Gods, v.Brave = true, true
	func() {
		defer func() {
			if x := recover(); x != nil {
				e := fmt.Sprint(x)
				v.Gods = !strings.Contains(e, "Gods & Kings")
				v.Brave = !strings.Contains(e, "Brave New World")
				v.Error = e
			}
		}()
		checkExpansions(g)
	}()
	if v.Error != "" {
		return
	}
	require(!playing(), "Close Civilization V, then check again.")
	s.prepared = setupMenus(g, s.Files)
	v.Count = len(s.prepared)
	expected := digest(s.prepared)
	shelf := filepath.Join(g, "Civ5PackBackups")
	var prev string
	var rec record
	if exists(shelf) {
		expectDir(shelf)
		require(!exists(filepath.Join(shelf, "in-progress")), "Another installation is active or was interrupted. Check Civ5PackBackups before continuing.")
		prev, rec = lastTransaction(shelf)
	}
	var old string
	source := installedPack(g)
	v.Parked = source != pathInGame(g)
	if exists(source) {
		current := readTree(source)
		ensureSingle(current)
		old = digest(current)
		if v.Parked {
			require(rec.After == old, "Disabled pack has changed. Check Civ5PackBackups before continuing.")
		}
		v.Backups++
	}
	copies := extraPacks(g)
	v.reviewed = copies
	paths := copies
	if old == expected && len(copies) == 0 && rec.After == expected {
		paths = rec.Copies
	}
	for key := range paths {
		v.ExtraPaths = append(v.ExtraPaths, copyLocation(key))
	}
	slices.Sort(v.ExtraPaths)
	v.Backups += len(copies)
	var missing tree
	if !s.skipMaps {
		missing = missingMaps(s.Maps)
	}
	v.MapsReady = !s.skipMaps && len(s.Maps) > 0 && len(missing) == 0
	v.Match = old == expected && len(copies) == 0
	v.OnlyMaps = v.Match && len(missing) > 0
	if v.OnlyMaps {
		v.Match = false
		v.Backups = 0
	}
	v.Restore = v.Match && prev != "" && rec.After == expected
	v.Prior = rec.Before != "" || len(rec.Copies) > 0
	if v.Match {
		v.MatchCode = gameCode(s.prepared)
		if v.MapsReady {
			v.MapCodes = mapCodes(s.Maps)
		}
		v.LauncherReady = launcherInstalled(g)
		v.UpdateLauncher = !v.LauncherReady && exists(appPath(g))
		if v.LauncherReady {
			v.SteamReady, _ = steamLink(g, "check")
		}
	}
	state, e := json.Marshal([]any{g, v.Parked, old, copies, prev, rec, expected, s.skipMaps, digest(missing)})
	check(e)
	v.Stamp = hash(state)
	v.Ready = true
	return
}
func (s *welcomeScreen) handle(a action) (v status) {
	defer func() {
		if x := recover(); x != nil {
			v.Error = fmt.Sprint(x)
			v.Ready = false
			v.Restore = false
		}
	}()
	if s.launcher {
		return s.launchAction(a)
	}
	if strings.HasPrefix(a.Action, "sync-") {
		return s.syncTools(a)
	}
	op, localOnly := strings.CutSuffix(a.Action, "-local")
	a.Action = op
	a.Action, s.skipMaps = strings.CutSuffix(a.Action, "-dlc")
	recordSync := a.Action == "install-log" || a.Action == "apply-log"
	if a.Action == "apply-log" {
		a.Action = "apply"
	} else if recordSync {
		a.Action = "install"
	}

	switch a.Action {
	case "start":
		if s.Game == "" {
			list := detectedGames()
			if len(list) == 1 {
				s.Game = list[0]
			}
		}
		return s.inspect(s.Game)
	case "pick":
		if p := pickFolder(); p != "" {
			a.Game = p
		}
		return s.inspect(a.Game)
	case "check":
		return s.inspect(a.Game)
	case "install", "restore", "apply", "launcher":
		v = s.inspect(a.Game)
		if !v.Ready {
			return v
		}
		require(a.Stamp != "" && a.Stamp == v.Stamp, "The installation has changed. Check the folder again.")
		if a.DeleteStamp != "" {
			require(v.OldLogs > 0 && a.DeleteStamp == v.LogStamp, "The recordings changed. Review the count again.")
		}
		if a.Action == "apply" || a.Action == "launcher" {
			require(v.Match, "Check the installed pack first.")
			if a.Action == "apply" {
				v.applyLogs(recordSync, a.DeleteStamp, false)
			}
			v.provisionLauncher(s.prepared, !localOnly)
			if v.LauncherReady {
				fresh := s.inspect(v.Game)
				v.Stamp = fresh.Stamp
				v.Restore = fresh.Restore
			}
			return v
		}
		if a.Action == "restore" {

			require(v.Restore, "No matching backup for this pack.")
			validateInstalled(v.Game, s.prepared)
			deploy(v.Game, nil, "", true, true)
			v.LaunchNote = shortcutChanges(v.Game, true)
			_, message := steamLink(v.Game, "remove")
			v.LaunchNote += " " + message
			v.SyncNote = syncOptional(func() string { return configureAuto(false) })
			v.Restore = false
			v.Ready = false
			v.Match = false
			return v
		}
		require(!v.Match, "This pack is already installed.")
		maps := s.Maps
		if s.skipMaps {
			maps = nil
		}
		deployReviewed(v.Game, s.prepared, s.Label, false, true, maps, v.reviewed)
		v = s.inspect(v.Game)
		if v.Match {
			v.applyLogs(recordSync, a.DeleteStamp, true)
			v.provisionLauncher(s.prepared, !localOnly)
			if v.LauncherReady {
				fresh := s.inspect(v.Game)
				v.Stamp = fresh.Stamp
				v.Restore = fresh.Restore
			}
		}
		return v
	}
	panic("Unknown option")
}
func (s *welcomeScreen) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'; img-src 'self' data:; connect-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; base-uri 'none'; form-action 'none'")
	if r.Host != s.Host {
		http.Error(w, "Forbidden", 403)
		return
	}
	if r.Method == "GET" {
		switch r.URL.Path {
		case "/":
			h.Set("Content-Type", "text/html; charset=utf-8")
			if s.launcher {
				s.viewed.Store(true)
				w.Write(supportPage(launcherPage))
			} else {
				w.Write(supportPage(welcome))
			}
		case "/cover.png":
			h.Set("Content-Type", "image/png")
			w.Write(cover)
		default:
			http.NotFound(w, r)
		}
		return
	}
	if r.Method != "POST" || r.URL.Path != "/action" || r.Header.Get("Origin") != "http://"+s.Host || r.Header.Get("X-Setup") != s.Key {
		http.Error(w, "Forbidden", 403)
		return
	}
	var a action
	limit := int64(16384)
	if r.Header.Get("X-Sync-Compare") == "1" {
		limit = 56 << 20
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, limit)).Decode(&a) != nil {
		http.Error(w, "Invalid request", 400)
		return
	}
	if limit > 16384 && a.Action != "sync-compare" {
		http.Error(w, "Expected sync exports", 400)
		return
	}
	s.last.Store(time.Now().Unix())
	h.Set("Content-Type", "application/json")
	if a.Action == "ping" {
		w.Write([]byte("{}"))
		return
	}
	if !s.mu.TryLock() {
		http.Error(w, "Busy", 409)
		return
	}
	defer s.mu.Unlock()
	defer func() { s.last.Store(time.Now().Unix()) }()
	if a.Action == "exit" {

		w.Write([]byte("{}"))
		s.once.Do(func() { close(s.stop) })
		return
	}
	select {
	case <-s.stop:
		http.Error(w, "Closed", 410)
		return
	default:
	}
	tool := "Player setup"
	if s.launcher {
		tool = "Launcher"
	}
	if handleSupport(w, a.Action, a.Support, s.Game, tool) {
		return
	}
	json.NewEncoder(w).Encode(s.handle(a))
	if s.launched {
		s.once.Do(func() { close(s.stop) })
	}
}
func runWelcome(t tree, label, game, edition string, maps tree, loggingDefault bool) {
	runScreen(t, label, game, edition, maps, loggingDefault, false)
}
func runScreen(t tree, label, game, edition string, maps tree, loggingDefault, launcher bool) {
	var wrapped []string
	if launcher {
		wrapped = verifyTarget(game, os.Args[1:])
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil && len(wrapped) > 0 {
		defaultGame(game, wrapped)
		return
	}
	check(e)
	defer ln.Close()
	key := make([]byte, 32)
	_, e = rand.Read(key)
	check(e)
	s := &welcomeScreen{launcher: launcher, loggingOff: !loggingDefault, Maps: maps, Edition: edition, Host: ln.Addr().String(), Key: hex.EncodeToString(key), Game: game, Files: t, Label: label, Sum: digest(t), stop: make(chan struct{})}
	if launcher {
		s.steamArgs = wrapped
	}
	s.last.Store(time.Now().Unix())
	srv := http.Server{Handler: s, ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(ln) }()
	opened := false
	func() {
		defer func() {
			if x := recover(); x != nil && len(wrapped) == 0 {
				panic(x)
			}
		}()
		showScreen("http://"+s.Host+"/#"+s.Key, launcher)
		opened = true
	}()
	if !opened {
		srv.Close()
		defaultGame(game, wrapped)
		return
	}
	started := time.Now()
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-s.stop:
			check(srv.Shutdown(context.Background()))
			s.finishLaunch()
			return
		case err := <-failed:
			check(err)
			return
		case <-tick.C:
			if len(wrapped) > 0 && !s.viewed.Load() && time.Since(started) > 25*time.Second {
				check(srv.Shutdown(context.Background()))
				if !s.viewed.Load() {
					defaultGame(game, wrapped)
				} else {
					s.finishLaunch()
				}
				return
			}
			if time.Now().Unix()-s.last.Load() > 180 && s.mu.TryLock() {
				idle := time.Now().Unix()-s.last.Load() > 180
				if idle {
					s.once.Do(func() { close(s.stop) })
				}
				s.mu.Unlock()
			}
		}
	}
}
