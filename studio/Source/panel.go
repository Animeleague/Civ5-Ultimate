//go:build !player

package main

import (
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"

	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed panel.html
var page []byte

//go:embed cover.png
var panelCover []byte

var panelMode bool

type item struct {
	ID, Name, Issue     string
	Version             int
	DLLs, Claims, Needs []string
	GameDLL             bool
	Feature             feature
}
type request struct {
	LoggingDefault                                        *bool
	Action, Input, Out, Game, Revision, DLCName, Expected string

	Selected, MapIDs []string
	MapRoot          string
}
type session struct {
	host, token, input, out, game, lastDir, edition string
	active                                          *job
	restoreLog                                      bool
	mapRoot                                         string
	mapIDs                                          []string
	saved                                           []string

	mu   sync.Mutex
	last atomic.Int64
	done chan struct{}
	once sync.Once
}

func tidy(v string) string {
	v = strings.Trim(strings.TrimSpace(v), "\"")
	if v == "" {
		return ""
	}
	require(filepath.IsAbs(v) && !strings.HasPrefix(v, "\\\\") && !strings.HasPrefix(v, "//"), "Choose a local folder with a full path.")
	return filepath.Clean(v)
}
func newPanel(input, out, game string) *session {
	exe, e := os.Executable()
	check(e)
	if out == "" {
		out = filepath.Join(filepath.Dir(exe), "Builds")
	}
	if game == "" {
		c := detectedGames()
		if len(c) == 1 {
			game = c[0]
		}
	}
	if input != "" {
		input, e = filepath.Abs(input)
		check(e)
	}
	token := make([]byte, 32)
	_, e = rand.Read(token)
	check(e)
	s := &session{input: input, out: out, game: game, token: hex.EncodeToString(token), done: make(chan struct{})}
	if input == "" {
		s.input = filepath.Join(filepath.Dir(exe), "Mods")
	}
	s.mapRoot = filepath.Join(filepath.Dir(exe), "MapPacks")
	s.last.Store(time.Now().Unix())
	return s
}
func inspectMod(m source) (issue string) {
	defer func() {
		if e := recover(); e != nil {
			issue = fmt.Sprint(e)
		}
	}()
	inspectGeneral(m)
	return ""
}
func identity(ms []source) string {
	var list []string
	for _, m := range ms {
		list = append(list, m.ID+":"+m.Hash+":"+digest(m.Files))
	}
	return hash([]byte(strings.Join(list, "|")))
}
func (s *session) evaluate(q request) any {
	in, out := tidy(q.Input), tidy(q.Out)
	game := ""
	if q.Action == "prepare" || q.Action == "build" {
		game = tidy(q.Game)
	}
	require(in != "", "Choose your mod downloads folder.")
	x := scan(in)
	require(x.base == nil, "Remove the compiled ZIP from this folder. Choose individual mod sources.")
	sort.Slice(x.mods, func(i, j int) bool { return x.mods[i].Name < x.mods[j].Name })
	revision := identity(x.mods)
	rows := []item{}
	ids := map[string]bool{}
	picked := []source{}
	for _, id := range q.Selected {
		ids[id] = true
	}
	for _, m := range x.mods {
		issue := inspectMod(m)
		dlls, core := dllDetails(m)
		var claims []string
		if issue == "" {
			claims = claimsFor(m)
		}
		rows = append(rows, item{Needs: dependencyIDs(m), Claims: claims, ID: m.ID, Name: m.Name, Issue: issue, Version: m.Version, Feature: readFeature(m.Name, m.Meta), DLLs: dlls, GameDLL: core})
		if ids[m.ID] {
			picked = append(picked, m)
		}
	}
	res := map[string]any{"mods": rows, "revision": revision}
	if q.Action == "scan" {
		return res
	}
	checkSelection(rows, ids)
	name := editionName(q.DLCName)
	maps := selectedMaps(q.MapRoot, q.MapIDs)
	require(revision == q.Revision, "Source files changed. Rescan before preparing a build.")
	require(len(picked) > 0 && len(picked) == len(q.Selected), "Select one or more available mods.")
	require(out != "", "Choose an output folder.")
	rel, e := filepath.Rel(in, out)
	require(e != nil || !filepath.IsLocal(rel), "Choose an output folder outside your mod sources.")
	picked = ordered(picked)
	checkCombination(picked)
	x.mods = picked
	x.loggingOff = q.LoggingDefault != nil && !*q.LoggingDefault

	if q.Action == "offline" {
		require(s.active == nil, "Clear the live export first.")
		t, ops := offlineTree(picked)
		return s.finishBuild(res, t, true, x, ops, name, maps, out)
	}
	require(game != "", "Choose your game folder.")
	require(!playing(), "Please close Civ V first.")
	game = validGame(game)
	checkExpansions(game)
	require(len(extraPacks(game)) == 0, "Move other copies of MP_MODSPACK outside Assets before exporting.")
	require(!exists(pathInGame(game)), "Move the old MP_MODSPACK folder outside Assets before exporting. Keep it safe for later.")
	files := gameFiles(game)
	key := identity(picked) + ":" + game + ":" + digest(files) + ":" + gameSignature(game) + ":" + digest(maps)
	if q.Action == "prepare" {
		require(s.active == nil, "Clear the previous export before preparing another.")
		if !loggingOn() {
			s.restoreLog = changeLogging(true)
			defer func() {
				if s.active == nil && s.restoreLog {
					changeLogging(false)
					s.restoreLog = false
				}
			}()

		}
		s.active = prepare(picked, key)
		res["temporaryLog"] = s.restoreLog
		s.mapRoot, s.mapIDs = q.MapRoot, q.MapIDs
		s.edition = name
		s.input, s.out, s.game, s.saved = in, out, game, q.Selected
		res["name"] = s.active.Name
		return res
	}
	j := s.active
	require(j != nil && j.Key == key, "This export belongs to a different selection or game. Prepare again.")
	require(digest(readTree(j.Folder)) == j.Manifest, "Temporary export mod has changed.")
	g, l := decodeLog(get(filepath.Join(rootDocs(), "Logs", "Lua.log"), 192<<20), j.Nonce)
	ops := validateExport(picked, g, l)
	t := assemble(files, picked, g, l)
	return s.finishBuild(res, t, false, x, ops, name, maps, out)
}
func (s *session) finishBuild(res map[string]any, t tree, isOffline bool, x *inputs, ops []change, name string, maps tree, out string) any {
	includeObserver(t)
	archive := archiveAs(t, !isOffline, isOffline)
	built := unpack(archive, kind(archive))
	require(digest(t) == digest(built), "Archive verification failed.")
	title := name
	if title == "" {
		title = "Multiplayer pack"
	}
	dir := publishMaps(out, player, archive, x, ops, title, maps)
	res["maps"] = mapTitles(maps)
	s.edition = name
	res["edition"] = name
	s.lastDir = dir
	res["files"] = len(built)
	path := filepath.Join(dir, "Civ5-Pack-Setup.exe")
	exe := get(path, 160<<20)
	res["path"] = path
	res["sha"] = hash(exe)
	res["size"] = len(exe)
	return res
}
func (s *session) dispatch(q request) any {
	switch q.Action {
	case "hello":
		if s.active != nil {
			return map[string]any{"mapRoot": s.mapRoot, "mapIDs": s.mapIDs, "input": s.input, "out": s.out, "game": s.game, "name": s.active.Name, "temporaryLog": s.restoreLog, "selected": s.saved, "edition": s.edition}
		}
		return map[string]any{"mapRoot": s.mapRoot, "mapIDs": s.mapIDs, "input": s.input, "out": s.out, "game": s.game}
	case "maps":
		return map[string]any{"maps": mapCatalog(tidy(q.MapRoot))}
	case "browse":
		return map[string]string{"path": pickFolder()}
	case "open":
		require(s.lastDir != "", "Build an installer first.")
		expectDir(s.lastDir)
		target := filepath.Join(s.lastDir, "Civ5-Pack-Setup.exe")
		require(q.Expected == target, "A newer build is available. Check the latest installer path.")
		info, err := os.Lstat(target)
		require(err == nil && info.Mode().IsRegular(), "Installer has been moved or removed.")
		openDir(s.lastDir)
	case "clear":
		if s.restoreLog {
			changeLogging(false)
			s.restoreLog = false
		}
		s.active.cleanup()
		s.active = nil
		s.edition = ""
	case "scan", "prepare", "build", "offline":
		return s.evaluate(q)
	case "quit":
		if s.active != nil {
			s.dispatch(request{Action: "clear"})
		}
		s.once.Do(func() { close(s.done) })
	default:
		panic("Unknown action")
	}
	return map[string]any{"ok": true}
}
func (s *session) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'unsafe-inline'; style-src 'unsafe-inline'; connect-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.Host != s.host {
		http.Error(w, "Wrong host", 403)
		return
	}
	if r.URL.Path == "/cover.png" && r.Method == "GET" {
		w.Header().Set("Content-Type", "image/png")
		w.Write(panelCover)
		return
	}
	if r.URL.Path == "/" && r.Method == "GET" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(page)
		return
	}
	if r.URL.Path != "/api" || r.Method != "POST" || r.Header.Get("Origin") != "http://"+s.host || r.Header.Get("X-Panel") != s.token {
		http.Error(w, "Forbidden", 403)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	defer func() {
		if e := recover(); e != nil {
			json.NewEncoder(w).Encode(map[string]string{"error": fmt.Sprint(e)})
		}
	}()
	var q request
	check(json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536)).Decode(&q))
	s.last.Store(time.Now().Unix())
	if q.Action == "ping" {
		fmt.Fprint(w, "{}")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	json.NewEncoder(w).Encode(s.dispatch(q))
}
func runPanel(input, out, game string) {
	defer func() {
		if e := recover(); e != nil {
			reportErr(fmt.Sprint(e))
			panic(e)
		}
	}()
	s := newPanel(input, out, game)
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	check(e)
	defer l.Close()
	s.host = l.Addr().String()
	server := &http.Server{Handler: s, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 45 * time.Second}
	defer server.Close()
	errs := make(chan error, 1)
	go func() { errs <- server.Serve(l) }()
	url := "http://" + s.host + "/#" + s.token
	launch(url)
	timer := time.NewTicker(15 * time.Second)
	defer timer.Stop()
	for {
		select {
		case <-s.done:
			time.Sleep(200 * time.Millisecond)
			return
		case err := <-errs:
			check(err)
			return
		case <-timer.C:
			if time.Now().Unix()-s.last.Load() > 240 && s.mu.TryLock() {
				hold := s.active != nil && time.Now().Unix()-s.last.Load() < 3600
				s.mu.Unlock()
				if !hold {
					return
				}
			}
		}
	}
}
