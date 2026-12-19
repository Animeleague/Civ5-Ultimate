//go:build linux

package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSupportArchive(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_STEAM", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	root := rootDocs()
	put := func(rel, data string) string {
		p := filepath.Join(root, rel)
		check(os.MkdirAll(filepath.Dir(p), 0700))
		check(os.WriteFile(p, []byte(data), 0600))
		return p
	}
	logs := put("Logs/Lua.log", "fake"+strings.Repeat("X", 2<<20)+"\n"+`C:\Users\PrivateName\Documents`)
	put("Logs/Other.txt", "private")
	check(os.Symlink(logs, filepath.Join(root, "Logs", "xml.log")))
	put("Saves/multi/auto/a.Civ5Save", "CIV5 first")
	put("Saves/multi/auto/b.Civ5Save", "CIV5 second")
	p := put("Sync Check/Civ5-20261219-054003-163.c5sync.txt", "report")
	put("Sync Check/not.c5sync.txt", "invalid")
	put("CvMiniDump.dmp", "MDMP test")
	d := filepath.Join(os.Getenv("TEST_STEAM"), "dumps")
	check(os.MkdirAll(d, 0700))
	check(os.WriteFile(filepath.Join(d, "minidump_123.dmp"), []byte("MDMP other"), 0600))
	now := time.Now().Add(time.Hour)
	check(os.Chtimes(filepath.Join(root, "Saves/multi/auto/b.Civ5Save"), now, now))
	rows, _ := attachments("")
	b, _ := json.Marshal(rows)
	if len(rows) != 4 || bytes.Contains(b, []byte(root)) {
		t.Fatalf("unexpected listing %s", b)
	}
	var opts reportOptions
	for _, v := range rows {
		if v.Kind == "log" || v.Kind == "sync" {
			opts.Pick = append(opts.Pick, v.ID)
		}
	}
	read := func(want int) map[string]string {
		w := httptest.NewRecorder()
		handleSupport(w, "help-zip", opts, "", "Admin")
		require(w.Code == 200, "zip failure %v", w.Code)
		data := w.Body.Bytes()
		z, e := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		check(e)
		require(len(z.File) == want, "wrong count")
		out := map[string]string{}
		for _, v := range z.File {
			r, e := v.Open()
			check(e)
			s, e := io.ReadAll(r)
			check(e)
			check(r.Close())
			out[v.Name] = string(s)
		}
		return out
	}
	out := read(3)
	l := out["Logs/Lua.log"]
	require(strings.Contains(l, "[user]") && !strings.Contains(l, "PrivateName") && !strings.HasPrefix(l, "fake") && out["Latest.c5sync.txt"] == "report", "log")
	for _, v := range rows {
		if v.Kind == "save" || v.Kind == "dump" {
			opts.Pick = append(opts.Pick, v.ID)
		}
	}
	out = read(5)
	require(out["Multiplayer-Autosave.Civ5Save"] == "CIV5 second" && out["Civ5-crash.mdmp"] == "MDMP test", "private file selection")
	check(os.Remove(p))
	w := httptest.NewRecorder()
	handleSupport(w, "help-zip", opts, "", "Admin")
	require(w.Code == 409, "stale")
	opts.Pick = nil
	read(1)
	put("CvMiniDump.dmp", "unknown")
	rows, _ = attachments("")
	for _, v := range rows {
		if v.Kind == "dump" {
			_, e := reportBytes(v)
			require(e != nil, "bad header")
		}
	}
}
func TestSupportPages(t *testing.T) {
	for _, p := range []string{"welcome.html", "launch.html", "panel.html"} {
		b, e := os.ReadFile(p)
		check(e)
		require(bytes.Count(supportPage(b), []byte(`id="helpBox"`)) == 1, "missing help")
	}
	for _, a := range []string{"help-credits", "help-licences", "help-files"} {
		w := httptest.NewRecorder()
		require(handleSupport(w, a, reportOptions{}, "", "Admin") && w.Code == 200 && w.Body.Len() > 5, "help")
	}
}
