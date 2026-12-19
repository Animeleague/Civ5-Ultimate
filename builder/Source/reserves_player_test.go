//go:build player && linux

package main

import (
	"strings"
	"testing"
)

func TestReserveEvents(t *testing.T) {
	for _, name := range []string{"Reserve", "Mobilise", "Rush", "Ready"} {
		s := syncExtract(strings.NewReader("Lua: [C5UR1] " + name + " 8 0 17 50 0\n[C5UR1] " + name + " 8 0 17 50 0 private name\n"))
		if s != "A "+name+" 8 0 17 50 0\n" || !normalEvent.MatchString(strings.TrimSpace(s)) {
			t.Fatal(s)
		}
	}
}

func TestReservesComparePlayers(t *testing.T) {
	sample := func(n string) *trace {
		return syncParse(syncExtract(strings.NewReader(string(get("Tests/ReservesSync/"+n+".log", 100000)))))
	}
	a, b := sample("0"), sample("1")
	if msg := syncCompare(a, b); !strings.Contains(msg, "MATCH ON RECORDED") {
		t.Fatal(msg)
	}
	if msg := syncCompare(a, sample("1changed")); !strings.Contains(msg, "reserve_history") {
		t.Fatal(msg)
	}
}
