//go:build player

package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// One recorder per signed-in user.
// No daemon. Never keep the game's log open between polls.
type sessionRecorder struct {
	enabled bool
	file    *os.File
	prev    os.FileInfo
	offset  int64
	tail    []byte
	problem string
	latest  string
	written int64
}

func (r *sessionRecorder) rotate() {
	if r.file != nil {
		r.file.Close()
		r.file = nil
	}
	r.offset = 0
	r.prev = nil
	r.tail = nil
	r.written = 0
}
func (r *sessionRecorder) close() {
	r.poll()
	r.enabled = false
	r.rotate()
}
func (r *sessionRecorder) poll() {
	if !r.enabled {
		return
	}
	defer func() {
		if x := recover(); x != nil {
			r.problem = fmt.Sprint(x)
		}
	}()
	r.problem = ""
	path := filepath.Join(rootDocs(), "Logs", "Lua.log")
	fi, err := os.Lstat(path)
	if os.IsNotExist(err) {
		r.rotate()
		return
	}
	check(err)
	require(fi.Mode().IsRegular(), "Expected a normal Lua.log file.")
	f, err := openGameLog(path)
	check(err)
	defer f.Close()
	fi, err = f.Stat()
	check(err)
	if r.prev != nil && (!os.SameFile(fi, r.prev) || fi.Size() < r.offset) {
		r.rotate()
	}
	if len(r.tail) > 0 {
		buf := make([]byte, len(r.tail))
		_, err = f.ReadAt(buf, r.offset-int64(len(buf)))
		if err != nil || !bytes.Equal(r.tail, buf) {
			r.rotate()
		}
	}
	r.prev = fi
	if fi.Size() == r.offset {
		return
	}
	// Bound memory even if a different mod has generated a very large log.
	for i := 0; i < 16 && r.offset < fi.Size(); i++ {
		b := make([]byte, min(int64(2<<20), fi.Size()-r.offset))
		_, err = f.ReadAt(b, r.offset)
		check(err)
		end := bytes.LastIndexByte(b, '\n') + 1
		if end == 0 {
			if len(b) < 2<<20 {
				return
			}
			end = len(b)
		}
		b = b[:end]
		data := syncExtract(bytes.NewReader(b))
		r.appendGames(data)
		r.tail = bytes.Clone(b[max(0, len(b)-512):])
		r.offset += int64(end)
	}
}

// Each LOAD starts a separate file, including reloads during the same process.
// Discard unrelated lines before the first marker.
func (r *sessionRecorder) appendGames(data string) {
	for data != "" {
		if strings.HasPrefix(data, "LOAD 1\n") {
			if r.file != nil {
				r.file.Close()
				r.file = nil
			}
			r.written = 0
			directory(archiveFolder())
			file, err := os.CreateTemp(archiveFolder(), "Civ5-"+time.Now().Format("20060102-150405")+"-*.c5sync.txt")
			check(err)
			r.file = file
			r.latest = filepath.Base(file.Name())
		}
		j := strings.Index(data, "\nLOAD 1\n")
		if j < 0 {
			j = len(data)
		} else {
			j++
		}
		part := data[:j]
		data = data[j:]
		if r.file == nil {
			continue
		}
		n, e := io.WriteString(r.file, part)
		r.written += int64(n)
		if e != nil || n != len(part) {
			r.file.Close()
			r.file = nil
			panic("Recording interrupted. Check disk space.")
		}
		check(r.file.Sync())
	}
}
