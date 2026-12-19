//go:build !player

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type mapItem struct {
	ID, Title, Pack      string
	Tier                 int
	Script               bool
	Code, MainFile       string
	Width, Height, Bytes int
	Helpers              []string
	Files                tree `json:"-"`
}

func mapCatalog(root string) []mapItem {
	require(root != "", "Choose a local map folder or ZIP")
	var rows []mapItem
	total := 0
	add := func(group string, t tree, tier int) {
		validateMaps(t)
		for _, p := range names(t) {
			total += len(t[p])
			require(total <= 96<<20, "Map library exceeds 96 MiB")
			if !isMapRoot(p, t[p]) {
				continue
			}
			files := mapGroup(t, p)
			sum := digest(files)
			item := mapItem{ID: hash([]byte(group + "\n" + sum)), Title: mapName(p), Pack: group, Tier: tier, Script: p == sixScript || customLua(p), Files: files, Code: shortCode(sum), MainFile: p}
			if !item.Script {
				item.Width = int(binary.LittleEndian.Uint32(t[p][1:]))
				item.Height = int(binary.LittleEndian.Uint32(t[p][5:]))
			}
			for _, f := range names(files) {
				item.Bytes += len(files[f])
				if f != p {
					item.Helpers = append(item.Helpers, f)
				}
			}
			rows = append(rows, item)
			require(len(rows) <= 256, "Choose a smaller map folder")
		}
	}
	zipFile := func(group, path string) {
		defer func() {
			if e := recover(); e != nil {
				panic(fmt.Sprintf("%s — %v", group, e))
			}
		}()
		raw := get(path, 40<<20)
		tier := 2
		switch hash(raw) {
		case suggestedSHA:
			tier = 0
		case optionalSHA, atlasSHA:
			tier = 1
		}
		add(group, readMaps(raw, true), tier)
	}
	st, e := os.Lstat(root)
	check(e)
	if st.IsDir() {
		expectDir(root)
		loose := map[string]tree{}
		check(filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				expectDir(p)
				return nil
			}
			rel, e := filepath.Rel(root, p)
			check(e)
			switch strings.ToLower(filepath.Ext(p)) {
			case ".zip":
				zipFile(rel, p)
			case ".civ5map", ".lua":
				folder := filepath.Dir(rel)
				if folder == "." {
					folder = filepath.Base(root)
				}
				if loose[folder] == nil {
					loose[folder] = tree{}
				}
				require(loose[folder][d.Name()] == nil, "Duplicate map file %s", d.Name())
				raw := get(p, 16<<20)
				mapFile(d.Name(), raw)
				total += len(raw)
				require(total <= 96<<20, "Map library exceeds 96 MiB")
				loose[folder][d.Name()] = raw
			}
			return nil
		}))
		for group, t := range loose {
			for _, b := range t {
				total -= len(b)
			}
			add(group, t, 2)
		}
	} else {
		zipFile(filepath.Base(root), root)
	}
	require(len(rows) > 0, "No .Civ5Map files or map ZIPs found")
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Tier != b.Tier {
			return a.Tier < b.Tier
		}
		if a.Pack != b.Pack {
			return a.Pack < b.Pack
		}
		return a.Title < b.Title
	})
	return rows
}
func selectedMaps(root string, ids []string) tree {
	if len(ids) == 0 {
		return nil
	}
	need := map[string]bool{}
	for _, id := range ids {
		need[id] = true
	}
	t := tree{}
	for _, r := range mapCatalog(tidy(root)) {
		if need[r.ID] {
			delete(need, r.ID)
			for p, b := range r.Files {
				require(t[p] == nil || (!isMapRoot(p, b) && hash(b) == hash(t[p])), "Two selected maps use different copies of %s. Select just one.", p)
				t[p] = b
			}
		}
	}
	require(len(need) == 0, "Map files changed. Rescan and select your maps again.")
	validateMaps(t)
	return t
}
