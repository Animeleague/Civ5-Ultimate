//go:build player

package main

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf16"
)

const oldChooserLink = "Civ V Ultimate.lnk"
const chooserLink = "Civilization 5 Ultimate.lnk"
const maxLink = 1 << 20

// The file name is only used to retain the player's desktop label.
// Identify Civ V by its actual Steam app ID or the selected installation.
func civURI(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "steam://rungameid/8930", "steam://rungameid/8930/", "steam://run/8930", "steam://run/8930/":
		return true
	}
	return false
}
func civInternetLink(raw []byte) bool {
	text := strings.TrimPrefix(string(raw), "\ufeff")
	if bytes.HasPrefix(raw, []byte{255, 254}) {
		if len(raw)%2 != 0 {
			return false
		}
		var words []uint16
		for i := 2; i < len(raw); i += 2 {
			words = append(words, binary.LittleEndian.Uint16(raw[i:i+2]))
		}
		text = string(utf16.Decode(words))
	}
	if strings.ContainsRune(text, 0) {
		return false
	}
	section, found, seen := "", false, false
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section = strings.ToLower(line)
			if section == "[internetshortcut]" {
				if seen {
					return false
				}
				seen = true
			}
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			return false
		}
		if strings.EqualFold(strings.TrimSpace(k), "url") {
			if section != "[internetshortcut]" || found || !civURI(v) {
				return false
			}
			found = true
		}
	}
	return found
}

func civTarget(g, target, args string) bool {
	if !filepath.IsAbs(target) {
		return false
	}
	args = strings.TrimSpace(args)
	if args == "" {
		for _, n := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe"} {
			p := filepath.Join(g, n)
			if strings.EqualFold(target, p) && exists(p) {
				return true
			}
		}
		return false
	}
	args = strings.Join(strings.Fields(args), " ")
	if strings.EqualFold(args, "-applaunch \"8930\"") {
		args = "-applaunch 8930"
	}
	if len(args) > 2 && args[0] == '"' && args[len(args)-1] == '"' && civURI(args[1:len(args)-1]) {
		args = args[1 : len(args)-1]
	}
	if !strings.EqualFold(args, "-applaunch 8930") && !civURI(args) {
		return false
	}
	for _, root := range steamRoots() {
		if filepath.IsAbs(root) && strings.EqualFold(target, filepath.Join(root, "Steam.exe")) {
			return true
		}
	}
	return false
}
func civShortcut(g, p string, raw []byte) (ok bool) {
	defer func() {
		if recover() != nil {
			ok = false
		}
	}()
	if strings.EqualFold(filepath.Ext(p), ".url") {
		return civInternetLink(raw)
	}
	if !strings.EqualFold(filepath.Ext(p), ".lnk") {
		return false
	}
	// Skip unrelated shell links before asking Windows for their stored
	// target. Real links store their path and arguments in ANSI or UTF-16.
	text := bytes.ReplaceAll(raw, []byte{0}, nil)
	if !bytes.Contains(text, []byte("8930")) && !bytes.Contains(bytes.ToLower(text), []byte("civilizationv")) {
		return false
	}
	target, args := readLink(p)
	return civTarget(g, target, args)
}
func launcherTarget(g, p string) bool {
	dest, args := readLink(p)
	return strings.EqualFold(dest, appPath(g)) && args == ""
}
func desktopName(n string) bool {
	if !filepath.IsLocal(n) || filepath.Base(n) != n || strings.ContainsAny(n, "\\/:") || len(n) <= 4 {
		return false
	}
	ext := strings.ToLower(filepath.Ext(n))
	return (ext == ".url" || ext == ".lnk") && !strings.EqualFold(redirectedName(n), oldChooserLink) && !strings.EqualFold(redirectedName(n), chooserLink)
}
func redirectedName(name string) string {
	if strings.EqualFold(filepath.Ext(name), ".lnk") {
		return name
	}
	return name[:len(name)-4] + ".lnk"
}
func restoreRoot(g, desk string) string {
	key := hash([]byte(strings.ToLower(g) + "\n" + strings.ToLower(desk)))
	return filepath.Join(filepath.Dir(localState()), "Desktop shortcuts", key)
}

type originalShortcut struct{ Name, Original, Replacement string }

func shortcutID(name string) string { return hash([]byte(strings.ToLower(redirectedName(name)))) }

// Write the replacement on the same volume. Neither publication nor
// rollback may overwrite a new desktop item created during the switch.
func swapLink(src, dest string, was, next []byte) {
	dir, e := os.MkdirTemp(filepath.Dir(src), "Civ5-link-")
	check(e)
	defer os.Remove(dir)
	stage, old := filepath.Join(dir, "new"+filepath.Ext(dest)), filepath.Join(dir, "prior.bak")
	save(stage, next)
	defer os.Remove(stage)
	require(bytes.Equal(get(stage, maxLink), next) && bytes.Equal(get(src, maxLink), was), "Shortcut changed.")
	check(moveLink(src, old))
	committed := false
	defer func() {
		if !committed {
			_ = moveLink(old, src)
		}
	}()
	require(bytes.Equal(get(old, maxLink), was), "Shortcut changed.")
	check(moveLink(stage, dest))
	committed = true
	check(os.Remove(old))
}

func saveOriginal(root, name string, b, repl []byte) string {
	id := shortcutID(name)
	dir := filepath.Join(root, id)
	tmp, e := os.MkdirTemp(root, "stage-")
	check(e)
	defer os.Remove(tmp)
	orig := filepath.Join(tmp, "original.bak")
	meta := filepath.Join(tmp, "link.json")
	defer os.Remove(orig)
	defer os.Remove(meta)
	save(orig, b)
	record := originalShortcut{name, hash(b), hash(repl)}
	data, e := json.Marshal(record)
	check(e)
	save(meta, data)
	require(bytes.Equal(get(orig, maxLink), b) && bytes.Equal(get(meta, 8192), data), "Shortcut backup failed.")
	shift(tmp, dir)
	return dir
}
func retireRecord(dir string) {
	if exists(filepath.Join(dir, "parked")) {
		check(os.Remove(filepath.Join(dir, "parked")))
	}
	check(os.Remove(filepath.Join(dir, "link.json")))
	check(os.Remove(filepath.Join(dir, "original.bak")))
	check(os.Remove(dir))
}
func installShortcut(g, desk, root, name string, link []byte) bool {
	if !desktopName(name) {
		return false
	}
	src := filepath.Join(desk, name)
	dest := filepath.Join(desk, redirectedName(name))
	info, err := os.Lstat(src)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxLink {
		return false
	}
	b := get(src, maxLink)
	if !civShortcut(g, src, b) {
		return false
	}
	require(src == dest || !exists(dest), "Desktop name in use.")
	require(!exists(filepath.Join(root, shortcutID(name))), "Existing original kept.")
	dir := saveOriginal(root, name, b, link)
	defer func() {
		if x := recover(); x != nil {
			if exists(src) && bytes.Equal(get(src, maxLink), b) {
				retireRecord(dir)
			}
			panic(x)
		}
	}()
	parkVerified(src, dir, b, hash(b))
	return true
}

// Once the new launcher exists, keep one visible entry per location.
// All removals require a verified, recoverable copy in the user's profile.
func parkVerified(src, dir string, current []byte, originalHash string) {
	require(hash(get(filepath.Join(dir, "original.bak"), maxLink)) == originalHash, "Backup changed.")
	temp, e := os.MkdirTemp(filepath.Dir(src), "Civ5-")
	check(e)
	defer os.Remove(temp)
	moved := filepath.Join(temp, "verified.bak")
	tag := filepath.Join(dir, "parked")
	save(tag, []byte(originalHash))
	defer func() {
		if x := recover(); x != nil {
			if exists(moved) {
				check(moveLink(moved, src))
			}
			_ = os.Remove(tag)
			panic(x)
		}
	}()
	check(moveLink(src, moved))
	require(bytes.Equal(get(moved, maxLink), current), "Shortcut changed.")
	check(os.Remove(moved))
}

// A Test 4/5 installation may have redirected an original shortcut.
// The receipt, replacement, target and backup must all still match.
func consolidateOld(g, desk, root, id string) bool {
	if len(id) != 64 {
		return false
	}
	dir := filepath.Join(root, id)
	expectDir(dir)
	if exists(filepath.Join(dir, "parked")) {
		return false
	}
	var r originalShortcut
	check(json.Unmarshal(get(filepath.Join(dir, "link.json"), 8192), &r))
	require(desktopName(r.Name) && id == shortcutID(r.Name), "Unknown backup.")
	src := filepath.Join(desk, redirectedName(r.Name))
	require(src == filepath.Join(desk, r.Name) || !exists(filepath.Join(desk, r.Name)), "Original recreated.")
	b := get(src, maxLink)
	require(hash(b) == r.Replacement && launcherTarget(g, src), "Shortcut edited.")
	parkVerified(src, dir, b, r.Original)
	return true
}
func restoreShortcut(g, desk, root, id string) bool {
	if len(id) != 64 {
		return false
	}
	dir := filepath.Join(root, id)
	expectDir(dir)
	var r originalShortcut
	check(json.Unmarshal(get(filepath.Join(dir, "link.json"), 8192), &r))
	require(desktopName(r.Name) && id == shortcutID(r.Name), "Unrecognised shortcut receipt.")
	original := get(filepath.Join(dir, "original.bak"), maxLink)
	require(hash(original) == r.Original, "Original shortcut changed.")
	src, dest := filepath.Join(desk, redirectedName(r.Name)), filepath.Join(desk, r.Name)
	// A newly created shortcut with either name belongs to the player.
	tag := filepath.Join(dir, "parked")
	parked := exists(tag)
	var link []byte
	if parked {
		require(string(get(tag, 80)) == r.Original && !exists(src) && !exists(dest), "Desktop or Start menu changed.")
	} else {
		require(exists(src) && (src == dest || !exists(dest)), "Desktop changed.")
		link = get(src, maxLink)
		require(hash(link) == r.Replacement && launcherTarget(g, src), "Shortcut edited.")
	}
	tmp, e := os.MkdirTemp(dir, "check-")
	check(e)
	defer os.Remove(tmp)
	staged := filepath.Join(tmp, r.Name)
	save(staged, original)
	defer os.Remove(staged)
	require(civShortcut(g, staged, original), "Original target changed.")
	check(os.Remove(staged))
	check(os.Remove(tmp))
	if parked {
		tmp, e := os.MkdirTemp(desk, "Civ5-restore-")
		check(e)
		defer os.Remove(tmp)
		stage := filepath.Join(tmp, "original.bak")
		defer os.Remove(stage)
		save(stage, original)
		require(hash(get(stage, maxLink)) == r.Original && !exists(src), "Shortcut changed.")
		check(moveLink(stage, dest))
	} else {
		swapLink(src, dest, link, original)
	}
	retireRecord(dir)
	return true
}

func maintainChooser(g, desk, marker string, link []byte, remove bool) {
	dest := filepath.Join(desk, chooserLink)
	old := filepath.Join(desk, oldChooserLink)
	if exists(old) && exists(marker) && string(get(marker, 80)) == hash(get(old, maxLink)) && launcherTarget(g, old) {
		if remove {
			check(os.Remove(old))
			check(os.Remove(marker))
			return
		}
		require(!exists(dest), "New launcher name in use.")
		check(moveLink(old, dest))
	}

	if exists(dest) {
		require(exists(marker) && string(get(marker, 80)) == hash(get(dest, maxLink)) && launcherTarget(g, dest), "Existing desktop launcher kept.")
		if remove {
			check(os.Remove(dest))
			check(os.Remove(marker))
		}
		return
	}
	if remove {
		return
	}
	if exists(marker) {
		require(len(get(marker, 80)) == 64, "Unknown shortcut marker.")
		check(os.Remove(marker))
	}
	save(marker, []byte(hash(link)))
	save(dest, link)
}

func shortcutChanges(g string, remove bool) string {
	desktop := desktopChanges(g, remove)
	menu := menuChanges(g, remove)
	return desktop + menu
}
func desktopChanges(g string, remove bool) (note string) {
	defer func() {
		if recover() != nil {
			note = " Check your desktop shortcuts."
		}
	}()
	desk := desktopRoot()
	if desk == "" {
		return ""
	}
	expectDir(desk)
	root := restoreRoot(g, desk)
	var link []byte
	if !remove {
		tmp, e := os.MkdirTemp(desk, "Civ5-")
		check(e)
		defer os.Remove(tmp)
		stage := filepath.Join(tmp, chooserLink)
		defer os.Remove(stage)
		writeLink(g, stage)
		require(launcherTarget(g, stage), "Could not verify launcher shortcut.")
		link = get(stage, maxLink)
	}
	count, skipped := 0, 0
	attempt := func(fn func() bool) {
		defer func() {
			if recover() != nil {
				skipped++
			}
		}()
		if fn() {
			count++
		}
	}
	ready := false
	attempt(func() bool {
		maintainChooser(g, desk, filepath.Join(appFolder(g), "desktop.sha256"), link, remove)
		ready = true
		refreshLinks(desk)
		return false
	})
	if remove {
		if exists(root) {
			expectDir(root)
			entries, e := os.ReadDir(root)
			check(e)
			for _, item := range entries {
				if item.IsDir() {
					attempt(func() bool { return restoreShortcut(g, desk, root, item.Name()) })
				}
			}
		}
	} else if ready {
		check(os.MkdirAll(root, 0700))
		expectDir(root)
		records, e := os.ReadDir(root)
		check(e)
		for _, item := range records {
			if item.IsDir() {
				attempt(func() bool { return consolidateOld(g, desk, root, item.Name()) })
			}
		}
		entries, e := os.ReadDir(desk)
		check(e)
		for _, item := range entries {
			if item.Type().IsRegular() {
				attempt(func() bool { return installShortcut(g, desk, root, item.Name(), link) })
			}
		}
	}
	if count > 0 {
		refreshLinks(desk)
		action := "backed up"
		if remove {
			action = "restored"
		}
		note = fmt.Sprintf(" %d Civ V desktop shortcut%s %s.", count, map[bool]string{true: "", false: "s"}[count == 1], action)
	}
	if skipped != 0 {
		note += " Check desktop shortcuts. Changed or conflicting files were kept."
	}
	return note
}
