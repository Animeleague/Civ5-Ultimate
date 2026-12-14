//go:build windows || preview

package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

//go:embed welcome.html
var page []byte

//go:embed cover.png
var art []byte

func descriptions() (out []feature) {
	z, err := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	check(err)
	for _, f := range z.File {
		if !strings.HasPrefix(f.Name, "Mods/") || !strings.HasSuffix(f.Name, ".modinfo") {
			continue
		}
		r, e := f.Open()
		check(e)
		b, e := io.ReadAll(io.LimitReader(r, 2<<20))
		r.Close()
		check(e)
		out = append(out, readFeature(path.Base(path.Dir(f.Name)), b))
	}
	return
}

type view struct {
	Game, Error, Label, Stamp, Saved string
	Found, Checked, Current, Restore bool
	Features                         []feature
}
type session struct {
	state         view
	version, prev string
}

func (s *session) action(name, stamp string) (result view) {
	defer func() {
		if err := recover(); err != nil {
			s.state.Error = fmt.Sprint(err)
			s.state.Stamp = ""
			s.state.Restore = false
		}
		result = s.state
	}()
	g := s.state.Game
	if name == "pick" {
		selected := selectGame()
		if selected == "" {
			return
		}
		g = selected
	}
	if name == "install" || name == "restore" {
		need(stamp != "" && stamp == s.state.Stamp, "Check the game folder again before continuing.")
		s.state.Stamp = ""
		restore := ""
		if name == "restore" {
			need(s.state.Restore && s.prev != "", "No verified backup available.")
			restore = s.prev
		} else {
			need(!s.state.Current, "Trade Fix 1 is already installed.")
		}
		saved := update(g, s.version, restore, playing, move)
		s.state.Saved = saved
		s.state.Restore = false
		s.state.Current = restore == ""
		if restore == "" {
			s.state.Label = "v3"
		} else {
			s.state.Label = label(version(pack(g)))
		}
		return
	}
	s.state = view{Features: s.state.Features, Game: g}
	if g == "" {
		g = findGame()
	}
	need(g != "", "Choose your Civilization V folder to check the installed pack.")
	s.state.Game = g
	real, err := filepath.EvalSymlinks(g)
	check(err)
	g = real
	s.state.Game = g
	s.state.Found = normal(join(g, "CivilizationV.exe")) || normal(join(g, "CivilizationV_DX11.exe")) || normal(join(g, "CivilizationV_Tablet.exe"))
	need(s.state.Found, "Choose the main game folder containing Civilization V.")
	need(normal(join(pack(g), "MPModsPack.Civ5Pkg")), "This update needs an existing 13-mod Growth & Empire pack.")
	s.version = inspect(g)
	s.state.Checked = true
	s.state.Current = s.version == target
	s.state.Label = label(s.version)
	need(!playing(), "Close Civilization V, then select Check again.")
	if s.state.Current {
		s.prev = backup(g)
		if s.prev != "" {
			previous(s.prev)
			s.state.Restore = true
		}
	}
	s.state.Stamp = rand.Text()
	return
}
func label(v string) string {
	if v == basev2 {
		return "v2"
	}
	return "v3"
}

// The window has no file-path input API. Only the native folder picker and
// Steam discovery select a folder. Each change needs a fresh checked state.
func serve() {
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	check(e)
	defer l.Close()
	host := l.Addr().String()
	token := rand.Text()
	s := session{state: view{Features: descriptions()}}
	var mu sync.Mutex
	done := make(chan struct{}, 1)
	last := time.Now()
	server := &http.Server{ReadTimeout: 5 * time.Second, ReadHeaderTimeout: 3 * time.Second, IdleTimeout: 20 * time.Second, MaxHeaderBytes: 8192}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'none'; img-src 'self' data:; style-src 'unsafe-inline'; script-src 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		if r.Host != host {
			http.NotFound(w, r)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(page)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/cover.png" {
			w.Header().Set("Content-Type", "image/png")
			w.Write(art)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/action" || r.Header.Get("Origin") != "http://"+host || r.Header.Get("X-Setup") != token {
			w.WriteHeader(403)
			return
		}
		var req struct{ Action, Stamp string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 512)).Decode(&req) != nil {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		defer func() { last = time.Now() }()
		w.Header().Set("Content-Type", "application/json")
		switch req.Action {
		case "check", "pick", "install", "restore":
			json.NewEncoder(w).Encode(s.action(req.Action, req.Stamp))
		case "exit":
			w.Write([]byte("{}"))
			select {
			case done <- struct{}{}:
			default:
			}
		case "ping":
			w.Write([]byte("{}"))
		default:
			w.WriteHeader(400)
		}
	})
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(l) }()
	showInstaller("http://" + host + "/#" + token)
	timer := time.NewTicker(10 * time.Second)
	defer timer.Stop()
	for {
		select {
		case err := <-failed:
			check(err)
			return
		case <-done:
			server.Shutdown(context.Background())
			return
		case <-timer.C:
			mu.Lock()
			expired := time.Since(last) > 3*time.Minute
			mu.Unlock()
			if expired {
				server.Shutdown(context.Background())
				return
			}
		}
	}
}
