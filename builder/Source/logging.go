//go:build !player

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var logSetting = regexp.MustCompile(`(?mi)^[ \t]*LoggingEnabled[ \t]*=[ \t]*([01])[ \t]*(?:[;#][^\r\n]*)?\r?$`)

func configFile() string { return filepath.Join(rootDocs(), "config.ini") }
func loggingOffset(b []byte) int {
	start := 0
	if bytes.HasPrefix(b, []byte{239, 187, 191}) {
		start = 3
	}
	indices := logSetting.FindAllSubmatchIndex(b[start:], -1)
	require(len(indices) == 1, "Expected one LoggingEnabled setting in %s. Close Civ V and check config.ini.", configFile())
	return start + indices[0][2]
}
func loggingOn() bool {
	b := get(configFile(), 4<<20)
	return b[loggingOffset(b)] == '1'
}

// Only the existing digit is changed. Keep comments, BOM and unrelated
// settings byte-identical, including settings rewritten by Civ V on exit.
func changeLogging(on bool) bool {
	require(!playing(), "Close Civ V before changing logging.")
	p := configFile()
	original := get(p, 4<<20)
	pos := loggingOffset(original)
	digit := byte('0')
	if on {
		digit = '1'
	}
	if original[pos] == digit {
		return false
	}
	if on {
		path := fmt.Sprintf("%s.before-export-%d.bak", p, time.Now().UnixNano())
		save(path, original)
		require(bytes.Equal(original, get(path, 4<<20)), "Cannot verify config backup")
	}
	f, e := os.OpenFile(p, os.O_RDWR, 0)
	check(e)
	defer f.Close()
	b := make([]byte, len(original))
	n, e := f.ReadAt(b, 0)
	check(e)
	stat, e := f.Stat()
	check(e)
	require(n == len(original) && stat.Size() == int64(n) && bytes.Equal(original, b) && !playing(), "Config changed. Close the game and retry.")
	_, e = f.WriteAt([]byte{digit}, int64(pos))
	check(e)
	check(f.Sync())
	return true
}
