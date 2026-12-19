//go:build !player

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUnitActionsBuild(t *testing.T) {
	in := os.Getenv("EP_MODS")
	if in == "" {
		t.Skip("Supply the trial Mods directory with EP_MODS")
	}
	s := &session{}
	q := request{Input: in, Out: t.TempDir(), Action: "scan", DLCName: "Civ5 Ultimate · Test 6E"}
	if d := os.Getenv("EP_OUTPUT"); d != "" {
		q.Out = d
	}
	r := s.evaluate(q).(map[string]any)
	q.Revision = r["revision"].(string)
	rows := r["mods"].([]item)
	if len(rows) != 20 {
		t.Fatal(len(rows))
	}
	for _, it := range rows {
		if it.Issue != "" {
			t.Fatal(it.Name, it.Issue)
		}
		q.Selected = append(q.Selected, it.ID)
	}
	q.Action = "offline"
	a := s.evaluate(q).(map[string]any)
	exe := get(a["path"].(string), 160<<20)
	delivery, maps := splitMaps(exe)
	archive := embedded(delivery)
	tr := unpack(archive, kind(archive))
	if hash(archive) != "25947a8f794a0a455b474cbdb55db85a7975584ec53ebb8d717436e0642ee759" {
		t.Fatal("Rebuilt Test 6E pack differs. Check for altered inputs.")
	}
	if len(maps) != 0 || installerName(delivery, archive) != q.DLCName || !testPreset(delivery, archive) {
		t.Fatal("settings")
	}
	for _, n := range []string{"C5UTerritory", "C5UWarEconomy", "C5UAbandon", "C5URaze", "C5UDevelop", "C5UReserves", "C5UEmergency", "C5UArms", "C5UFrontier", "C5UForcedMarch", "UltimateStartingGold", "C5USync"} {
		if bytes.Count(tr["UI/InGame.lua"], []byte("LoadNewContext(\""+n+"\")")) != 1 {
			t.Fatal(n)
		}
	}
	var basic []source
	for _, m := range scan(in).mods {
		if strings.Contains(m.Name, "Scorched Earth") || strings.Contains(m.Name, "DLL - Various Mod Components") {
			basic = append(basic, m)
		}
	}
	if len(basic) != 2 {
		t.Fatal("selection")
	}
	standalone, _ := offlineTree(ordered(basic))
	for _, tree := range []tree{standalone, tr} {
		if !bytes.Contains(tree[masterXML], []byte("<Name>EVENTS_CITY_RAZING</Name><Value>1</Value>")) {
			t.Fatal("Capital razing event disabled")
		}
		if len(tree[observerPath]) > 0 && !bytes.Contains(tree[masterXML], []byte("<Name>EVENTS_COMMAND</Name><Value>1</Value>")) {
			t.Fatal("command event disabled")
		}
		for _, ext := range []string{".lua"} {
			p := "Ultimate - Scorched Earth (v 2)/C5URaze" + ext
			if !bytes.Equal(tree["Mods/"+p], get(filepath.Join(in, p), 1<<20)) {
				t.Fatal(p)
			}
		}
	}
	t.Log(a["path"], len(tr), hash(exe))
}
