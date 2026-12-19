//go:build player && linux

package main

import (
	"os"
	"strings"
	"testing"
)

func TestEmergencyLogging(t *testing.T) {
	raw := "Lua: [C5UEP1] Fund 2 1 343 10 1000 450\n[C5UEP1] Conscript 2 1 343 20 3000 2\n[C5UEP1] Fund 2 1 343 10 1000 450 private text\n"
	log := syncExtract(strings.NewReader(raw))
	if log != "A Fund 2 1 343 10 1000 450\nA Conscript 2 1 343 20 3000 2\n" {
		t.Fatal(log)
	}
	read := func(k string) string {
		return syncExtract(strings.NewReader(string(get("Tests/Sync/"+k+".log", 100000))))
	}
	a, b := read("a"), read("b")
	match := syncCompare(syncParse(a+log), syncParse(b+log))
	if !strings.Contains(match, "MATCH ON RECORDED") || !strings.Contains(match, "Conscript 1/1") {
		t.Fatal(match)
	}
	diff := syncCompare(syncParse(a+log), syncParse(b))
	if !strings.Contains(diff, "counts A=1 B=0") {
		t.Fatal(diff)
	}
}

func TestEmergencyCutoffComparison(t *testing.T) {
	dir := os.Getenv("EP_SYNC_TEST")
	if dir == "" {
		t.Skip("Optional generated multiplayer snapshots")
	}
	sample := func(n string) *trace {
		return syncParse(syncExtract(strings.NewReader(string(get(dir+"/"+n+"4.log", 100000)))))
	}
	a, b, c := sample("a"), sample("b"), sample("mismatch")
	if msg := syncCompare(a, b); !strings.Contains(msg, "MATCH ON RECORDED") {
		t.Fatal(msg)
	}
	if msg := syncCompare(a, c); !strings.Contains(msg, "modern_cutoff_turn") {
		t.Fatal(msg)
	}
}
