//go:build !player

package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type relation struct {
	ID   string `xml:"id,attr"`
	Name string `xml:"title,attr"`
	Min  int    `xml:"minversion,attr"`
	Max  int    `xml:"maxversion,attr"`
}
type details struct {
	Deps   []relation `xml:"Dependencies>Mod"`
	Refs   []relation `xml:"References>Mod"`
	Blocks []relation `xml:"Blocks>Mod"`
	Paths  []string   `xml:"Actions>OnGetDLLPath>SetDllPath"`
	Files  []struct {
		Import string `xml:"import,attr"`
		Path   string `xml:",chardata"`
	} `xml:"Files>File"`
}

func metadata(m source) details { var d details; check(xml.Unmarshal(m.Meta, &d)); return d }
func gameDLL(m source) string {
	files, core := dllDetails(m)
	if !core {
		return ""
	}
	d := metadata(m)
	require(len(d.Paths) <= 1, "Multiple DLL actions in %s", m.Name)
	path := ""
	if len(d.Paths) > 0 {
		path = strings.ToLower(clean(strings.TrimSpace(d.Paths[0])))
	}
	for _, f := range files {
		k := strings.ToLower(clean(f))
		base := filepath.Base(k)
		if k == path {
			continue
		}
		require(base == "cvgamecore_expansion2.dll" || base == "cvgamecoredll_expansion2.dll", "Unexpected helper DLL or non-BNW core in %s", m.Name)
		require(path == "", "More than one DLL in %s", m.Name)
		path = k
	}
	require(path != "" && len(m.Files[path]) > 0, "Missing declared game DLL in %s", m.Name)
	verifyCore(m.Files[path])
	return path
}
func ordered(ms []source) []source {
	by := map[string]source{}
	state := map[string]int{}
	for _, m := range ms {
		require(state[m.ID] == 0, "Duplicate source %s", m.Name)
		state[m.ID] = 1
		by[m.ID] = m
	}
	var out []source
	var visit func(source)
	visit = func(m source) {
		if state[m.ID] == 3 {
			return
		}
		require(state[m.ID] != 2, "Circular dependency involving %s", m.Name)
		state[m.ID] = 2
		d := metadata(m)
		for i, links := range [][]relation{d.Deps, d.Refs, d.Blocks} {
			for _, r := range links {
				x, ok := by[strings.ToLower(r.ID)]
				ok = ok && x.Version >= r.Min && (r.Max == 0 || x.Version <= r.Max)
				label := r.Name
				if label == "" {
					label = r.ID
				}
				if i == 2 {
					require(!ok, "%s conflicts with %s", m.Name, x.Name)
					continue
				}
				if i == 0 {
					require(ok, "%s requires a compatible version of %s. Check its mod dependencies.", m.Name, label)
				}
				if ok && !(i == 1 && state[x.ID] == 2) {
					visit(x)
				}
			}
		}
		state[m.ID] = 3
		out = append(out, m)
	}
	for _, m := range ms {
		visit(m)
	}
	return out
}
func simple(m source) (ops []change, ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	ops = changes(m)
	return ops, true
}

var dangerousDelete = regexp.MustCompile("(?is)\\bdelete\\s+from\\s+[a-z0-9_]+\\s*(;|$)")

func inspectGeneral(m source) {
	core := gameDLL(m)
	d := metadata(m)
	for _, f := range d.Files {
		p := strings.ToLower(clean(f.Path))
		if p == core || strings.HasSuffix(p, ".pdb") {
			continue
		}
		require(asset(p), "Unsupported asset %s", f.Path)
		if strings.HasSuffix(p, ".lua") {
			require(plainLua(m.Files[p]), "Expected Lua source in %s", p)
		}
	}
	for _, p := range scriptPaths(m) {
		k := strings.ToLower(clean(p))
		base := filepath.Base(k)
		require(len(m.Files[k]) > 0 && hookName.MatchString(base) && base != "ingame.lua" && base != "cityview.lua" && base != "leaderheadroot.lua", "Invalid add-in %s", p)
	}
	for _, p := range m.DB {
		k := strings.ToLower(clean(p))
		raw := m.Files[k]
		require(len(raw) > 0 && (strings.HasSuffix(k, ".sql") || strings.HasSuffix(k, ".xml")), "Missing or unsupported database action %s", p)
		if strings.HasSuffix(k, ".sql") {
			require(!dangerousDelete.Match(raw), "Unconditional SQL delete in %s", p)
		}
	}
	dec := xml.NewDecoder(bytes.NewReader(m.Meta))
	var stack []string
	for {
		tok, e := dec.Token()
		if e != nil {
			break
		}
		switch a := tok.(type) {
		case xml.StartElement:
			stack = append(stack, a.Name.Local)
			if len(stack) >= 3 && stack[1] == "Actions" {
				path := strings.Join(stack[2:], "/")
				require(path == "OnModActivated" || path == "OnModActivated/UpdateDatabase" || path == "OnGetDLLPath" || path == "OnGetDLLPath/SetDllPath", "Unsupported action %s", path)
			}
		case xml.EndElement:
			stack = stack[:len(stack)-1]
		}
	}
}
func dependencyIDs(m source) []string {
	var ids []string
	for _, d := range metadata(m).Deps {
		ids = append(ids, strings.ToLower(d.ID))
	}
	sort.Strings(ids)
	return ids
}
func declaredCore(ms []source) string {
	seen := ""
	for _, m := range ms {
		if _, core := dllDetails(m); core {
			require(seen == "", "Competing DLLs: %s and %s", seen, m.Name)
			seen = m.Name
		}
	}
	return seen
}
func generic(m source) bool {
	if _, ok := recipeFor(m); ok || isGold(m) {
		return false
	}
	_, ok := simple(m)
	return !ok
}
func badFile(m source, f string) {
	if e := recover(); e != nil {
		panic(fmt.Errorf("%s / %s: %v", m.Name, f, e))
	}
}
