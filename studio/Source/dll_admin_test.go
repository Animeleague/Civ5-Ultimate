//go:build !player

package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestBundledDLL(t *testing.T) {
	count := 0
	for _, m := range sortedMods() {
		files, core := dllDetails(m)
		if len(files) > 0 || core {
			require(core && len(files) == 1 && gameDLL(m) != "", "Wrong DLL badge")
			count++
		}
	}
	require(count == 1, "Expected one game DLL")
}
func TestDLLKinds(t *testing.T) {
	f := func(name, action string) ([]string, bool) {
		return dllDetails(source{Meta: []byte("<Mod><Files><File>" + name + "</File></Files><Actions>" + action + "</Actions></Mod>")})
	}
	paths, core := f("bin\\CvGameCore_Expansion2.DLL", "")
	require(len(paths) == 1 && core, "Missing nested game DLL")
	paths, core = f("Lib.Helper.DlL", "")
	require(len(paths) == 1 && !core, "Helper confused with game DLL")
	_, core = f("Library.dll", "<SetDllPath>Library.dll</SetDllPath>")
	require(core, "Missing explicit DLL action")
	paths, core = f("readme.dll.txt", "<!-- SetDllPath -->")
	require(len(paths) == 0 && !core, "Unexpected badge")
}
func TestBlockTwoDLLs(t *testing.T) {
	rows := []item{{ID: "a", Name: "Diplomacy", GameDLL: true}, {ID: "b", Name: "Other DLL", GameDLL: true, Issue: "unsupported"}, {ID: "c", Name: "Helper", DLLs: []string{"helper.dll"}}}
	checkSelection(rows, map[string]bool{"a": true, "c": true})
	mustFail(t, func() { checkSelection(rows, map[string]bool{"b": true}) })
	defer func() {
		msg := fmt.Sprint(recover())
		require(strings.Contains(msg, "Diplomacy") && strings.Contains(msg, "Other DLL"), "Conflict must name both: %s", msg)
	}()
	checkSelection(rows, map[string]bool{"a": true, "b": true})
}
