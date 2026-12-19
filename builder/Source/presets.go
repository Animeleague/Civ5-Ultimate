//go:build !player

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Each save creates a new immutable revision. Only files under our own
// preset directory may be opened by a preset identifier.
type lockedSet struct {
	Key, Name, Edition, Created, Revision, SourceHash, MapHash string
	Logging, Live                                              bool
	Count                                                      int
}

var lockKey = regexp.MustCompile("^[0-9a-f]{64}$")

func presetDir() string {
	d, e := os.UserConfigDir()
	check(e)
	return filepath.Join(d, "Ultimate Civ5 Admin", "Presets")
}
func presetMeta(key string) (lockedSet, string) {
	require(lockKey.MatchString(key), "Invalid preset identifier")
	dir := filepath.Join(presetDir(), key)
	expectDir(dir)
	b := get(filepath.Join(dir, "Lock.json"), 64<<10)
	require(hash(b) == key, "Preset details changed. Use another revision.")
	var p lockedSet
	check(json.Unmarshal(b, &p))
	p.Key = key
	return p, dir
}
func presets() []lockedSet {
	list := []lockedSet{}
	dir := presetDir()
	if !exists(dir) {
		return list
	}
	expectDir(dir)
	items, e := os.ReadDir(dir)
	check(e)
	for _, d := range items {
		if !lockKey.MatchString(d.Name()) {
			continue
		}
		if err := attempt(func() { p, _ := presetMeta(d.Name()); list = append(list, p) }); err != nil {
			list = append(list, lockedSet{Name: "Damaged preset · " + d.Name()[:10], Key: d.Name()})
		}
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Created > list[j].Created })
	return list
}
func lockedFiles(key string) (lockedSet, string, string) {
	p, dir := presetMeta(key)
	src := filepath.Join(dir, "Sources.zip")
	require(hash(get(src, 128<<20)) == p.SourceHash, "Locked mod archive has changed. Choose an intact revision.")
	maps := ""
	if p.MapHash != "" {
		maps = filepath.Join(dir, "Maps.zip")
		require(hash(get(maps, 40<<20)) == p.MapHash, "Locked maps have changed. Choose an intact revision.")
	}
	return p, src, maps
}
func openPreset(key string) any {
	p, src, maps := lockedFiles(key)
	l := scanLibrary(src, "")
	require(identity(l.mods) == p.Revision, "Locked mod selection changed.")
	var selected, ids []string
	for _, m := range l.mods {
		selected = append(selected, m.ID)
	}
	if maps != "" {
		for _, r := range mapCatalog(maps) {
			ids = append(ids, r.ID)
		}
	}
	return map[string]any{"preset": p, "input": src, "mapRoot": maps, "selected": selected, "mapIDs": ids}
}
func savePreset(q request, ms []source, maps tree) any {
	name := editionName(q.PresetName)
	require(name != "", "Give this preset a name.")
	dir := presetDir()
	check(os.MkdirAll(dir, 0700))
	expectDir(dir)
	tmp, e := os.MkdirTemp(dir, ".saving-")
	check(e)
	defer os.RemoveAll(tmp)
	b := archiveSources(ms)
	require(len(b) <= 128<<20, "Preset exceeds 128 MiB")
	src := filepath.Join(tmp, "Sources.zip")
	save(src, b)
	replay := scanLibrary(src, "")
	require(len(replay.mods) == len(ms), "Could not verify locked archive")
	for _, m := range ms {
		require(replay.tokens[modKey(m)] != "", "Preset altered %s", m.Name)
	}
	p := lockedSet{Name: name, Edition: editionName(q.DLCName), Created: time.Now().UTC().Format(time.RFC3339Nano), Revision: identity(replay.mods), SourceHash: hash(b), Logging: q.LoggingDefault != nil && *q.LoggingDefault, Live: q.Live, Count: len(ms)}
	if len(maps) > 0 {
		z := mapZip(maps)
		p.MapHash = hash(z)
		save(filepath.Join(tmp, "Maps.zip"), z)
		require(digest(readMaps(z, false)) == digest(maps), "Map snapshot failed")
	}
	payload, e := json.MarshalIndent(p, "", "  ")
	check(e)
	key := hash(payload)
	save(filepath.Join(tmp, "Lock.json"), payload)
	shift(tmp, filepath.Join(dir, key))
	return openPreset(key)
}
func workshopFolder() string {
	if !filepath.IsAbs(docs()) {
		return ""
	}
	return filepath.Join(rootDocs(), "MODS")
}
func checkDestination(out, root string) {
	if root == "" {
		return
	}
	rel, e := filepath.Rel(root, out)
	require(e != nil || !filepath.IsLocal(rel), "Choose an output folder outside your sources.")
}
func selectionWarnings(l *libraryScan) string {
	if len(l.warnings) == 0 {
		return "No mod manifests found. Choose a folder containing extracted mods or downloads."
	}
	return fmt.Sprintf("No readable mods. %s", strings.Join(l.warnings[:min(3, len(l.warnings))], " / "))
}
