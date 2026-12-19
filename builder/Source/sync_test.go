//go:build !player

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func TestSyncInstaller(t *testing.T) {
	in, _ := filepath.Abs("../Recommended/Civ5 Ultimate")
	s := &session{}
	q := request{Input: in, Out: t.TempDir(), Action: "scan", DLCName: "Growth & Empire"}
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
	if len(maps) != 0 || installerName(delivery, archive) != q.DLCName {
		t.Fatal("unexpected maps or title")
	}
	for _, n := range []string{"C5USync", "C5UArms", "C5UForcedMarch", "C5UFrontier", "UltimateStartingGold"} {
		if bytes.Count(tr["UI/InGame.lua"], []byte("LoadNewContext(\""+n+"\")")) != 1 {
			t.Fatal("hook", n)
		}
	}
	if !bytes.Contains(tr[observerPath], []byte("PACK ")) || testPreset(delivery, archive) {
		t.Fatal("wrong script")
	}
	for _, mark := range []string{"<Name>EVENTS_CITY_FOUNDING</Name><Value>1</Value>", "<Name>EVENTS_COMMAND</Name><Value>1</Value>", "<Name>GLOBAL_CITY_WORKING</Name><Value>1</Value>", "<Name>TECHS_CITY_WORKING</Name><Value>1</Value>", "<Name>UI_CITY_EXPANSION</Name><Value>0</Value>"} {
		if !bytes.Contains(tr[masterXML], []byte(mark)) {
			t.Fatal(mark)
		}
	}
	for f := range tr {
		if strings.Contains(f, "UI - City Expansion") {
			t.Fatal(f)
		}
	}
	if !bytes.HasPrefix(tr["Mods/Ultimate - Fortress Borders (v 3)/C5UOutpostIcon64.dds"], []byte("DDS ")) {
		t.Fatal("outpost icon")
	}
	base := scan(in).mods
	var rest []source
	for _, m := range base {
		if !strings.Contains(m.Name, "Sync Check") {
			rest = append(rest, m)
		}
	}
	if len(rest) != 20 {
		t.Fatal("wrong baseline")
	}
	sort.Slice(rest, func(i, j int) bool { return rest[i].Name < rest[j].Name })
	baseline, _ := offlineTree(ordered(rest))
	for path, old := range baseline {
		if path == "UI/InGame.lua" {
			old = append(bytes.Clone(old), []byte("\r\nContextPtr:LoadNewContext(\"C5USync\")\r\n")...)
		}
		if !bytes.Equal(old, tr[path]) {
			t.Logf("old %q new %q", old[len(old)-392:], tr[path][len(tr[path])-392:])
			t.Fatal("unrelated change", path)
		}
	}
	if len(tr) != len(baseline)+1 {
		t.Fatal("unexpected file count")
	}
	if path := os.Getenv("SYNC_SETUP"); path != "" {
		check(os.WriteFile(path, exe, 0644))
	}
	t.Logf("Verified installer %s, %d files", hash(exe), len(tr))
}
func TestDefaultSyncAndSubset(t *testing.T) {
	in, _ := filepath.Abs("../Recommended/Civ5 Ultimate")
	s := &session{}
	q := request{Input: in, Out: t.TempDir(), Action: "scan", DLCName: "Test World"}
	r := s.evaluate(q).(map[string]any)
	q.Revision = r["revision"].(string)
	for _, it := range r["mods"].([]item) {
		if strings.Contains(it.Name, "Starting Scout") {
			q.Selected = append(q.Selected, it.ID)
		}
	}
	q.Action = "offline"
	a := s.evaluate(q).(map[string]any)
	exe := get(a["path"].(string), 160<<20)
	delivery, _ := splitMaps(exe)
	archive := embedded(delivery)
	tr := unpack(archive, kind(archive))
	require(!testPreset(delivery, archive) && installerName(delivery, archive) == q.DLCName, "Regular default")
	require(bytes.Contains(tr[observerPath], []byte("local hasGold = \"false\"")) && len(tr[coreName]) == 0, "Dependency on another mod")
	require(bytes.Count(tr["UI/InGame.lua"], []byte("C5USync")) == 1, "Wrong hook count")
	if path := os.Getenv("REGULAR_SETUP"); path != "" {
		check(os.WriteFile(path, exe, 0644))
	}
	mustFail(t, func() { includeObserver(tr) })
}
