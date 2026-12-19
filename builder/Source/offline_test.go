//go:build !player

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"sort"
	"strings"
	"testing"
)

func sortedMods() []source {
	ms := scan(testSources()).mods
	sort.Slice(ms, func(i, j int) bool { return ms[i].Name < ms[j].Name })
	return ms
}
func TestOfflineEight(t *testing.T) {
	if os.Getenv("CIV5_MODS") == "" {
		t.Skip("Requires external R5 regression fixtures")
	}
	var ms []source
	for _, m := range sortedMods() {
		if known(m) {
			ms = append(ms, m)
		}
	}
	out, _ := offlineTree(ms)
	c := compare(out)
	if !c.Identical {
		if path := os.Getenv("CIV5_REFERENCE"); path != "" {
			ref := unpack(get(path, 96<<20), original)
			for _, d := range c.Differences {
				a, b := out[d.Path], ref[d.Path]
				for i := 0; i < len(a) && i < len(b); i++ {
					if a[i] != b[i] {
						t.Logf("%s mismatch at %d: %q vs %q", d.Path, i, a[max(0, i-40):min(len(a), i+70)], b[max(0, i-40):min(len(b), i+70)])
						break
					}
				}
			}
		}
		t.Fatalf("%d same %d changed %d missing %d extra %v", c.Same, c.Changed, c.Missing, c.Extra, c.Differences[:min(len(c.Differences), 5)])
	}
	if !bytes.Equal(out[descriptor], pkg()) {
		t.Fatal("wrong descriptor")
	}
}

func TestOfflineSubsets(t *testing.T) {
	if os.Getenv("CIV5_MODS") == "" {
		t.Skip("Requires external R5 regression fixtures")
	}
	ms := sortedMods()
	require(len(ms) == 9, "Expected nine mods")
	for i := -1; i < len(ms); i++ {
		var selected []source
		for j, m := range ms {
			if i != j {
				selected = append(selected, m)
			}
		}
		out, _ := offlineTree(selected)
		g := out[masterXML]
		if i < 0 {
			c := compare(out)
			require(c.Same == 795 && c.Changed == 3 && c.Extra == 3 && c.Missing == 0, "Unexpected nine-mod diff")
			continue
		}
		m := ms[i]
		t.Log("omitted", m.Name)
		for path := range out {
			require(!strings.HasPrefix(path, "Mods/"+m.Name+" ("), "Unselected files %s", path)
		}
		switch m.Name {
		case "Civ IV Diplomatic Features":
			require(out["CvGameCore_Expansion2.dll"] == nil && out["UI/LeaderHeadRoot.lua"] == nil && !bytes.Contains(g, []byte("MinimumVassalTurns")), "Diplomacy residue")
			require(string(section(lookupRow(section(g, "Technologies"), "TECH_ASTRONOMY"), "MapTrading")) == "false", "Map trading still on")
		case "Convenient start":
			require(!bytes.Contains(g, []byte("SUPERSETTLER")), "Settler residue")
		case "More Luxuries":
			require(!bytes.Contains(g, []byte("ART_DEF_RESOURCE_SUGAR_ALT")), "Wrong sugar art")
		case "Unique Policy Buildings":
			require(!bytes.Contains(g, []byte("Building_CultureChangePerPop")), "Policy residue")
		case "Units - Colonists and Pioneers":
			require(!bytes.Contains(lookupRow(section(g, "Units"), "UNIT_SETTLER"), []byte("<ObsoleteTech>")), "Settler still obsolete")
		case "Units - Starting Scout":
			r := lookupRow(section(g, "Eras"), "ERA_ANCIENT")
			require(string(section(r, "StartingDefenseUnits")) == "1" && string(section(r, "StartingExploreUnits")) == "0", "Wrong scout defaults")
		}
	}
}

func TestOfflineNewNumericMod(t *testing.T) {
	ms := []source{additional()}
	require(len(ms) == 1, "Expected numeric sample")
	out, _ := offlineTree(ms)
	require(string(section(lookupRow(section(out[masterXML], "Eras"), "ERA_ANCIENT"), "StartingGold")) == "12", "Change not applied")
}

// Optional exhaustive check of the database stage. Packaging and installation
// are tested separately on representative selections.
func TestOfflineMatrix(t *testing.T) {
	if os.Getenv("CIV5_MODS") == "" {
		t.Skip("Requires external R5 regression fixtures")
	}
	if os.Getenv("CIV5_MATRIX") != "1" {
		t.Skip("Set CIV5_MATRIX=1 for 511 combinations")
	}
	ms := sortedMods()
	require(len(ms) == 9, "Expected nine mods")
	data := new(inputs).readArchive(offlineData)
	var plan []fragment
	check(json.Unmarshal(data["blocks.json"], &plan))
	rows := map[string]rowSet{}
	extra := map[string][]change{}
	for _, m := range ms {
		if r, ok := recipeFor(m); ok {
			rows[r.Owner] = readRows(m)
		} else if !isGold(m) {
			extra[m.ID] = changes(m)
		}
	}
	for mask := 1; mask < 512; mask++ {
		var selected []source
		var ops []change
		var gold source
		enabled := map[string]rowSet{}
		for i, m := range ms {
			if mask&(1<<i) != 0 {
				selected = append(selected, m)
				if m.ID == goldID {
					gold = m
				} else if op, ok := extra[m.ID]; ok {
					ops = append(ops, op...)
				} else {
					enabled[m.ID] = rows[m.ID]
				}
			}
		}
		g := renderProfile(data["game"], plan, enabled)
		l := renderProfile(data["text"], plan, enabled)
		if gold.ID != "" {
			g, l = addGold(g, l, gold)
		}
		if len(ops) > 0 {
			// Isolate the era table for a fast exhaustive numeric patch test.
			eras := section(g, "Eras")
			fixture := append([]byte("<GameData><Eras>"), eras...)
			fixture = append(fixture, []byte("</Eras></GameData>")...)
			updated := section(patch(fixture, ops), "Eras")
			g = bytes.Replace(g, eras, updated, 1)
		}
		validateExport(selected, g, l)
		require(!bytes.ContainsAny(g, "\x01\x02") && !bytes.ContainsAny(l, "\x01\x02"), "Unresolved marker in selection %d", mask)
		for _, name := range []string{"Units", "Buildings", "GameOptions", "Resources", "BuildingClasses", "UnitClasses"} {
			seen := map[string]bool{}
			for _, r := range bytes.Split(section(g, name), []byte("</Row>")) {
				if !bytes.Contains(r, []byte("<Row>")) {
					continue
				}
				key := string(section(r, "ID"))
				require(!seen[key], "Duplicate %s ID %s for mask %d", name, key, mask)
				seen[key] = true
			}
		}
	}
}
