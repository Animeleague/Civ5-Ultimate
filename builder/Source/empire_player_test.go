//go:build player && linux

package main

import (
	"strings"
	"testing"
)

func TestEmpireCompare(t *testing.T) {
	sample := func(n string) *trace {
		return syncParse(syncExtract(strings.NewReader(string(get("Tests/EmpireSync/"+n+".log", 100000)))))
	}
	a, b := sample("a"), sample("b")
	if msg := syncCompare(a, b); !strings.Contains(msg, "MATCH ON RECORDED") {
		t.Fatal(msg)
	}
	for _, field := range []string{"empire_fundings", "empire_conscriptions"} {
		if msg := syncCompare(a, sample(field)); !strings.Contains(msg, field) {
			t.Fatal(msg)
		}
	}
}
