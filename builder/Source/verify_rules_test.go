//go:build !player

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuilderOptions(t *testing.T) {
	r, err := filepath.Abs("../Recommended")
	check(err)
	a := scanLibrary(r, "")
	if len(a.mods) != 100 || len(a.warnings) != 0 {
		t.Fatal(len(a.mods), a.warnings)
	}
	counts := map[string]int{}
	q := request{Input: r, Out: t.TempDir(), Action: "offline", DLCName: "Builder testing", Revision: identity(a.mods)}
	var core, options []source
	for _, m := range a.mods {
		if issue := inspectMod(m); issue != "" {
			t.Fatal(m.Name, issue)
		}
		k := collection[modKey(m)]
		counts[k]++
		if k == "Ultimate" {
			core = append(core, m)
		} else if k == "Core option" {
			options = append(options, m)
		}
		q.Selected = append(q.Selected, m.ID)
	}
	if counts["Ultimate"] != 20 || counts["Core option"] != 40 || counts["Builder rule"] != 40 {
		t.Fatal(counts)
	}
	mustFail(t, func() { validateCoreSwitches(options) })
	if identity(orderedForReference(core)) != "ec9f32f2af1342759c6139e1fc820a57a91ee95e12e71213253bf1d4dd6c703a" {
		t.Fatal("preset contents have changed")
	}
	res := new(session).evaluate(q).(map[string]any)
	path := filepath.Join(filepath.Dir(res["path"].(string)), "Admin", "MP_MODSPACK.zip")
	raw := new(inputs).readArchive(get(path, 128<<20))[pack+"/"+masterXML]
	if len(raw) == 0 {
		t.Fatal("no final gameplay database")
	}
	if p := os.Getenv("TEST_OUTPUT_RULES"); p != "" {
		check(os.WriteFile(p, raw, 0600))
	}
	for _, m := range options {
		for _, v := range strings.Split(string(m.Files[strings.ToLower(m.DB[0])]), "'") {
			if !idOK.MatchString(v) {
				continue
			}
			if !bytes.Contains(raw, []byte("<Name>"+v+"</Name><Value>1</Value>")) {
				t.Fatalf("option missing %s", v)
			}
		}
	}
	t.Log("100 options in one installer, 20 reference sources unchanged, all core switches enabled")
}
func TestBuilderDiscover(t *testing.T) {
	var data map[string][][]string
	check(json.Unmarshal(discoverData, &data))
	for tab, count := range map[string]int{"Workshop": 178, "Maps": 50, "VP maps": 24, "Vox Populi": 13, "Packs": 12} {
		entries := data[tab]
		if len(entries) != count {
			t.Fatal(tab)
		}
		seen := map[string]bool{}
		for _, r := range entries {
			if len(r) != 3 || !strings.HasPrefix(r[2], "https://") || seen[r[2]] {
				t.Fatal(r)
			}
			seen[r[2]] = true
		}
	}
}
