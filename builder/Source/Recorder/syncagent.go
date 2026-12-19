//go:build syncagent

// Standalone user-level recorder. No networking, game control or installer UI.
package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}
func require(ok bool, f string, a ...any) {
	if !ok {
		panic(fmt.Sprintf(f, a...))
	}
}
func directory(p string) {
	err := os.Mkdir(p, 0700)
	if !os.IsExist(err) {
		check(err)
	}
	st, e := os.Lstat(p)
	check(e)
	require(st.IsDir() && st.Mode()&os.ModeSymlink == 0, "Invalid log directory")
}
func signal(name, body string) {
	f, e := os.CreateTemp(localState(), "update-")
	check(e)
	defer os.Remove(f.Name())
	_, e = f.WriteString(body)
	end := f.Close()
	check(e)
	check(end)
	check(os.Rename(f.Name(), localFile(name)))
}
func main() {
	key := marker("enabled")
	if key == "" {
		return
	}
	lock := takeLock()
	if lock == nil {
		return
	}
	defer lock.Close()
	if marker("enabled") != key {
		return
	}
	r := sessionRecorder{enabled: true}
	defer r.close()
	// Skip the previous run's data on sign-in. Detect a truncated or replaced log.
	p := filepath.Join(rootDocs(), "Logs", "Lua.log")
	if st, err := os.Lstat(p); err == nil && st.Mode().IsRegular() && st.Size() > 0 && !playing() {
		if f, err := openGameLog(p); err == nil {
			size := st.Size()
			tail := make([]byte, min(size, 512))
			if _, err = f.ReadAt(tail, size-int64(len(tail))); err == nil {
				r.prev = st
				r.offset = size
				r.tail = bytes.Clone(tail)
			}
			f.Close()
		}
	}
	signal("ready", key)
	defer os.Remove(localFile("ready"))
	previous := "-"
	for marker("enabled") == key {
		r.poll()
		if r.problem != previous {
			if r.problem != "" {
				signal("warning", r.problem)
			} else {
				os.Remove(localFile("warning"))
			}
			previous = r.problem
		}
		time.Sleep(time.Second)
	}
}
