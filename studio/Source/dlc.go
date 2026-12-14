package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func checkExpansions(game string) {
	var missing []string
	for _, d := range []struct{ name, folder, stem string }{
		{"Gods & Kings", "Expansion", "Expansion1"},
		{"Brave New World", "Expansion2", "Expansion2"},
	} {
		root := filepath.Join(game, "Assets", "DLC", d.folder)
		info, e := os.Lstat(root)
		ok := e == nil && info.IsDir() && info.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0
		if ok {
			for _, p := range []string{d.stem + ".Civ5Pkg", "CvGameCore_" + d.stem + ".dll"} {
				st, e := os.Lstat(filepath.Join(root, p))
				if e != nil || !st.Mode().IsRegular() || st.Size() == 0 {
					ok = false
					break
				}
			}
		}
		if !ok {
			missing = append(missing, d.name)
		}
	}
	require(len(missing) == 0, "Missing or incomplete expansion files for %s. Install or verify the expansion(s) in Steam and run this installer again. No DLC has been replaced.", strings.Join(missing, " and "))
}
func recognised(b []byte) bool {
	var p struct {
		XMLName xml.Name `xml:"Civ5Package"`
		GUID    string
	}
	return xml.Unmarshal(b, &p) == nil && strings.EqualFold(strings.Trim(strings.TrimSpace(p.GUID), "{}"), "b5932ae4-0f4f-498f-9333-e2d31b20e095")
}
func allowedFolder(n string) bool {
	name := strings.ToLower(n)
	return filepath.IsLocal(n) && filepath.Base(n) == n && n != "." && !strings.ContainsAny(n, "\\/:") && !strings.HasPrefix(name, "expansion") && !strings.HasPrefix(name, "dlc_") && name != "ui_bc1" && !strings.EqualFold(n, pack)
}

// Only move sibling directories identified by the MPMPM descriptor and GUID.
// A second package in the same folder makes the owner ambiguous.
func extraPacks(game string) map[string]string {
	dlc := filepath.Join(game, "Assets", "DLC")
	entries, e := os.ReadDir(dlc)
	check(e)
	found := map[string]string{}
	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() || !allowedFolder(name) {
			continue
		}
		root := filepath.Join(dlc, name)
		p := filepath.Join(root, descriptor)
		if !exists(p) {
			continue
		}
		expectDir(root)
		if !recognised(get(p, 1<<20)) {
			continue
		}
		t := readTree(root)
		ensureSingle(t)
		found[name] = digest(t)
	}
	return found
}
func ensureSingle(t tree) {
	require(recognised(t[descriptor]), "Unrecognised MP_MODSPACK. Move it outside Assets before continuing.")
	for n := range t {
		require(n == descriptor || !strings.EqualFold(filepath.Ext(n), ".Civ5Pkg"), "Another DLC shares this modpack folder. Separate it before installing.")
	}
}
func withCopies(game, dir string, copies map[string]string, restore bool, fn func()) {
	type move struct{ from, to string }
	var done []move
	defer func() {
		if err := recover(); err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				shift(done[i].to, done[i].from)
			}
			panic(err)
		}
	}()
	if len(copies) > 0 {
		archive := filepath.Join(dir, "copies")
		if restore {
			expectDir(archive)
		} else {
			directory(archive)
		}
		for n, h := range copies {
			require(allowedFolder(n), "Invalid backup name")
			src, dst := filepath.Join(game, "Assets", "DLC", n), filepath.Join(archive, n)
			if restore {
				src, dst = dst, src
			}
			t := readTree(src)
			ensureSingle(t)
			require(digest(t) == h, "Pack changed at %s", src)
			fmt.Println("Moving previous pack from", src, "to", dst)
			shift(src, dst)
			done = append(done, move{src, dst})
		}
	}
	fn()
}
