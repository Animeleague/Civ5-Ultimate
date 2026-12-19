//go:build player && linux

package main

import (
	"strings"
	"testing"
)

func TestDevelopmentEvents(t *testing.T) {
	log := syncExtract(strings.NewReader("Lua: [C5UFD1] Establish 2 0 83 1024 500\n[C5UFD1] Establish 2 0 83 1024 500 private text\n"))
	if log != "A Establish 2 0 83 1024 500\n" {
		t.Fatal(log)
	}
	read := func(k string) string {
		return syncExtract(strings.NewReader(string(get("Tests/Sync/"+k+".log", 100000))))
	}
	a, b := read("a"), read("b")
	if msg := syncCompare(syncParse(a+log), syncParse(b+log)); !strings.Contains(msg, "Establish 1/1") {
		t.Fatal(msg)
	}
	if msg := syncCompare(syncParse(a+log), syncParse(b)); !strings.Contains(msg, "counts A=1 B=0") {
		t.Fatal(msg)
	}
}
