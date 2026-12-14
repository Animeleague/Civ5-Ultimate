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

// Old receipts use a single DLC sibling name. New entries use an Assets-relative
// location prefixed by "Assets/" so identical folder names cannot collide.
func copyLocation(key string) string {
	if allowedFolder(key) {
		return "Assets/DLC/" + key
	}
	parts := strings.Split(key, "/")
	require(len(parts) >= 2 && parts[0] == "Assets" && strings.EqualFold(parts[len(parts)-1], pack), "Invalid pack location")
	for _, part := range parts[1:] {
		require(filepath.IsLocal(part) && part != "." && !strings.ContainsAny(part, "\\:") && strings.TrimRight(part, " .") == part, "Invalid pack path")
	}
	require(!strings.EqualFold(parts[1], "DLC") || (len(parts) > 3 && allowedFolder(parts[2])), "Protected DLC path")
	return key
}

func extraPacks(game string) map[string]string {
	assets := filepath.Join(game, "Assets")
	expectDir(assets)
	found := map[string]string{}
	check(filepath.WalkDir(assets, func(root string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() || root == assets {
			return nil
		}
		expectDir(root)
		rel, err := filepath.Rel(assets, root)
		check(err)
		rel = filepath.ToSlash(rel)
		if strings.EqualFold(rel, "DLC/"+pack) {
			return filepath.SkipDir
		}
		name := entry.Name()
		sibling := strings.EqualFold(filepath.Dir(rel), "DLC") && allowedFolder(name)
		if !sibling && !strings.EqualFold(name, pack) {
			return nil
		}
		p := filepath.Join(root, descriptor)
		if !exists(p) || !recognised(get(p, 1<<20)) {
			require(sibling, "Unrecognised MP_MODSPACK at %s. Review this folder before installing.", root)
			return nil
		}
		key := "Assets/" + rel
		if sibling {
			key = name
		} else {
			copyLocation(key)
			expectDir(filepath.Join(root, "Mods"))
		}
		t := readTree(root)
		ensureSingle(t)
		found[key] = digest(t)
		return filepath.SkipDir
	}))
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
			location := copyLocation(n)
			src := filepath.Join(game, filepath.FromSlash(location))
			dst := filepath.Join(archive, n)
			if strings.Contains(n, "/") {
				// Check every ancestor again, including when replaying a receipt.
				parent := game
				for _, part := range strings.Split(location, "/") {
					parent = filepath.Join(parent, part)
					if parent != src {
						expectDir(parent)
					}
				}
				dst = filepath.Join(dir, "legacy-"+hash([]byte(n)))
			}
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
