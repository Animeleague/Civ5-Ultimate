//go:build player && linux

package main

import (
	"strings"
	"testing"
)

func TestCapitalLogs(t *testing.T) {
	sample := func(n string) *trace {
		return syncParse(syncExtract(strings.NewReader(string(get("Tests/CapitalSync/"+n+".log", 100000)))))
	}
	a := sample("0")
	for k, v := range map[string]string{"1": "MATCH ON RECORDED", "1progress": "remaining_raze_turns", "1record": "raze_record"} {
		if msg := syncCompare(a, sample(k)); !strings.Contains(msg, v) {
			t.Fatal(k, msg)
		}
	}
}
