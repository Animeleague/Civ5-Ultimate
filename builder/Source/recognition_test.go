//go:build !player

package main

import (
	"bytes"
	"strings"
	"testing"
)

func scriptExample() source {
	var x inputs
	x.parse(tree{"Example.modinfo": []byte(`<Mod id="be4edc54-5be5-4eda-bbf9-864582c01123" version="11"><Properties><Name>Observer</Name></Properties><Files><File import="0">Lua/Monitor.lua</File></Files><EntryPoints><EntryPoint type="InGameUIAddin" file="Lua/Monitor.lua" /></EntryPoints></Mod>`), "Lua/Monitor.lua": []byte(`print("observer loaded")`)})
	return x.mods[0]
}
func TestNewSourcesOnly(t *testing.T) {
	m := additional()
	m.Meta = bytes.ReplaceAll(m.Meta, []byte("change.xml"), []byte("change.sql"))
	m.DB = []string{"change.sql"}
	m.Files = tree{"change.sql": []byte("UPDATE Eras SET StartingGold=675 WHERE Type='ERA_ANCIENT';")}
	a := scriptExample()
	require(inspectMod(a) == "" && inspectMod(m) == "", "Unrecognised standalone source")
	ms := []source{m, a}
	checkCombination(ms)
	out, ops := offlineTree(ms)
	require(len(ops) == 1 && bytes.Contains(out[masterXML], []byte("<StartingGold>675</StartingGold>")), "Missing SQL update")
	require(bytes.Contains(out["UI/InGame.lua"], []byte(`ContextPtr:LoadNewContext("Monitor")`)) && bytes.Equal(out["Mods/Observer (v 11)/Lua/Monitor.lua"], a.Files["lua/monitor.lua"]), "Missing script")
	require(len(unpack(archiveAs(out, false, true), offline)) == len(out), "Missing files")
	mustFail(t, func() { checkCombination([]source{a, a}) })
	mustFail(t, func() { checkCombination([]source{m, additional()}) })
	mustFail(t, func() { checkCombination([]source{m, goldSource(t)}) })
	m.Files["change.sql"] = append(m.Files["change.sql"], []byte("DELETE FROM Eras;")...)
	require(inspectMod(m) != "", "Partial SQL accepted")
	a.Files["lua/monitor.lua"] = []byte{27, 76, 117, 97}
	require(inspectMod(a) != "", "Binary input accepted")
	a = scriptExample()
	a.Meta = bytes.ReplaceAll(a.Meta, []byte("Monitor.lua"), []byte("InGame.lua"))
	a.Files = tree{"lua/ingame.lua": []byte("print(1)")}
	require(inspectMod(a) != "", "UI override accepted")
}
func TestVersionChangeAndNewValues(t *testing.T) {
	for _, m := range sortedMods() {
		if m.ID == goldID {
			continue
		}
		m.Version = 315
		m.Meta = []byte(strings.Replace(string(m.Meta), `<Mod id="`+m.ID+`" version="1"`, `<Mod id="`+m.ID+`" version="315"`, 1))
		m.Meta = append(m.Meta, '\n')
		m.Hash = hash(m.Meta)
		require(!known(m) && inspectMod(m) == "", "Version-only update blocked for %s", m.Name)
		if m.ID == scoutID {
			k := strings.ToLower(m.DB[0])
			m.Files[k] = bytes.ReplaceAll(m.Files[k], []byte(`StartingExploreUnits="1"`), []byte(`StartingExploreUnits="3"`))
			out, _ := offlineTree([]source{m})
			v := section(lookupRow(section(out[masterXML], "Eras"), "ERA_ANCIENT"), "StartingExploreUnits")
			require(string(v) == "3", "Updated original source ignored")
		}
	}
}
