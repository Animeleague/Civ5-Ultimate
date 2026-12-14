//go:build !player

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type mapItem struct {
	ID, Title, Pack string
	Script          bool
	Files           tree `json:"-"`
}

func mapCatalog(root string) []mapItem {
	require(root != "", "Choose a local map folder or ZIP")
	var rows []mapItem
	total := 0
	add := func(group string, t tree) {
		validateMaps(t)
		for _, p := range names(t) {
			total += len(t[p])
			require(total <= 96<<20, "Map library exceeds 96 MiB")
			if p == sixHelper {
				continue
			}
			files := tree{p: t[p]}
			if p == sixScript {
				files[sixHelper] = t[sixHelper]
			}
			rows = append(rows, mapItem{hash([]byte(group + "\n" + digest(files))), mapName(p), group, p == sixScript, files})
			require(len(rows) <= 256, "Choose a smaller map folder")
		}
	}
	zipFile := func(group, path string) {
		defer func() {
			if e := recover(); e != nil {
				panic(fmt.Sprintf("%s — %v", group, e))
			}
		}()
		add(group, readMaps(get(path, 40<<20), true))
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
			add(group, t)
		}
	} else {
		zipFile(filepath.Base(root), root)
	}
	require(len(rows) > 0, "No .Civ5Map files or map ZIPs found")
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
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
				require(t[p] == nil, "Two selected maps use %s. Select just one.", p)
				t[p] = b
			}
		}
	}
	require(len(need) == 0, "Map files changed. Rescan and select your maps again.")
	validateMaps(t)
	return t
}
