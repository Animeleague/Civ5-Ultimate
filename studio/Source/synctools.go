//go:build player

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func syncMarker() string { return filepath.Join(rootDocs(), "C5USync1.logging") }
func ownsLog() bool {
	m := syncMarker()
	if !exists(m) {
		return false
	}
	return string(get(m, 256)) == "Civ V Ultimate Sync 1 LoggingEnabled=0\n"
}
func setRecording(on bool) string {
	require(!playing(), "Close Civ V first.")
	if on {
		if loggingOn() {
			return "Logging is already on."
		}
		if !ownsLog() {
			save(syncMarker(), []byte("Civ V Ultimate Sync 1 LoggingEnabled=0\n"))
		}
		changeLogging(true)
		require(loggingOn(), "Could not enable logging.")
		return "Logging enabled. Start a new multiplayer game."
	}
	if !ownsLog() {
		return "This setup did not enable logging. Your setting is unchanged."
	}
	changeLogging(false)
	require(!loggingOn(), "Could not restore logging.")
	check(os.Remove(syncMarker()))
	return "Previous logging setting restored."
}
func syncOptional(f func() string) (msg string) {
	defer func() {
		if x := recover(); x != nil {
			msg = "Logging needs attention. " + fmt.Sprint(x)
		}
	}()
	return f()
}
func (s *welcomeScreen) syncTools(a action) (v status) {
	switch a.Action {
	case "sync-folder":
		directory(archiveFolder())
		openCopies()
	case "sync-status":
	case "sync-export":
		p := filepath.Join(rootDocs(), "Logs", "Lua.log")
		require(exists(p), "No Lua.log yet. Check logging, play the test game and close Civ V.")
		info, e := os.Lstat(p)
		check(e)
		require(info.Mode().IsRegular() && info.Size() <= 512<<20, "Expected a standard Lua.log under 512 MB.")
		f, e := os.Open(p)
		check(e)
		defer f.Close()
		data := syncExtract(f)
		require(strings.Contains(data, "LOAD 1"), "No Sync Check records in this log. Verify the pack and enable logging before a new game.")
		require(len(data) <= 24<<20, "Export is over 24 MB. Retain the original Lua.log.")
		t := syncParse(data)
		v.SyncData = data
		v.SyncFile = fmt.Sprintf("Civ5-P%d-%s.c5sync.txt", t.pid, info.ModTime().Format("20060102-150405"))
		v.SyncNote = fmt.Sprintf("Player %d • %d complete checkpoints • log updated %s.", t.pid, t.total, info.ModTime().Format("02 Jan 15:04"))
		if len(t.issues) > 0 {
			v.SyncNote += " Check coverage. " + t.issues[0]
		}
	case "sync-compare":
		require(len(a.Game) <= 24<<20 && len(a.Stamp) <= 24<<20, "Each export must be under 24 MB.")
		v.SyncData = syncCompare(syncParse(a.Game), syncParse(a.Stamp))
		v.SyncFile = "Civ5-Comparison-" + time.Now().Format("20060102-150405") + ".txt"
		return v
	default:
		panic("Unknown sync action")
	}
	if v.SyncNote == "" {
		v.SyncNote = autoStatus()
	}
	return v
}
