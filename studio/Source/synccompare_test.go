//go:build player && linux

package main

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPairs(t *testing.T) {
	sample := func(n string) string {
		return syncExtract(strings.NewReader(string(get("Tests/Sync/"+n+".log", 100000))))
	}
	a, b := sample("a"), sample("b")
	if strings.Contains(a, "private") || syncParse(a).total != 6 {
		t.Fatal(a)
	}
	for _, c := range [][3]string{{a, b, "MATCH ON RECORDED"}, {a, a, "INCONCLUSIVE"}, {a, "", "INCONCLUSIVE"}, {a, b[:len(b)-7], "INCONCLUSIVE"}, {a, strings.Replace(b, "D Map", "D Map", 1) + "BAD\n", "INCONCLUSIVE"}, {a, sample("hp"), "turn 3   Unit/1/1024 HP   A=80   B=60"}, {a, sample("miss"), "counts A=1 B=0"}, {a, sample("gold"), "turn 3   Player/0 gold"}, {a, strings.Replace(b, "D Gold 500", "D Gold 501", 1), "INCONCLUSIVE"}, {a, strings.ReplaceAll(b, "B 3 1", "B 4 1"), "INCONCLUSIVE"}, {a, strings.ReplaceAll(b, "B 3 1", "B 3 0"), "INCONCLUSIVE"}, {a, strings.ReplaceAll(b, "LOAD 1", "LOAD 9"), "INCONCLUSIVE"}} {
		got := syncCompare(syncParse(c[0]), syncParse(c[1]))
		if !strings.Contains(got, c[2]) {
			t.Fatalf("expected %s got %s", c[2], got)
		}
	}
	for _, n := range []string{"a", "b", "hp", "gold", "miss"} {
		if path := os.Getenv("FIXTURE_DIR"); path != "" {
			check(os.WriteFile(filepath.Join(path, n+".txt"), []byte(sample(n)), 0644))
		}
	}
}
func TestSyncConfig(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	check(os.MkdirAll(rootDocs(), 0755))
	p := filepath.Join(rootDocs(), "config.ini")
	for _, v := range []string{"1", "0"} {
		s := "\xef\xbb\xbfLoggingEnabled = " + v + " ;keep\r\nFoo=9\r\n"
		check(os.WriteFile(p, []byte(s), 0644))
		setRecording(true)
		setRecording(true)
		if !loggingOn() || ownsLog() != (v == "0") {
			t.Fatal("setting")
		}
		setRecording(false)
		if string(get(p, 1024)) != s || ownsLog() {
			t.Fatal("restore")
		}
	}
	t.Setenv("TEST_GAME_RUNNING", "yes")
	if !strings.Contains(syncOptional(func() string { return configureAuto(true) }), "Close") || loggingOn() {
		t.Fatal("running guard")
	}
}
func TestRecorder(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	folder := filepath.Join(rootDocs(), "Logs")
	check(os.MkdirAll(folder, 0755))
	save(configFile(), []byte("LoggingEnabled=1\n"))
	r := sessionRecorder{enabled: true}
	p := filepath.Join(folder, "Lua.log")
	original := get("Tests/Sync/a.log", 100000)
	check(os.WriteFile(p, original[:300], 0644))
	r.poll()
	first := r.latest
	r.poll()
	check(os.WriteFile(p, original, 0644))
	r.poll()
	path := filepath.Join(archiveFolder(), r.latest)
	a := string(get(path, 100000))
	want := syncExtract(strings.NewReader(string(original)))
	if first == r.latest || string(get(filepath.Join(archiveFolder(), first), 100000))+a != want || strings.Contains(a, "private") {
		t.Fatal("missed or duplicated data")
	}
	check(os.WriteFile(p, []byte("new log\n"), 0644))
	r.poll()
	other := get("Tests/Sync/b.log", 100000)
	check(os.WriteFile(p, other, 0644))
	r.poll()
	r.close()
	if r.enabled || r.problem != "" || a != string(get(path, 100000)) {
		t.Fatal("original lost")
	}
	b := string(get(filepath.Join(archiveFolder(), r.latest), 100000))
	if !strings.HasPrefix(syncCompare(syncParse(a), syncParse(b)), "MATCH ON") {
		t.Fatal("bad recording")
	}
	b = strings.ReplaceAll(b, strings.Repeat("a", 64), strings.Repeat("f", 64))
	if !strings.Contains(syncCompare(syncParse(a), syncParse(b)), "different builds") {
		t.Fatal("build mismatch missed")
	}
}

func TestArchiveGuard(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	check(os.MkdirAll(archiveFolder(), 0700))
	p := func(n string) string { return filepath.Join(archiveFolder(), n) }
	first := p("Civ5-20260101-235900-123.c5sync.txt")
	save(first, []byte("LOAD 1\n"))
	keep := p("Civ5-Comparison-20260101.txt")
	save(keep, []byte("LOAD 1\n"))
	check(os.Symlink(keep, p("Civ5-20260101-235900-124.c5sync.txt")))
	files, stamp := recordings()
	if len(files) != 1 {
		t.Fatal(files)
	}
	second := p("Civ5-20260101-235901-125.c5sync.txt")
	save(second, []byte("LOAD 1\n"))
	syncOptional(func() string { return clearLogs(stamp) })
	if !exists(first) || !exists(second) {
		t.Fatal("stale deletion")
	}
	_, stamp = recordings()
	t.Setenv("TEST_GAME_RUNNING", "yes")
	syncOptional(func() string { return clearLogs(stamp) })
	if !exists(first) || !exists(second) {
		t.Fatal("deleted during game")
	}
	t.Setenv("TEST_GAME_RUNNING", "")
	clearLogs(stamp)
	if exists(first) || exists(second) || !exists(keep) {
		t.Fatal("deletion scope")
	}
}
func TestSignInAndOptOut(t *testing.T) {
	if len(helper) == 0 {
		t.Skip("Set TEST_HELPER to the compiled Linux recorder")
	}
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	check(os.MkdirAll(filepath.Join(rootDocs(), "Logs"), 0700))
	save(configFile(), []byte("LoggingEnabled = 1\n"))
	configureAuto(true)
	defer func() {
		if marker("enabled") != "" {
			stopHelper()
		}
	}()
	key := marker("enabled")
	stopHelper()
	log := filepath.Join(rootDocs(), "Logs", "Lua.log")
	save(log, get("Tests/Sync/a.log", 100000))
	save(localFile("enabled"), []byte(key))
	c := exec.Command(recorderApp())
	check(c.Start())
	defer c.Wait()
	defer func() {
		if marker("enabled") != "" {
			stopHelper()
		}
	}()
	for i := 0; i < 50 && !autoRunning(); i++ {
		time.Sleep(50 * time.Millisecond)
	}
	if !autoRunning() {
		t.Fatal("login")
	}
	check(exec.Command(recorderApp()).Run())
	files, _ := recordings()
	if len(files) != 0 {
		t.Fatal("duplicated prior session")
	}
	f, e := os.OpenFile(log, os.O_APPEND|os.O_WRONLY, 0600)
	check(e)
	_, e = f.Write(get("Tests/Sync/b.log", 100000))
	check(e)
	check(f.Close())
	for i := 0; i < 50 && len(files) != 2; i++ {
		time.Sleep(50 * time.Millisecond)
		files, _ = recordings()
	}
	if len(files) != 2 {
		t.Fatal("reload split", files)
	}
	configureAuto(false)
	v := status{}
	v.logOptions()
	if exists(recorderApp()) || v.LogDefault || v.SyncOn || !loggingOn() || v.OldLogs != 2 {
		t.Fatal("opt out or existing logging changed", v)
	}
}

func TestAutomaticExplorer(t *testing.T) {
	if len(helper) == 0 {
		t.Skip("Set TEST_HELPER to the compiled Linux recorder")
	}
	t.Setenv("TEST_DOCS", t.TempDir())
	t.Setenv("TEST_GAME_RUNNING", "")
	check(os.MkdirAll(rootDocs(), 0700))
	save(configFile(), []byte("LoggingEnabled = 0\n"))
	defer func() {
		if marker("enabled") != "" {
			stopHelper()
		}
	}()
	v := status{Match: true}
	verify := func(on, install, shouldOpen bool) {
		t.Helper()
		original := os.Stdout
		reader, w, e := os.Pipe()
		check(e)
		os.Stdout = w
		func() { defer func() { os.Stdout = original; w.Close() }(); v.applyLogs(on, "", install) }()
		out, e := io.ReadAll(reader)
		reader.Close()
		check(e)
		expected := ""
		if shouldOpen {
			expected = archiveFolder() + "\n"
			expectDir(archiveFolder())
		}
		if string(out) != expected {
			t.Fatalf("folder launch %q, want %q, state %q", out, expected, v.SyncNote)
		}
	}
	verify(false, true, false)
	verify(true, true, true)
	verify(true, false, false)
	verify(true, true, true)
	verify(false, false, false)
	verify(true, false, true)
	verify(false, false, false)
	t.Setenv("TEST_GAME_RUNNING", "yes")
	verify(true, true, false)
}

func TestPlayerChoiceWinsOverAdminDefault(t *testing.T) {
	t.Setenv("TEST_DOCS", t.TempDir())
	check(os.MkdirAll(localState(), 0700))
	for _, off := range []bool{false, true} {
		v := status{loggingOff: off}
		v.logOptions()
		if v.LogDefault == off {
			t.Fatal("new player did not receive build default")
		}
		save(localFile("off"), []byte("Off\n"))
		v.logOptions()
		if v.LogDefault {
			t.Fatal("opt-out lost")
		}
		check(os.Remove(localFile("off")))
		save(localFile("enabled"), []byte(strings.Repeat("a", 32)))
		v.logOptions()
		if !v.LogDefault {
			t.Fatal("opt-in lost")
		}
		check(os.Remove(localFile("enabled")))
	}
}
