//go:build player

package main

import (
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func startupFolder() string {
	var p [260]uint16
	shell := syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "shell32.dll"))
	hr, _, _ := shell.NewProc("SHGetFolderPathW").Call(0, 7, 0, 0, uintptr(unsafe.Pointer(&p[0])))
	path := syscall.UTF16ToString(p[:])
	require(hr == 0 && filepath.IsAbs(path), "Windows Startup folder unavailable.")
	return path
}
func localState() string {
	p, e := os.UserCacheDir()
	check(e)
	require(filepath.IsAbs(p), "Missing local profile.")
	return filepath.Join(p, "Civ V Ultimate", "Sync Check")
}
func takeLock() *os.File {
	name := localFile("running.lock")
	p, err := syscall.UTF16PtrFromString(name)
	check(err)
	h, err := syscall.CreateFile(p, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil
	}
	return os.NewFile(uintptr(h), name)
}
func openGameLog(path string) (*os.File, error) {
	p, e := syscall.UTF16PtrFromString(path)
	if e != nil {
		return nil, e
	}
	h, e := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(h), path), nil
}
