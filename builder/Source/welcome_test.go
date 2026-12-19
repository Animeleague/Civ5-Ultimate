//go:build player && linux

package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWelcomeGate(t *testing.T) {
	s := welcomeScreen{Host: "127.0.0.1:7123", Key: "test"}
	for _, x := range []struct {
		host, origin, key string
		want              int
	}{
		{s.Host, "http://" + s.Host, s.Key, 200}, {s.Host, "http://example.com", s.Key, 403}, {s.Host, "http://" + s.Host, "", 403}, {"example.com", "http://" + s.Host, s.Key, 403},
	} {
		r := httptest.NewRequest("POST", "http://"+x.host+"/action", strings.NewReader(`{"Action":"ping"}`))
		r.Header.Set("Origin", x.origin)
		r.Header.Set("X-Setup", x.key)
		w := httptest.NewRecorder()
		s.ServeHTTP(w, r)
		if w.Code != x.want {
			t.Fatal(w.Code)
		}
	}
}
func TestWelcomeChange(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	root := t.TempDir()
	for _, p := range []string{"CivilizationV.exe", "Assets/DLC/Expansion/Expansion1.Civ5Pkg", "Assets/DLC/Expansion/CvGameCore_Expansion1.dll", "Assets/DLC/Expansion2/Expansion2.Civ5Pkg", "Assets/DLC/Expansion2/CvGameCore_Expansion2.dll"} {
		path := filepath.Join(root, p)
		check(os.MkdirAll(filepath.Dir(path), 0755))
		save(path, []byte("file"))
	}
	files := tree{descriptor: pkg(), eraPath: []byte("custom")}
	s := welcomeScreen{Files: files, Label: profile, Sum: digest(files)}
	v := s.inspect(root)
	if !v.Ready || v.Match || v.Restore || v.Stamp == "" {
		t.Fatal(v)
	}
	old := tree{descriptor: pkg(), eraPath: []byte("prior")}
	writeTree(pathInGame(root), old)
	v = s.handle(action{Action: "install", Game: root, Stamp: v.Stamp})
	if v.Error == "" || exists(filepath.Join(root, "Civ5PackBackups")) {
		t.Fatal("stale install proceeded")
	}
	validateInstalled(root, old)
	v = s.inspect(root)
	if v.Backups != 1 {
		t.Fatal(v)
	}
	v = s.handle(action{Action: "install", Game: root, Stamp: v.Stamp})
	if !v.Match || !v.Prior || !v.Restore {
		t.Fatal(v)
	}
	v = s.handle(action{Action: "restore", Game: root, Stamp: v.Stamp})
	if v.Error != "" {
		t.Fatal(v)
	}
	validateInstalled(root, old)
}
