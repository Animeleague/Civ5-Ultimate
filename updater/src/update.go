// Civ V Ultimate • Trade Fix 1. Standalone local updater for the 13-mod edition.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	_ "embed"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

//go:embed content.zip
var content []byte

var folders = []string{"Mods", "Override"}

func check(e error) {
	if e != nil {
		panic(e)
	}
}
func need(ok bool, why string, a ...any) {
	if !ok {
		panic(fmt.Sprintf(why, a...))
	}
}
func join(p ...string) string  { return filepath.Join(p...) }
func pack(game string) string  { return join(game, "Assets", "DLC", "MP_MODSPACK") }
func vault(game string) string { return join(game, "Civ5PackBackups", "Trade-Fix-1") }
func normal(p string) bool {
	s, e := os.Lstat(p)
	return e == nil && s.Mode().IsRegular()
}
func dir(p string) {
	s, e := os.Lstat(p)
	check(e)
	need(s.IsDir() && s.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0, "Expected a normal folder at %s.", p)
}
func createDir(p string) {
	err := os.Mkdir(p, 0755)
	if !os.IsExist(err) {
		check(err)
	}
	dir(p)
}
func sha(p string) string {
	need(normal(p), "Missing or unexpected file at %s.", p)
	f, e := os.Open(p)
	check(e)
	defer f.Close()
	h := sha256.New()
	n, e := io.Copy(h, io.LimitReader(f, 128<<20))
	check(e)
	need(n < 128<<20, "Unexpected file size at %s.", p)
	return fmt.Sprintf("%x", h.Sum(nil))
}
func version(root string) string {
	dir(root)
	var names []string
	for _, name := range folders {
		d := join(root, name)
		dir(d)
		check(filepath.WalkDir(d, func(p string, ent fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if ent.IsDir() {
				dir(p)
				return nil
			}
			need(ent.Type().IsRegular(), "Unexpected link or special file at %s.", p)
			rel, e := filepath.Rel(root, p)
			check(e)
			names = append(names, filepath.ToSlash(rel))
			return nil
		}))
	}
	sort.Strings(names)
	h := sha256.New()
	for _, n := range names {
		fmt.Fprintf(h, "%s  %s\n", sha(join(root, n)), n)
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}
func inspect(game string) string {
	need(filepath.IsAbs(game) && !strings.HasPrefix(game, `\\`), "Select a local Civ V folder.")
	for _, d := range []string{game, join(game, "Assets"), join(game, "Assets", "DLC"), pack(game)} {
		dir(d)
	}
	need(normal(join(game, "CivilizationV.exe")) || normal(join(game, "CivilizationV_DX11.exe")) || normal(join(game, "CivilizationV_Tablet.exe")), "Choose the main Civilization V game folder.")
	need(normal(join(pack(game), "MPModsPack.Civ5Pkg")), "The existing 13-mod DLC is required.")
	need(sha(join(pack(game), "CvGameCore_Expansion2.dll")) == coreHash, "The installed game core does not match the 13-mod edition. No changes made.")
	v := version(pack(game))
	need(v == basev2 || v == basev3 || v == target, "Your Mods and Override folders differ from the supported 13-mod packs. No files have been replaced.")
	return v
}
func stage(dest string) {
	need(fmt.Sprintf("%x", sha256.Sum256(content)) == archiveHash, "The bundled game content is damaged.")
	z, e := zip.NewReader(bytes.NewReader(content), int64(len(content)))
	check(e)
	allowed := " .dds .xml .lua .sql .modinfo .gr2 .fxsxml .ggxml "
	for _, f := range z.File {
		if f.Name == "Read me first.txt" || f.Name == "SHA256SUMS.txt" {
			continue
		}
		need(fs.ValidPath(f.Name) && filepath.IsLocal(f.Name) && f.Mode().IsRegular() &&
			(strings.HasPrefix(f.Name, "Mods/") || strings.HasPrefix(f.Name, "Override/")) &&
			strings.Contains(allowed, " "+strings.ToLower(filepath.Ext(f.Name))+" "), "Invalid content entry %s.", f.Name)
		p := join(dest, filepath.FromSlash(f.Name))
		check(os.MkdirAll(filepath.Dir(p), 0755))
		func() {
			input, err := f.Open()
			check(err)
			defer input.Close()
			out, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
			check(err)
			n, err := io.Copy(out, input)
			end := out.Close()
			check(err)
			check(end)
			need(uint64(n) == f.UncompressedSize64, "Incomplete file %s.", f.Name)
		}()
	}
	need(version(dest) == target, "Verification of the staged game folders failed.")
}
func backup(game string) string {
	entries, e := os.ReadDir(vault(game))
	if os.IsNotExist(e) {
		return ""
	}
	check(e)
	dir(join(game, "Civ5PackBackups"))
	dir(vault(game))
	for i := len(entries) - 1; i >= 0; i-- {
		en := entries[i]
		if en.IsDir() && strings.HasPrefix(en.Name(), "Install-") {
			root := join(vault(game), en.Name())
			dir(root)
			if normal(join(root, "verified.txt")) {
				return join(root, "Original")
			}
		}
	}
	return ""
}
func previous(p string) string {
	v := version(p)
	need(v == basev2 || v == basev3, "The backup no longer matches a supported original. Nothing was restored.")
	return v
}
func move(a, b string) error {
	if _, e := os.Lstat(b); !os.IsNotExist(e) {
		return fmt.Errorf("Destination already exists or is unavailable: %s", b)
	}
	return os.Rename(a, b)
}

// Every change to the live pack is a folder rename with a reverse operation.
// Keep both the original files and any interrupted stage for manual recovery.
func update(game, initial, restore string, running func() bool, rename func(string, string) error) (saved string) {
	need(!running(), "Close Civilization V first.")
	need(inspect(game) == initial, "The installed files changed. Start again.")
	pre := "Install-"
	expected := target
	if restore != "" {
		need(initial == target && backup(game) == restore, "The selected backup changed.")
		pre = "Restore-"
		expected = previous(restore)
	} else {
		need(initial == basev2 || initial == basev3, "This update is already installed.")
	}
	createDir(join(game, "Civ5PackBackups"))
	createDir(vault(game))
	lock := join(vault(game), "Updating")
	need(os.Mkdir(lock, 0700) == nil, "Another update is running or was interrupted. Check %s.", vault(game))
	defer os.Remove(lock)
	task, e := os.MkdirTemp(vault(game), pre+time.Now().Format("20060102-150405")+"-")
	check(e)
	saved = join(task, "Original")
	createDir(saved)
	next := restore
	if next == "" {
		next = join(task, "Ready")
		createDir(next)
		stage(next)
	}
	need(inspect(game) == initial && version(next) == expected, "Files changed during preparation. No folders replaced.")
	need(!running(), "Close Civilization V before updating.")
	var undo [][2]string
	defer func() {
		if problem := recover(); problem != nil {
			var issues []string
			for i := len(undo) - 1; i >= 0; i-- {
				if e := move(undo[i][0], undo[i][1]); e != nil {
					issues = append(issues, e.Error())
				}
			}
			if len(issues) > 0 {
				panic(fmt.Sprintf("Recovery incomplete. Do not launch Civ V. Check %s and %s.\n%v\n%s", task, next, problem, strings.Join(issues, "\n")))
			}
			panic(fmt.Sprintf("The original folders are back in place.\n%v", problem))
		}
	}()
	swap := func(a, b string) { check(rename(a, b)); undo = append(undo, [2]string{b, a}) }
	for _, name := range folders {
		swap(join(pack(game), name), join(saved, name))
	}
	for _, name := range folders {
		swap(join(next, name), join(pack(game), name))
	}
	need(version(pack(game)) == expected && version(saved) == initial, "Final game or backup verification failed.")
	check(os.WriteFile(join(task, "verified.txt"), []byte(initial+"\r\n"+expected+"\r\n"), 0644))
	return saved
}
