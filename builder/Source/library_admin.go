//go:build !player

package main

import (
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// This exact core uses numerical class slots. Lua resolves these names at runtime.
// Check the final exported database even if every individual mod passed inspection.
const fixedCore6E = "5f7e8b427c5577f8dfdcc47877bcec7f9aea4767243bb3161fff9dfbeea0ef7d"

func validateFunding(t tree) {
	xmlData := t[masterXML]
	core := hash(t["CvGameCore_Expansion2.dll"])
	if core != fixedCore6E && !strings.Contains(string(xmlData), "BUILDINGCLASS_C5U_PAID_") {
		return
	}
	var data struct {
		Rows []struct {
			ID   int
			Type string
		} `xml:"BuildingClasses>Row"`
	}
	check(xml.Unmarshal(xmlData, &data))
	verifyFunding(data.Rows, core)
}
func verifyFunding(rows []struct {
	ID   int
	Type string
}, core string) {
	slots := map[int]string{}
	markers := map[string]int{}
	for _, r := range rows {
		if r.ID >= 156 && r.ID <= 160 {
			require(slots[r.ID] == "", "Duplicate building class %d. Check building mods.", r.ID)
			slots[r.ID] = r.Type
		}
		if strings.HasPrefix(r.Type, "BUILDINGCLASS_C5U_PAID_") {
			markers[r.Type]++
		}
	}
	if len(markers) == 0 && core != fixedCore6E {
		return
	}
	require(core == fixedCore6E, "These vassal rules need the bundled Test 6E game DLL. Restore the recommended core.")
	for i := 1; i <= 5; i++ {
		want := fmt.Sprintf("BUILDINGCLASS_C5U_PAID_%d", i)
		require(slots[155+i] == want && markers[want] == 1, "Vassal conflict. The game DLL needs %s at class %d. Found %q. Restore the recommended diplomacy and building mods, then remove recent building changes.", want, 155+i, slots[155+i])
	}
}

type libraryScan struct {
	*inputs
	warnings []string
	origins  map[string]string
	tokens   map[string]string
	seen     map[string]bool
}

func modKey(m source) string { return identity([]source{m}) }
func (l *libraryScan) warn(p string, e any) {
	if len(l.warnings) < 80 {
		l.warnings = append(l.warnings, fmt.Sprintf("%s · %v", p, e))
	} else if len(l.warnings) == 80 {
		l.warnings = append(l.warnings, "Additional issues omitted. Choose a smaller folder.")
	}
}
func (l *libraryScan) add(m source, origin string) {
	_ = metadata(m)
	_, _ = dllDetails(m)
	k := modKey(m)
	if l.tokens[k] != "" {
		l.warn(origin, "Identical copy skipped · "+m.Name)
		return
	}
	id := m.ID
	if l.seen[id] {
		id = m.ID + "@" + k
		l.warn(origin, "Another version of "+m.Name+" is available. Select one copy.")
	}
	l.seen[m.ID] = true
	l.tokens[k] = id
	l.origins[k] = origin
	l.mods = append(l.mods, m)
}
func attempt(fn func()) (err any) { defer func() { err = recover() }(); fn(); return nil }
func (l *libraryScan) folder(root, label string) {
	expectDir(root)
	var files []string
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, e error) error {
		if e != nil {
			l.warn(p, e)
			if p == root {
				return e
			}
			return nil
		}
		if d.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			l.warn(d.Name(), "Skipped linked file or directory")
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		switch strings.ToLower(filepath.Ext(p)) {
		case ".zip", ".7z", ".civ5mod", ".modinfo":
			files = append(files, p)
			require(len(files) <= 4096, "Too many downloads. Choose a smaller folder.")
		case ".rar", ".civ6mod":
			l.warn(d.Name(), "Unsupported format")
		}
		return nil
	})
	check(err)
	for _, p := range files {
		rel, _ := filepath.Rel(root, p)
		origin := label + " · " + rel
		fault := attempt(func() {
			x := new(inputs)
			if strings.EqualFold(filepath.Ext(p), ".modinfo") {
				raw := get(p, 4<<20)
				var meta manifest
				check(xml.Unmarshal(raw, &meta))
				t := tree{filepath.Base(p): raw}
				for _, n := range meta.Files {
					name := clean(strings.TrimSpace(n))
					require(!strings.Contains(name, "\n") && !strings.Contains(name, "\r"), "Invalid filename")
					dir := filepath.Dir(p)
					for _, part := range strings.Split(filepath.ToSlash(filepath.Dir(name)), "/") {
						if part != "." {
							dir = filepath.Join(dir, part)
							if !exists(dir) {
								dir = caseFile(filepath.Dir(p), filepath.ToSlash(filepath.Dir(name)))
								expectDir(dir)
								break
							}
							expectDir(dir)
						}
					}
					path := filepath.Join(dir, filepath.Base(name))
					if !exists(path) {
						path = caseFile(filepath.Dir(p), name)
					}
					b := get(path, 64<<20)
					x.files++
					x.total += len(b)
					require(x.total <= 384<<20 && x.files <= 12000, "Mod exceeds size limit")
					t[name] = b
				}
				x.parse(t)
			} else {
				x.archive(get(p, 128<<20))
				require(x.base == nil, "Select original mods instead of a compiled pack")
			}
			for _, m := range x.mods {
				l.add(m, origin)
			}
			l.total += x.total
			l.files += x.files
		})
		if fault != nil {
			l.warn(origin, fault)
		}
		require(l.total <= 512<<20 && l.files <= 20000, "Too many files to scan together. Choose a smaller folder.")
	}
}
func caseFile(root, name string) string {
	p := root
	for _, part := range strings.Split(name, "/") {
		expectDir(p)
		list, e := os.ReadDir(p)
		check(e)
		found := ""
		for _, f := range list {
			if strings.EqualFold(part, f.Name()) {
				require(found == "", "Ambiguous filename %s", name)
				found = f.Name()
			}
		}
		require(found != "", "Missing declared file %s", name)
		p = filepath.Join(p, found)
	}
	return p
}
func scanLibrary(root, extra string) *libraryScan {
	l := &libraryScan{inputs: new(inputs), origins: map[string]string{}, tokens: map[string]string{}, seen: map[string]bool{}}
	if st, e := os.Stat(root); e == nil && st.Mode().IsRegular() {
		x := scan(root)
		require(x.base == nil, "Choose original mod sources")
		for _, m := range x.mods {
			l.add(m, "Archive · "+filepath.Base(root))
		}
	} else {
		l.folder(root, "Local")
	}
	if extra != "" && !strings.EqualFold(extra, root) {
		l.folder(extra, "Imported")
	}
	sort.SliceStable(l.mods, func(i, j int) bool {
		a, b := l.mods[i], l.mods[j]
		if a.Name == b.Name {
			return a.ID < b.ID
		}
		return a.Name < b.Name
	})
	return l
}

func extraConflicts(ms []source) {
	imports := map[string]string{}
	seen := map[string]bool{}
	for _, m := range ms {
		require(!seen[m.ID], "Choose only one version of %s.", m.Name)
		seen[m.ID] = true
		for _, f := range metadata(m).Files {
			if f.Import != "1" && !strings.EqualFold(f.Import, "true") {
				continue
			}
			path := strings.ToLower(filepath.Base(clean(f.Path)))
			if p := imports[path]; p != "" {
				panic(fmt.Sprintf("Both %s and %s import %s. Choose one UI or asset replacement.", p, m.Name, path))
			}
			imports[path] = m.Name
		}
	}
}

// The Recommended button must never auto-enable newly dropped files.
func orderedForReference(ms []source) (out []source) {
	defer func() {
		if recover() != nil {
			out = nil
		}
	}()
	return ordered(ms)
}
func bundledMods() string {
	exe, e := os.Executable()
	check(e)
	return filepath.Join(filepath.Dir(exe), "Recommended", "Civ5 Ultimate")
}
