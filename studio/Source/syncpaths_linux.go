//go:build player

package main

import (
	"os"
	"path/filepath"
	"syscall"
)

func startupFolder() string {
	require(filepath.IsAbs(docs()), "Missing TEST_DOCS")
	return filepath.Join(docs(), "Startup")
}
func localState() string {
	require(filepath.IsAbs(docs()), "Missing TEST_DOCS")
	return filepath.Join(docs(), "Local")
}
func takeLock() *os.File {
	f, e := os.OpenFile(localFile("running.lock"), os.O_CREATE|os.O_WRONLY, 0600)
	if e != nil {
		return nil
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		return nil
	}
	return f
}
func openGameLog(path string) (*os.File, error) { return os.Open(path) }
