//go:build !player

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const scoutChanges = "<GameData><Eras><Update><Set StartingExploreUnits=\"1\"/><Where Type=\"ERA_ANCIENT\"/></Update><Update><Set StartingDefenseUnits=\"0\"/><Where Type=\"ERA_ANCIENT\"/></Update></Eras></GameData>"

func sample(id, content string) source {
	xml := []byte("<Mod id=\"" + id + "\" version=\"1\"><Properties><Name>Sample</Name></Properties><Files><File import=\"0\">change.xml</File></Files><Actions><OnModActivated><UpdateDatabase>change.xml</UpdateDatabase></OnModActivated></Actions></Mod>")
	return source{ID: id, Name: "Sample", Version: 1, Meta: xml, Files: tree{"change.xml": []byte(content)}, DB: []string{"change.xml"}}
}
func additional() source {
	return sample("9b60e15a-0674-459c-9d73-597b38dc8120", "<GameData><Eras><Update><Where Type=\"ERA_ANCIENT\"/><Set StartingGold=\"12\"/></Update></Eras></GameData>")
}
func TestSeparatePrograms(t *testing.T) {
	root := t.TempDir()
	mods := filepath.Join(root, "downloads")
	directory(mods)
	save(filepath.Join(mods, "one.civ5mod"), archiveSources([]source{sample(scoutID, scoutChanges)}))
	save(filepath.Join(mods, "two.zip"), archiveSources([]source{additional()}))
	x := scan(mods)
	g := game(t)
	archive, ops := buildPack(x, g)
	require(len(ops) == 3, "Expected both mods to be applied")
	out := publish(root, player, archive, x, ops)
	// Remove the input, the builder's game and all private output before installation.
	check(os.RemoveAll(mods))
	check(os.RemoveAll(g))
	check(os.RemoveAll(filepath.Join(out, "Admin")))
	exe := get(filepath.Join(out, "Civ5-Pack-Setup.exe"), 120<<20)
	z := embedded(exe)
	p := unpack(z, kind(z))
	require(bytes.Contains(p[eraPath], []byte("<StartingGold>12</StartingGold>")), "Second mod missing")
	require(bytes.Contains(p[eraPath], []byte("<StartingExploreUnits>1</StartingExploreUnits>")), "First mod missing")
	dest := game(t)
	check(os.RemoveAll(filepath.Join(dest, "Assets", "DLC", "Expansion2", "Gameplay")))
	deploy(dest, p, profile, false, true)
	validateInstalled(dest, p)
}
func TestInvalidContent(t *testing.T) {
	x := new(inputs)
	m := sample(scoutID, scoutChanges)
	x.archive(archiveSources([]source{m}))
	mustFail(t, func() { x.archive(archiveSources([]source{m})) })
	dup := sample(additional().ID, scoutChanges)
	mustFail(t, func() { buildPack(&inputs{mods: []source{m, dup}}, "") })
	mustFail(t, func() { changes(sample(scoutID, strings.Replace(scoutChanges, "Update>", "Delete/>", 1))) })
	mustFail(t, func() { patch([]byte(mockXML), []change{{"Eras", "ERA_UNKNOWN", "StartingGold", "1", "x"}}) })
	mustFail(t, func() { clean("../../out") })
}
func TestReferenceAdditions(t *testing.T) {
	path := os.Getenv("CIV5_REFERENCE")
	if path == "" {
		t.Skip("no reference")
	}
	b := get(path, 24<<20)
	x := &inputs{base: b, mods: []source{additional()}}
	newZip, ops := buildPack(x, "")
	require(len(ops) == 1 && kind(newZip) == enhanced, "Expected XML delta on original")
	old := unpack(b, original)
	after := unpack(newZip, enhanced)
	diff := 0
	for p, v := range old {
		if !bytes.Equal(v, after[p]) {
			diff++
			require(p == masterXML, "Unexpected difference %s", p)
		}
	}
	require(diff == 1 && bytes.Contains(after[masterXML], []byte("<StartingGold>12</StartingGold>")), "Wrong delta")
	after["UI/InGame.lua"] = []byte("changed")
	mustFail(t, func() { unpack(makezip(after), enhanced) })
}
func TestReferenceSources(t *testing.T) {
	path := os.Getenv("CIV5_REFERENCE")
	if path == "" {
		t.Skip("no reference")
	}
	b := get(path, 24<<20)
	base := unpack(b, original)
	raw := tree{}
	for p, v := range base {
		if strings.HasPrefix(p, "Mods/") {
			raw[strings.Replace(p, "CIV5GameOptions_RENAMED.xml", "CIV5GameOptions.xml", 1)] = v
		}
	}
	raw["Mods/Civ IV Diplomatic Features (v 10)/CvGameCore_Expansion2.dll"] = base["CvGameCore_Expansion2.dll"]
	x := &inputs{base: b}
	x.parse(raw)
	require(len(x.mods) == 8, "Expected eight manifests")
	z, ops := buildPack(x, "")
	require(bytes.Equal(z, b) && len(ops) == 0, "Original must be unchanged")
	x.mods[0].Meta = []byte("different")
	mustFail(t, func() { buildPack(x, "") })
}
