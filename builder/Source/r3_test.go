//go:build !player

package main

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"hash/adler32"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDLCBeforeReplacement(t *testing.T) {
	for _, p := range []string{"Expansion/Expansion1.Civ5Pkg", "Expansion/CvGameCore_Expansion1.dll", "Expansion2/Expansion2.Civ5Pkg", "Expansion2/CvGameCore_Expansion2.dll"} {
		g := game(t)
		old := tree{descriptor: pkg(), "Mods/custom": {3}}
		writeTree(pathInGame(g), old)
		missing := filepath.Join(g, "Assets", "DLC", p)
		check(os.Remove(missing))
		for i := 0; i < 2; i++ {
			mustFail(t, func() { deploy(g, mockPack(g), profile, false, true) })
			validateInstalled(g, old)
			require(!exists(filepath.Join(g, "Civ5PackBackups")), "Touched shelf before checks")
			if i == 0 {
				save(missing, nil)
			}
		}
	}
}
func TestPreviousAndRenamedPacks(t *testing.T) {
	g := game(t)
	old := tree{descriptor: pkg(), "Mods/old": {5}}
	extra := tree{descriptor: pkg(), "Mods/older": {9}}
	copyDir := filepath.Join(g, "Assets/DLC/Old Custom DLC")
	keep := filepath.Join(g, "Assets/DLC/Other")
	writeTree(keep, tree{descriptor: []byte("<Civ5Package><GUID>other</GUID></Civ5Package>")})
	writeTree(copyDir, extra)
	writeTree(pathInGame(g), old)
	deploy(g, mockPack(g), profile, false, true)
	validateInstalled(g, mockPack(g))
	require(!exists(copyDir) && exists(keep), "Wrong pack moved")
	deploy(g, nil, "", true, true)
	validateInstalled(g, old)
	require(digest(readTree(copyDir)) == digest(extra) && exists(keep), "Restore failed")
	mustFail(t, func() { withCopies(g, t.TempDir(), extraPacks(g), false, func() { panic("forced rollback") }) })
	require(digest(readTree(copyDir)) == digest(extra), "Duplicate rollback failed")
}
func TestRefuseUnrelatedPackage(t *testing.T) {
	g := game(t)
	a := mockPack(g)
	writeTree(pathInGame(g), tree{descriptor: []byte("<Civ5Package/>")})
	mustFail(t, func() { deploy(g, a, profile, false, true) })
	require(string(get(filepath.Join(pathInGame(g), descriptor), 1024)) == "<Civ5Package/>", "Unrelated package affected")
}
func TestLogBindingAndDamage(t *testing.T) {
	var s strings.Builder
	for _, tag := range []string{"G", "T"} {
		b := []byte(tag + " payload")
		sum := adler32.Checksum(b)
		fmt.Fprintf(&s, "[abc] Capture: C5R3|abc|%s|1|%s|\r\nC5R3|abc|%sEND|1|%d|%d|\r\n", tag, hex.EncodeToString(b), tag, sum&65535, sum>>16)
	}
	raw := []byte(s.String() + "C5R3|abc|DONE|\r\n")
	g, l := decodeLog(raw, "abc")
	require(string(g) == "G payload" && string(l) == "T payload", "Wrong export")
	mustFail(t, func() { decodeLog(raw, "other") })
	mustFail(t, func() { decodeLog(raw[:len(raw)-7], "abc") })
	mustFail(t, func() { decodeLog(bytes.Replace(raw, []byte("47"), []byte("48"), 1), "abc") })
	mustFail(t, func() { decodeLog(append(raw, raw...), "abc") })
}
func TestNewModAndSubset(t *testing.T) {
	m := additional()
	g := []byte("<Units></Units><Name>MPMP_MAKER_DLL</Name><Eras><Row><Type>ERA_ANCIENT</Type><StartingGold>12</StartingGold><StartingExploreUnits>0</StartingExploreUnits><StartingDefenseUnits>1</StartingDefenseUnits></Row></Eras>")
	l := []byte("<Replace Tag=\"TAG\"/>")
	ops := validateExport([]source{m}, g, l)
	require(len(ops) == 1, "New numeric mod not checked")
	mustFail(t, func() { validateExport([]source{m}, bytes.Replace(g, []byte("12"), []byte("13"), 1), l) })
	ms := os.Getenv("CIV5_MODS")
	if ms == "" {
		return
	}
	x := scan(ms)
	var originals []source
	for _, m := range x.mods {
		if !isGold(m) {
			originals = append(originals, m)
		}
	}
	x.mods = originals
	require(len(x.mods) == 8, "Expected 8 sources")
	for _, m := range x.mods {
		require(known(m), "Source checksum differs")
	}
	for mask := 1; mask < 256; mask++ {
		var picked []source
		for i, m := range x.mods {
			if mask&(1<<i) != 0 {
				picked = append(picked, m)
			}
		}
		_, mod := setupMod(picked, "11111111111111111111111111111111")
		var parsed inputs
		parsed.parse(mod)
		require(len(parsed.mods) == 1, "Expected one export helper")
		expected := 0
		for _, m := range picked {
			expected += len(m.DB)
		}
		require(len(parsed.mods[0].DB) == expected, "Wrong action count")
		t1 := assemble(tree{descriptor: pkg(), "UI/InGame.lua": []byte("base")}, picked, g, l)
		for i, m := range x.mods {
			prefix := fmt.Sprintf("Mods/%s (v %d)/", m.Name, m.Version)
			found := false
			for p := range t1 {
				if strings.HasPrefix(p, prefix) {
					found = true
				}
			}
			require(found == (mask&(1<<i) != 0), "Wrong mod included in subset %d", mask)
			if m.Name == "Civ IV Diplomatic Features" {
				require(found == (t1["CvGameCore_Expansion2.dll"] != nil), "DLL selection failed")
			}
		}
	}
}
