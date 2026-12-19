package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	gomaps "maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

func pathInGame(game string) string { return filepath.Join(game, "Assets", "DLC", pack) }
func directory(p string) {
	if !exists(p) {
		check(os.Mkdir(p, 0755))
	}
	expectDir(p)
}
func save(p string, b []byte) {
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	check(e)
	_, err := f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	end := f.Close()
	check(err)
	check(end)
}
func writeTree(p string, t tree) {
	check(os.Mkdir(p, 0755))
	for _, dir := range []string{"Mods", "UI"} {
		check(os.Mkdir(filepath.Join(p, dir), 0755))
	}
	for _, k := range names(t) {
		file := filepath.Join(p, k)
		check(os.MkdirAll(filepath.Dir(file), 0755))
		save(file, t[k])
	}
}
func readTree(p string) tree {
	expectDir(p)
	t := tree{}
	var total int
	check(filepath.WalkDir(p, func(q string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.IsDir() {
			expectDir(q)
			return nil
		}
		rel, e := filepath.Rel(p, q)
		check(e)
		b := get(q, 128<<20)
		total += len(b)
		require(total < 512<<20 && len(t) < 20000, "Existing pack too large for safe verification")
		t[filepath.ToSlash(rel)] = b
		return nil
	}))
	return t
}
func gameOK(game string) bool {
	for _, s := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe"} {
		if exists(filepath.Join(game, s)) {
			return true
		}
	}
	return false
}
func validGame(p string) string {
	path, e := filepath.Abs(p)
	check(e)
	path, e = filepath.EvalSymlinks(path)
	check(e)
	require(gameOK(path), "Expected a Civilization V game folder. Cannot use %s", path)
	for _, d := range []string{"Assets", "Assets/DLC"} {
		expectDir(filepath.Join(path, d))
	}
	return path
}
func libraries(steam string) []string {
	out := []string{steam}
	b, e := os.ReadFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf"))
	if e != nil {
		return out
	}
	for _, m := range regexp.MustCompile(`(?im)^\s*"(?:path|[0-9]+)"\s+"([^"]+)"`).FindAllSubmatch(b, -1) {
		p := strings.ReplaceAll(string(m[1]), "\\\\", "\\")
		if filepath.IsAbs(p) {
			out = append(out, p)
		}
	}
	return out
}
func locate(game string) string {
	if game != "" {
		return validGame(game)
	}
	candidates := detectedGames()
	if len(candidates) == 1 {
		return validGame(candidates[0])
	}
	fmt.Println("Steam did not identify a single Civ V installation.", strings.Join(candidates, "\n"))
	return validGame(prompt("Paste the Civilization V game folder here (Steam > Manage > Browse local files)"))
}

type record struct {
	Before, After, Label string
	Copies               map[string]string
}

var stamp = regexp.MustCompile(`^20[0-9]{6}-[0-9]{6}-[0-9]{9}$`)

func lastTransaction(shelf string) (string, record) {
	entries, e := os.ReadDir(shelf)
	check(e)
	for i := len(entries) - 1; i >= 0; i-- {
		n := entries[i].Name()
		if !stamp.MatchString(n) {
			continue
		}
		d := filepath.Join(shelf, n)
		expectDir(d)
		if !exists(filepath.Join(d, "receipt.json")) || exists(filepath.Join(d, "restored")) {
			continue
		}
		var r record
		check(json.Unmarshal(get(filepath.Join(d, "receipt.json"), 1<<20), &r))
		return d, r
	}
	return "", record{}
}
func shift(old, dest string) {
	require(!exists(dest), "Refusing to overwrite %s", dest)
	check(os.Rename(old, dest))
}

// On a failed check, put the former directory back. Never delete a user pack.
func switchPack(active, archive, next, want string, commit func()) {
	switchFrom(active, active, archive, next, want, commit)
}
func switchFrom(source, active, archive, next, want string, commit func()) {
	movedOld, movedNew := false, false
	defer func() {
		if err := recover(); err != nil {
			if movedNew {
				shift(active, next)
			}
			if movedOld {
				shift(archive, source)
			}
			panic(err)
		}
	}()
	if exists(source) {
		shift(source, archive)
		movedOld = true
	}
	if next != "" {
		shift(next, active)
		movedNew = true
		require(digest(readTree(active)) == want, "Installed file check failed")
	} else {
		require(!exists(active), "Pack still active")
	}
	commit()
}
func deploy(game string, t tree, label string, restore, yes bool) {
	deployMaps(game, t, label, restore, yes, nil)
}
func deployMaps(game string, t tree, label string, restore, yes bool, maps tree) {
	deployReviewed(game, t, label, restore, yes, maps, nil)
}
func deployReviewed(game string, t tree, label string, restore, yes bool, maps tree, reviewed map[string]string) {
	require(!playing(), "Close Civilization V before installing or restoring.")
	if !restore {
		checkExpansions(game)
		_ = missingMaps(maps)
	}
	active := pathInGame(game)
	shelf := filepath.Join(game, "Civ5PackBackups")
	directory(shelf)
	lock := filepath.Join(shelf, "in-progress")
	require(os.Mkdir(lock, 0755) == nil, "Cannot acquire the install lock. Check access or a previously interrupted install in %s", shelf)
	defer os.Remove(lock)
	source := installedPack(game)
	var before string
	if exists(source) {
		old := readTree(source)
		ensureSingle(old)
		before = digest(old)
	}
	prev, r := lastTransaction(shelf)
	if source != active {
		require(r.After == before && before != "", "Disabled pack differs from its receipt. No files moved.")
	}
	var copies map[string]string
	if !restore {
		copies = extraPacks(game)
		require(reviewed == nil || gomaps.Equal(copies, reviewed), "Extra packs changed. Check the folder again.")
	}
	if !restore && digest(t) == before && len(copies) == 0 {
		installMaps(maps, func() {})
		fmt.Println("DLC already present and verified.")
		return
	}
	if restore {
		require(prev != "" && before != "" && r.After == before, "No matching restore point or the installed pack has changed. Backups are untouched in %s", shelf)
		old := ""
		if r.Before != "" {
			old = filepath.Join(prev, "previous")
			require(digest(readTree(old)) == r.Before, "Backup has changed")
		}
		if !yes && !confirm("Restore the previous setup?") {
			return
		}
		require(!playing(), "Close Civ V first.")
		withCopies(game, prev, r.Copies, true, func() {
			switchFrom(source, active, filepath.Join(prev, "retired"), old, r.Before, func() { save(filepath.Join(prev, "restored"), []byte("Restored\n")) })
		})
		fmt.Println("Restored previous setup. Removed pack retained under", prev)
		return
	}
	require(len(t) > 0, "No files to install")
	fmt.Println("Pack:", label, "\nTarget:", active, "\nContent SHA-256:", digest(t))
	if before != "" {
		fmt.Println("Current pack will be preserved outside Assets in", shelf)

	}
	if !yes && !confirm("Install this pack now?") {
		fmt.Println("Cancelled.")
		return
	}
	// Use nanoseconds for unique transaction names.
	now := time.Now().UTC()
	dir := filepath.Join(shelf, now.Format("20060102-150405-")+fmt.Sprintf("%09d", now.Nanosecond()))
	check(os.Mkdir(dir, 0755))
	stage := filepath.Join(dir, "staged")
	writeTree(stage, t)
	want := digest(t)
	require(digest(readTree(stage)) == want, "Staging verification failed")
	data, e := json.MarshalIndent(record{before, want, label, copies}, "", "  ")
	check(e)
	save(filepath.Join(dir, "pending.json"), data)
	require(!playing(), "Close Civ V first.")
	if before != "" {
		require(installedPack(game) == source && digest(readTree(source)) == before, "Old pack changed during preparation")
	} else {
		require(!exists(active), "Unexpected existing pack")
	}
	withCopies(game, dir, copies, false, func() {
		switchFrom(source, active, filepath.Join(dir, "previous"), stage, want, func() {
			require(len(extraPacks(game)) == 0, "A duplicate pack appeared during installation")
			installMaps(maps, func() { shift(filepath.Join(dir, "pending.json"), filepath.Join(dir, "receipt.json")) })
		})
	})
	fmt.Println("Installed and verified. Restore point:", dir)
	fmt.Println("Use normal Multiplayer. To restore, run this setup with --restore.")
}
func validateInstalled(game string, t tree) {
	current := readTree(installedPack(game))
	err := false
	for _, k := range names(t) {
		v, ok := current[k]
		if !ok || !bytes.Equal(v, t[k]) {
			fmt.Println("Missing or changed:", k)
			err = true
		}
	}
	for _, k := range names(current) {
		if _, ok := t[k]; !ok {
			fmt.Println("Extra:", k)
			err = true
		}
	}
	if err {
		panic(errors.New("Installed files differ"))
	}
	fmt.Println("Installed files match", digest(t))
}

func detectedGames() []string {
	var candidates []string
	for _, base := range steamRoots() {
		if base == "" {
			continue
		}
		for _, lib := range libraries(base) {
			dir := "Sid Meier's Civilization V"
			if b, e := os.ReadFile(filepath.Join(lib, "steamapps", "appmanifest_8930.acf")); e == nil {
				m := regexp.MustCompile(`(?i)"installdir"\s*"([^"/\\]+)"`).FindSubmatch(b)
				if m != nil && filepath.IsLocal(string(m[1])) {
					dir = string(m[1])
				}
			}
			p := filepath.Join(lib, "steamapps", "common", dir)
			if gameOK(p) && !slices.ContainsFunc(candidates, func(q string) bool { return strings.EqualFold(q, p) }) {
				candidates = append(candidates, p)
			}
		}
	}
	return candidates
}
