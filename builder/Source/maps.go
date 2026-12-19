package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Keep map files outside the gameplay ZIP. Both components have their own
// checksum and the original DLC can still be compared byte for byte.
const mapMark = "CIV5-MAPS-1!"
const maxMapBytes = 32 << 20
const sixScript = "Six Corners.lua"
const sixHelper = "CopyFunctions.lua"

func mapName(p string) string {
	switch p {
	case "8 continents v2.Civ5Map":
		return "Eight Continents v2"
	case "CrazyHouse.Civ5Map":
		return "House of Madness"
	case sixScript:
		return "Six Corners"
	}
	return strings.TrimSuffix(p, filepath.Ext(p))
}
func mapTitles(t tree) []string {
	var titles []string
	for p := range t {
		if isMapRoot(p, t[p]) {
			titles = append(titles, mapName(p))
		}
	}
	sort.Strings(titles)
	return titles
}
func mapFile(p string, b []byte) {
	require(len(p) <= 170 && utf8.ValidString(p) && filepath.IsLocal(p) && filepath.Base(p) == p && strings.TrimSpace(p) == p && !strings.ContainsAny(p, "/\\:*?\"<>|") && !strings.HasPrefix(p, "."), "Invalid map name %q", p)
	for _, c := range p {
		require(unicode.IsPrint(c), "Invalid map name")
	}
	switch p {
	case sixScript:
		require(hash(b) == "f849c7a6aeb80e06cd3e3475613e9a1bf20052db0714fef489cb0385f21613c0", "Six Corners script differs from the supported version")
	case sixHelper:
		require(hash(b) == "a382c1ccae50065149076671b6d66eb9eac3acffd9d0d1b213e0e3d049ef664e", "Six Corners helper differs from the supported version")
	default:
		if customLua(p) {
			scriptSource(p, b)
			return
		}
		require(strings.EqualFold(filepath.Ext(p), ".Civ5Map") && len(b) >= 32 && len(b) <= 16<<20, "Expected a Civ V map at %s", p)
		w, h := binary.LittleEndian.Uint32(b[1:]), binary.LittleEndian.Uint32(b[5:])
		require(w > 0 && w <= 2048 && h > 0 && h <= 2048 && uint64(w)*uint64(h) <= uint64(len(b)), "Invalid map dimensions in %s", p)
	}
}
func validateMaps(t tree) {
	require(len(t) <= 128, "Too many map files")
	seen := map[string]bool{}
	total := 0
	for p, b := range t {
		mapFile(p, b)
		k := strings.ToLower(p)
		require(!seen[k], "Duplicate map filename %s", p)
		seen[k] = true
		total += len(b)
		require(total <= maxMapBytes, "Maps exceed 32 MiB")
	}
	validateScripts(t)
	require((t[sixScript] == nil) == (t[sixHelper] == nil), "Six Corners needs both Lua files")
}
func mapZip(t tree) []byte {
	validateMaps(t)
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, p := range names(t) {
		f, e := w.Create(p)
		check(e)
		_, e = f.Write(t[p])
		check(e)
	}
	check(w.Close())
	return b.Bytes()
}
func readMaps(b []byte, source bool) tree {
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	check(e)
	require(len(z.File) <= 1024, "Too many entries in map archive")
	t := tree{}
	var total uint64
	for _, f := range z.File {
		if f.FileInfo().IsDir() {
			continue
		}
		p := f.Name
		require(filepath.IsLocal(p) && !strings.ContainsAny(p, "\\:") && filepath.ToSlash(filepath.Clean(p)) == p && f.Mode().IsRegular(), "Invalid map archive path %s", p)
		if source {
			if strings.HasPrefix(p, "__MACOSX/") {
				continue
			}
			p = filepath.Base(p)
			ext := strings.ToLower(filepath.Ext(p))
			if ext != ".civ5map" && ext != ".lua" {
				continue
			}
		}
		require(f.UncompressedSize64 <= 16<<20 && t[p] == nil, "Oversized or duplicate map %s", p)
		total += f.UncompressedSize64
		require(total <= maxMapBytes, "Map pack exceeds 32 MiB")
		r, e := f.Open()
		check(e)
		v, e := io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
		check(e)
		check(r.Close())
		require(len(v) == int(f.UncompressedSize64), "Truncated map %s", p)
		t[p] = v
	}
	validateMaps(t)
	require(len(t) > 0, "No .Civ5Map files found in this ZIP")
	return t
}
func withMaps(setup []byte, t tree) []byte {
	if len(t) == 0 {
		return setup
	}
	z := mapZip(t)
	setup = append(setup, z...)
	setup = append(setup, hash(z)...)
	setup = binary.LittleEndian.AppendUint64(setup, uint64(len(z)))
	return append(setup, mapMark...)
}
func splitMaps(b []byte) ([]byte, tree) {
	if !bytes.HasSuffix(b, []byte(mapMark)) {
		return b, nil
	}
	end := len(b) - len(mapMark) - 72
	require(end > 0, "Incomplete map payload")
	n := binary.LittleEndian.Uint64(b[end+64:])
	require(n > 0 && n <= 34<<20 && n < uint64(end), "Bad map length")
	start := end - int(n)
	z := b[start:end]
	require(hash(z) == string(b[end:end+64]), "Map pack checksum failed")
	return b[:start], readMaps(z, false)
}
func mapsFolder() string {
	home := docs()
	require(filepath.IsAbs(home), "Cannot locate Documents")
	return filepath.Join(home, "My Games", "Sid Meier's Civilization 5", "Maps")
}

// Existing player files are never replaced. A conflict can be resolved by
// opting out of map installation or moving the existing file manually.
func missingMaps(t tree) tree {
	if len(t) == 0 {
		return nil
	}
	validateMaps(t)
	root := mapsFolder()
	if exists(root) {
		expectDir(root)
	}
	missing := tree{}
	for _, p := range names(t) {
		path := filepath.Join(root, p)
		if !exists(path) {
			missing[p] = t[p]
			continue
		}
		require(bytes.Equal(get(path, 16<<20), t[p]), "A different copy of %s exists in Maps. Untick custom maps or move the existing file first.", p)
	}
	return missing
}
func installMaps(t tree, commit func()) {
	missing := missingMaps(t)
	if len(missing) == 0 {
		commit()
		return
	}
	root := mapsFolder()
	check(os.MkdirAll(root, 0755))
	expectDir(root)
	created := []string{}
	defer func() {
		if e := recover(); e != nil {
			for _, p := range created {
				f := filepath.Join(root, p)
				if b, err := os.ReadFile(f); err == nil && bytes.Equal(b, t[p]) {
					os.Remove(f)
				}
			}
			panic(e)
		}
	}()
	for _, p := range names(missing) {
		f := filepath.Join(root, p)
		fd, e := os.OpenFile(f, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		check(e)
		_, e = fd.Write(t[p])
		if e == nil {
			e = fd.Sync()
		}
		c := fd.Close()
		if e != nil || c != nil {
			os.Remove(f)
			check(e)
			check(c)
		}
		created = append(created, p)
	}
	require(len(missingMaps(t)) == 0, "Map verification failed")
	commit()
	fmt.Println("Maps installed and verified in", root)
}
