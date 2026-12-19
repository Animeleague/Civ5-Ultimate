//go:build !player && linux

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAdmin7Guards(t *testing.T) {
	root := os.Getenv("EP_MODS")
	if root == "" {
		t.Skip("set EP_MODS to the recommended 20 input folder")
	}
	for _, skip := range []string{"Strategic Buildings Pack", "Unique Policy Buildings", "newClass", "Scorched Earth"} {
		t.Run(skip, func(t *testing.T) {
			q := request{Input: root, Action: "scan", Out: t.TempDir()}
			if skip == "newClass" {
				q.Import = t.TempDir()
				save(filepath.Join(q.Import, "A.modinfo"), []byte(`<Mod id="be4edc54-5be5-4eda-bbf9-864582c01123" version="1"><Properties><Name>A Sample Building Class</Name></Properties><Files><File import="0">New.xml</File></Files><Actions><OnModActivated><UpdateDatabase>New.xml</UpdateDatabase></OnModActivated></Actions></Mod>`))
				save(filepath.Join(q.Import, "New.xml"), []byte(`<GameData><BuildingClasses><Row><Type>BUILDINGCLASS_A_SAMPLE</Type><Description>TEST</Description><DefaultBuilding>BUILDING_A_SAMPLE</DefaultBuilding></Row></BuildingClasses><Buildings><Row><Type>BUILDING_A_SAMPLE</Type><BuildingClass>BUILDINGCLASS_A_SAMPLE</BuildingClass><Cost>40</Cost><Description>TEST</Description></Row></Buildings></GameData>`))
			}
			s := new(session)
			result := s.evaluate(q).(map[string]any)
			for _, r := range result["mods"].([]item) {
				if !strings.Contains(r.Name, skip) {
					q.Selected = append(q.Selected, r.Token)
				}
			}
			q.Revision = result["revision"].(string)
			q.Action = "offline"
			fault := attempt(func() { s.evaluate(q) })
			if skip == "Scorched Earth" {
				if fault != nil {
					t.Fatal(fault)
				}
				return
			}
			if !strings.Contains(fmt.Sprint(fault), "Vassal conflict") {
				t.Fatalf("Expected vassal block, got %v", fault)
			}
			files, e := os.ReadDir(q.Out)
			check(e)
			if len(files) != 0 {
				t.Fatal("published invalid build")
			}
			t.Log(fault)
		})
	}
}
func TestAdmin7Library(t *testing.T) {
	root := t.TempDir()
	extra := t.TempDir()
	meta := func(v int) []byte {
		return []byte(fmt.Sprintf(`<Mod id="be4edc54-5be5-4eda-bbf9-864582c01123" version="%d"><Properties><Name>My unit</Name></Properties><Files><File import="0">Test.lua</File></Files></Mod>`, v))
	}
	save(filepath.Join(root, "A.modinfo"), meta(1))
	save(filepath.Join(root, "Test.lua"), []byte("print(1)"))
	save(filepath.Join(extra, "a.zip"), []byte("bad"))
	save(filepath.Join(extra, "b.zip"), makezip(tree{"Title.txt": []byte("unrelated")}))
	save(filepath.Join(extra, "c.civ5mod"), makezip(tree{"A.modinfo": meta(1), "Test.lua": []byte("print(1)")}))
	save(filepath.Join(extra, "d.civ5mod"), makezip(tree{"A.modinfo": meta(2), "Test.lua": []byte("print(2)")}))
	l := scanLibrary(root, extra)
	if len(l.mods) != 2 || len(l.warnings) != 4 {
		t.Fatal(len(l.mods), l.warnings)
	}
	mustFail(t, func() { extraConflicts(l.mods) })
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p := savePreset(request{PresetName: "Game night"}, l.mods[:1], nil).(map[string]any)
	key := p["preset"].(lockedSet).Key
	check(os.Remove(filepath.Join(root, "Test.lua")))
	openPreset(key)
	_, file, _ := lockedFiles(key)
	check(os.WriteFile(file, []byte("edit"), 0600))
	mustFail(t, func() { openPreset(key) })
}
func TestAdmin7Scripts(t *testing.T) {
	root := t.TempDir()
	files := tree{"Landfall.lua": []byte("include('Harbour')\nfunction GetMapScriptInfo() return {Name='Landfall'} end"), "Harbour.lua": []byte("include 'Ports.lua'\nreturn {}"), "Ports.lua": []byte("return {}")}
	for k, b := range files {
		save(filepath.Join(root, k), b)
	}
	rows := mapCatalog(root)
	if len(rows) != 1 || !rows[0].Script || len(rows[0].Files) != 3 {
		t.Fatal("Incomplete helper graph")
	}
	chosen := selectedMaps(root, []string{rows[0].ID})
	_, back := splitMaps(withMaps([]byte("fixture"), chosen))
	if digest(back) != digest(files) {
		t.Fatal("Payload mismatch")
	}
	code := mapCodes(back)[0]
	check(os.WriteFile(filepath.Join(root, "Ports.lua"), []byte("return {1}"), 0644))
	mustFail(t, func() { selectedMaps(root, []string{rows[0].ID}) })
	if mapCodes(mapCatalog(root)[0].Files)[0] == code {
		t.Fatal("Helper changed without code change")
	}
	mustFail(t, func() { validateMaps(tree{"Stray.lua": []byte("return 1")}) })
	mustFail(t, func() { validateMaps(tree{"Other.lua": []byte{27, 0}}) })
}

func TestAdmin7Archive(t *testing.T) {
	root := os.Getenv("UA_MIXED")
	if root == "" {
		t.Skip("Optional mixed 7-Zip fixtures")
	}
	for _, name := range []string{"mixed", "duplicate", "unrelated", "broken"} {
		l := scanLibrary(filepath.Join(root, name), "")
		want := 2
		if name == "duplicate" {
			want = 1
		}
		if len(l.mods) != want || (name != "mixed" && len(l.warnings) == 0) {
			t.Fatal(name, len(l.mods), l.warnings)
		}
		t.Logf("%s · %d distinct downloads · %d notices", name, len(l.mods), len(l.warnings))
	}
}
