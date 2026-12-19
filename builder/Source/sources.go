//go:build !player

package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"github.com/bodgit/sevenzip"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type manifest struct {
	XMLName xml.Name `xml:"Mod"`
	ID      string   `xml:"id,attr"`
	Version int      `xml:"version,attr"`
	DB      []string `xml:"Actions>OnModActivated>UpdateDatabase"`
	Name    string   `xml:"Properties>Name"`
	Entry   []string `xml:"EntryPoints>EntryPoint"`
	Files   []string `xml:"Files>File"`
}

// Each expansion ships a different file by this name. Target BNW specifically.
func eraFile(game string) string {
	p := filepath.Join(game, "Assets", "DLC", "Expansion2", "Gameplay", "XML", "GameInfo", "CIV5Eras.xml")
	require(exists(p), "The Brave New World era file is missing at %s", p)
	return p
}

func makezip(t tree) []byte                   { return makeArchive(t, false) }
func makeArchive(t tree, isFresh bool) []byte { return archiveAs(t, isFresh, false) }
func archiveAs(t tree, isFresh, fromProfile bool) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	if fromProfile {
		check(w.SetComment("CIV5-OFFLINE-R4"))
	} else if isFresh {
		check(w.SetComment("CIV5-FRESH-R3"))
	} else if _, ok := t[masterXML]; ok && len(t) == 798 {
		check(w.SetComment("CIV5-BASE8-R2"))
	}
	// The package descriptor declares these directories even for a data-only mod.
	for _, dir := range []string{"Mods/", "UI/"} {
		h := &zip.FileHeader{Name: pack + "/" + dir, ModifiedDate: 0x5821}
		h.SetMode(os.ModeDir | 0755)
		_, e := w.CreateHeader(h)
		check(e)
	}
	for _, p := range names(t) {
		h := &zip.FileHeader{Name: pack + "/" + p, Method: zip.Deflate, ModifiedDate: 0x5821}
		h.SetMode(0644)
		f, e := w.CreateHeader(h)
		check(e)
		_, e = f.Write(t[p])
		check(e)
	}
	check(w.Close())
	return b.Bytes()
}

type source struct {
	ID      string
	Name    string
	Version int
	Hash    string
	Meta    []byte `json:"-"`
	Files   tree   `json:"-"`
	DB      []string
}

func clean(p string) string {
	p = strings.ReplaceAll(p, "\\", "/")
	require(p != "" && filepath.IsLocal(p) && !strings.ContainsAny(p, ":\x00") && filepath.ToSlash(filepath.Clean(p)) == p, "Invalid input path %s", p)
	return p
}

type inputs struct {
	loggingOff bool
	mods       []source
	base       []byte
	total      int
	files      int
}

func (x *inputs) readArchive(b []byte) tree {
	out := tree{}
	seen := map[string]bool{}
	add := func(p string, n uint64, mode os.FileMode, open func() (io.ReadCloser, error)) {
		if mode.IsDir() {
			return
		}
		p = clean(p)
		key := strings.ToLower(p)
		require(mode.IsRegular() && !seen[key] && n <= 64<<20, "Duplicate, non-file or oversized entry %s", p)
		seen[key] = true
		x.files++
		x.total += int(n)
		require(x.total <= 384<<20 && x.files <= 12000, "Input archives exceed the 384 MiB or 12,000 file limit")
		f, e := open()
		check(e)
		v, e := io.ReadAll(io.LimitReader(f, int64(n)+1))
		check(e)
		check(f.Close())
		require(uint64(len(v)) == n, "Invalid length for %s", p)
		out[p] = v
	}
	if bytes.HasPrefix(b, []byte{'7', 'z', 0xbc, 0xaf, 0x27, 0x1c}) {
		z, e := sevenzip.NewReader(bytes.NewReader(b), int64(len(b)))
		check(e)
		for _, f := range z.File {
			add(f.Name, f.UncompressedSize, f.Mode(), f.Open)
		}
	} else {
		z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
		check(e)
		for _, f := range z.File {
			add(f.Name, f.UncompressedSize64, f.Mode(), f.Open)
		}
	}
	return out
}

var idPattern = regexp.MustCompile("^[a-f0-9]{8}(-[a-f0-9]{4}){3}-[a-f0-9]{12}$")

func (x *inputs) parse(t tree) {
	index := map[string]string{}
	for p := range t {
		k := strings.ToLower(clean(p))
		require(index[k] == "", "Ambiguous source path %s", p)
		index[k] = p
	}
	start := len(x.mods)
	for _, p := range names(t) {
		if !strings.HasSuffix(strings.ToLower(p), ".modinfo") {
			continue
		}
		var m manifest
		check(xml.Unmarshal(t[p], &m))
		id := strings.ToLower(m.ID)
		require(idPattern.MatchString(id) && m.Version > 0 && len(m.Files) > 0, "Bad manifest %s", p)
		for _, v := range x.mods {
			require(v.ID != id, "Duplicate mod %s. Keep only one copy.", id)
		}
		files := tree{}
		prefix := p[:strings.LastIndex(p, "/")+1]
		for _, n := range m.Files {
			n = strings.ToLower(clean(strings.TrimSpace(n)))
			key := index[strings.ToLower(prefix)+n]
			require(key != "", "%s is missing %s", p, n)
			_, dup := files[n]
			require(!dup, "Duplicate file declaration: %s", n)
			files[n] = t[key]
		}
		x.mods = append(x.mods, source{id, m.Name, m.Version, hash(t[p]), t[p], files, m.DB})
	}
	require(len(x.mods) > start, "No .modinfo found. Choose extracted mods or individual mod downloads.")
}
func (x *inputs) archive(b []byte) {
	if hash(b) == origHash {
		require(x.base == nil, "Duplicate original archive")
		x.base = b
		return
	}
	z := x.readArchive(b)
	x.parse(z)
}
func scan(input string) *inputs {
	x := new(inputs)
	st, e := os.Lstat(input)
	check(e)
	if st.Mode().IsRegular() {
		x.archive(get(input, 128<<20))
	} else {
		all := readTree(input)
		raw := tree{}
		for _, p := range names(all) {
			switch strings.ToLower(filepath.Ext(p)) {
			case ".zip", ".civ5mod", ".7z":
				x.archive(all[p])
			case ".rar", ".civ6mod":
				panic(fmt.Errorf("Unsupported download %s. Extract the Civ V mod first.", p))
			default:
				raw[p] = all[p]
			}
		}
		for p := range raw {
			if strings.HasSuffix(strings.ToLower(p), ".modinfo") {
				x.parse(raw)
				break
			}
		}
	}
	require(len(x.mods) > 0 || x.base != nil, "Empty source selection. Choose a folder of Civ V downloads or extracted .modinfo folders.")
	return x
}
func archiveSources(mods []source) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, m := range mods {
		put := func(p string, v []byte) { f, e := w.Create(m.ID + "/" + p); check(e); _, e = f.Write(v); check(e) }
		put(m.ID+".modinfo", m.Meta)
		for _, p := range names(m.Files) {
			put(p, m.Files[p])
		}
	}
	check(w.Close())
	return b.Bytes()
}

// Verify the complete inputs when reusing a previously compiled database.
func compareSource(m source, base tree) bool {
	for p, v := range base {
		if !strings.HasSuffix(p, ".modinfo") {
			continue
		}
		var info manifest
		check(xml.Unmarshal(v, &info))
		if !strings.EqualFold(info.ID, m.ID) {
			continue
		}
		require(m.Version == info.Version && bytes.Equal(v, m.Meta), "Changed version or manifest for %s. The compiled database cannot be reused.", m.Name)
		for _, rel := range info.Files {
			rel = clean(rel)
			path := p[:strings.LastIndex(p, "/")+1] + rel
			switch rel {
			case "CvGameCore_Expansion2.dll":
				path = rel
			case "XML/Gameplay/CIV5GameOptions.xml":
				path = strings.TrimSuffix(path, ".xml") + "_RENAMED.xml"
			}
			expected, ok := base[path]
			require(ok && bytes.Equal(expected, m.Files[strings.ToLower(rel)]), "Changed input %s in %s. New in-game data required.", rel, m.Name)
		}
		return true
	}
	return false
}
