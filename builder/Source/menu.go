//go:build player

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Resolve the user's Start and Programs folders through the Shell. Never
// traverse junctions, Startup, public profiles or the Windows pin database.
func menuDir(path, startup string) bool {
	if !filepath.IsAbs(path) || !filepath.IsAbs(startup) || strings.HasPrefix(path, "\\\\") {
		return false
	}
	if strings.EqualFold(filepath.Base(path), "Startup") || strings.EqualFold(filepath.Clean(path), filepath.Clean(startup)) {
		return false
	}
	st, e := os.Lstat(path)
	return e == nil && st.IsDir() && st.Mode()&(os.ModeSymlink|os.ModeIrregular) == 0
}
func menuChanges(g string, remove bool) (note string) {
	defer func() {
		if recover() != nil {
			note = " Start menu unavailable. Check the desktop shortcut."
		}
	}()
	start, programs, startup := menuLocations()
	if programs == "" {
		return ""
	}
	require(menuDir(programs, startup), "Programs folder unavailable.")
	// Use the same verified launcher target as on the desktop, even if the
	// desktop is unavailable or the game and profile are on separate drives.
	var link []byte
	if !remove {
		tmp, e := os.MkdirTemp("", "Civ5-menu-")
		check(e)
		defer os.Remove(tmp)
		stage := filepath.Join(tmp, chooserLink)
		defer os.Remove(stage)
		writeLink(g, stage)
		require(launcherTarget(g, stage), "Incorrect chooser target")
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
	marker := filepath.Join(restoreRoot(g, programs), "menu.sha256")
	attempt(func() bool {
		if !remove {
			check(os.MkdirAll(filepath.Dir(marker), 0700))
			expectDir(filepath.Dir(marker))
		}
		maintainChooser(g, programs, marker, link, remove)
		ready = true
		refreshLinks(programs)
		return false
	})
	seen := map[string]bool{}
	var walk func(string, int)
	walk = func(dir string, depth int) {
		key := strings.ToLower(filepath.Clean(dir))
		if seen[key] || !menuDir(dir, startup) {
			return
		}
		seen[key] = true
		root := restoreRoot(g, dir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			skipped++
			return
		}
		prev := count
		if remove {
			attempt(func() bool {
				if !exists(root) {
					return false
				}
				expectDir(root)
				records, e := os.ReadDir(root)
				check(e)
				for _, item := range records {
					if item.IsDir() {
						attempt(func() bool { return restoreShortcut(g, dir, root, item.Name()) })
					}
				}
				return false
			})
		} else {
			attempt(func() bool {
				if !exists(root) {
					return false
				}
				expectDir(root)
				records, e := os.ReadDir(root)
				check(e)
				for _, item := range records {
					if item.IsDir() {
						attempt(func() bool { return consolidateOld(g, dir, root, item.Name()) })
					}
				}
				return false
			})
			for _, item := range entries {
				name := item.Name()
				if !item.Type().IsRegular() || !desktopName(name) {
					continue
				}
				attempt(func() bool {
					p := filepath.Join(dir, name)
					st, e := os.Lstat(p)
					if e != nil || !st.Mode().IsRegular() || st.Size() > maxLink {
						return false
					}
					b := get(p, maxLink)
					if !civShortcut(g, p, b) {
						return false
					}
					check(os.MkdirAll(root, 0700))
					expectDir(root)
					return installShortcut(g, dir, root, name, link)
				})
			}
		}
		if count > prev {
			refreshLinks(dir)
		}
		if depth > 0 {
			for _, item := range entries {
				if item.IsDir() && item.Type()&os.ModeSymlink == 0 {
					walk(filepath.Join(dir, item.Name()), depth-1)
				}
			}
		}
	}
	if !remove && !ready {
		return " Start menu name in use. Existing shortcuts kept."
	}
	walk(programs, 12)
	walk(start, 0)
	if count > 0 {
		verb := "backed up"
		if remove {
			verb = "restored"
		}
		plural := ""
		if count != 1 {
			plural = "s"
		}
		note = fmt.Sprintf(" %d Start menu shortcut%s %s.", count, plural, verb)
	} else if ready && !remove {
		note = " Search Start for Civilization 5 Ultimate."
	}
	if skipped > 0 {
		note += " Check Start. Conflicting shortcuts were kept."
	}
	return
}
