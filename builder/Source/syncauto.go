//go:build player

package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func autoRunning() bool {
	key := marker("enabled")
	if key == "" || marker("ready") != key {
		return false
	}
	if f := takeLock(); f != nil {
		f.Close()
		return false
	}
	return true
}
func autoStatus() string {
	if marker("enabled") == "" {
		return "Automatic logging is off."
	}
	if !autoRunning() || !loggingOn() {
		return "Logging needs attention. Close Civ V and apply the logging setting again."
	}
	if exists(localFile("warning")) {
		return "Recording interrupted. Check available disk space and folder access."
	}
	return "Automatic logging is on. You can close setup and play normally."
}
func removeOptional(p string) {
	if e := os.Remove(p); e != nil && !os.IsNotExist(e) {
		check(e)
	}
}
func stopHelper() {
	removeOptional(localFile("enabled"))
	for i := 0; i < 50; i++ {
		if f := takeLock(); f != nil {
			f.Close()
			removeOptional(localFile("ready"))
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	panic("Sync Check has not stopped yet. Try again.")
}
func knownApp() bool {
	p := recorderApp()
	if !exists(p) {
		return false
	}
	require(len(helper) > 0 && bytes.Equal(get(p, 16<<20), helper), "A different application already uses %s. It was left untouched.", p)
	return true
}
func removeApp() {
	if !knownApp() {
		return
	}
	for i := 0; i < 15; i++ {
		if os.Remove(recorderApp()) == nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	panic("Close Sync Check and try again to remove its Startup entry.")
}
func startHelper() {
	require(len(helper) > 0, "Recorder is unavailable.")
	directory(archiveFolder())
	check(os.MkdirAll(startupFolder(), 0700))
	expectDir(startupFolder())
	active := knownApp()
	if active && autoRunning() {
		return
	}
	stopHelper()
	defer func() {
		if x := recover(); x != nil {
			syncOptional(func() string { stopHelper(); removeApp(); return "" })
			panic(x)
		}
	}()
	if !active {
		// Stage outside Startup and publish only the complete application.
		f, e := os.CreateTemp(localState(), "sync-*.tmp")
		check(e)
		defer os.Remove(f.Name())
		_, e = f.Write(helper)
		end := f.Close()
		check(e)
		check(end)
		check(os.Chmod(f.Name(), 0700))
		require(!exists(recorderApp()), "Startup entry changed.")
		check(os.Rename(f.Name(), recorderApp()))
	}
	require(knownApp(), "Could not verify Sync Check.")
	var b [16]byte
	_, err := rand.Read(b[:])
	check(err)
	key := hex.EncodeToString(b[:])
	save(localFile("enabled"), []byte(key))
	c := exec.Command(recorderApp())
	c.Dir = localState()
	check(c.Start())
	done := make(chan error, 1)
	go func() { done <- c.Wait() }()
	for i := 0; i < 80; i++ {
		if autoRunning() {
			return
		}
		select {
		case <-done:
			panic("The Sync Check startup app exited early. Check Windows Startup settings.")
		case <-time.After(100 * time.Millisecond):
		}
	}
	panic("Could not confirm that Sync Check started.")
}
func configureAuto(on bool) string {
	require(!playing(), "Close Civilization V before changing logging.")
	check(os.MkdirAll(localState(), 0700))
	expectDir(localState())
	if on {
		was := ownsLog()
		defer func() {
			if x := recover(); x != nil {
				if !was {
					syncOptional(func() string { return setRecording(false) })
				}
				panic(x)
			}
		}()
		setRecording(true)
		startHelper()
		removeOptional(localFile("off"))
		return autoStatus()
	}
	stopHelper()
	if !exists(localFile("off")) {
		save(localFile("off"), []byte("Off\n"))
	}
	setRecording(false)
	removeApp()
	return "Automatic logging is off."
}

var archivedName = regexp.MustCompile(`^Civ5-[0-9]{8}-[0-9]{6}-[0-9]+\.c5sync\.txt$`)

func recordings() ([]string, string) {
	folder := archiveFolder()
	if !exists(folder) {
		return nil, ""
	}
	expectDir(folder)
	entries, e := os.ReadDir(folder)
	check(e)
	var names []string
	var list strings.Builder
	for _, entry := range entries {
		if !archivedName.MatchString(entry.Name()) || !entry.Type().IsRegular() {
			continue
		}
		st, e := entry.Info()
		check(e)
		if !st.Mode().IsRegular() || st.Size() < 7 {
			continue
		}
		f, e := os.Open(filepath.Join(folder, entry.Name()))
		check(e)
		var b [7]byte
		_, e = f.ReadAt(b[:], 0)
		f.Close()
		if e != nil || string(b[:]) != "LOAD 1\n" {
			continue
		}
		names = append(names, entry.Name())
		fmt.Fprintln(&list, entry.Name(), st.Size(), st.ModTime().UnixNano())
	}
	return names, hash([]byte(list.String()))
}
func clearLogs(stamp string) string {
	require(!playing(), "Close Civ V before deleting logs.")
	files, now := recordings()
	require(stamp != "" && now == stamp, "The saved recordings changed. Review the count again.")
	for _, name := range files {
		check(os.Remove(filepath.Join(archiveFolder(), name)))
	}
	if len(files) == 1 {
		return "Deleted one saved recording."
	}
	return fmt.Sprintf("Deleted %d saved recordings.", len(files))
}
func (v *status) logOptions() {
	// Optional diagnostics must never block installing or restoring a game.
	defer func() {
		if x := recover(); x != nil {
			v.SyncNote = fmt.Sprint("Check recording settings. ", x)
		}
	}()
	v.SyncOn = marker("enabled") != ""
	v.LogDefault = v.SyncOn || (!v.loggingOff && !exists(localFile("off")))
	if v.Match && v.SyncOn {
		v.Repair = !autoRunning() || !loggingOn() || !exists(recorderApp())
	}
	files, stamp := recordings()
	v.OldLogs = len(files)
	v.LogStamp = stamp
}
func (v *status) applyLogs(on bool, stamp string, installed bool) {
	showFolder := on && (installed || !v.SyncOn || v.Repair)
	started := false
	msg := syncOptional(func() string {
		if stamp != "" && on && marker("enabled") != "" {
			stopHelper()
		}
		result := configureAuto(on)
		started = on && autoRunning() && loggingOn()
		return result
	})
	if stamp != "" && !strings.HasPrefix(msg, "Logging needs attention") {
		msg += " " + syncOptional(func() string { return clearLogs(stamp) })
	}
	v.logOptions()
	v.SyncNote = msg
	if showFolder && started {
		// File Explorer is a convenience. A shell error must not undo a valid setup.
		defer func() {
			if recover() != nil {
				v.SyncNote += " Open saved logs manually from Sync Check."
			}
		}()
		expectDir(archiveFolder())
		openCopies()
	}
}
