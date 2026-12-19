//go:build player

package main

import (
	"os"
	"path/filepath"
)

func rootDocs() string             { return filepath.Join(docs(), "My Games", "Sid Meier's Civilization 5") }
func archiveFolder() string        { return filepath.Join(rootDocs(), "Sync Check") }
func localFile(name string) string { return filepath.Join(localState(), name) }
func recorderApp() string          { return filepath.Join(startupFolder(), "Civ V Sync Check.exe") }
func marker(name string) string {
	p := localFile(name)
	if st, err := os.Lstat(p); err == nil && st.Mode().IsRegular() && st.Size() == 32 {
		b, err := os.ReadFile(p)
		if err == nil {
			return string(b)
		}
	}
	return ""
}
