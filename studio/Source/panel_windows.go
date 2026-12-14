//go:build !player

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

func system(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", name+".dll"))
}

var shell = system("shell32")
var ole = system("ole32")
var gui = system("user32")

func wide(s string) *uint16 { p, e := syscall.UTF16PtrFromString(s); check(e); return p }
func launch(url string) {
	p := wide(url)
	rc, _, _ := shell.NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
	runtime.KeepAlive(p)
	require(rc > 32, "Windows could not open %s. Check the default browser.", url)
}
func openDir(dir string) {
	// Ask Explorer to reveal the installer. Never run the generated EXE.
	root := os.Getenv("SystemRoot")
	require(filepath.IsAbs(root), "Windows folder unavailable.")
	explorer := filepath.Join(root, "explorer.exe")
	cmd := exec.Command(explorer, "/select,", filepath.Join(dir, "Civ5-Pack-Setup.exe"))
	check(cmd.Start())
	go func() { _ = cmd.Wait() }()
}
func reportErr(s string) {
	a, b := wide(s), wide("Civ V Modpack Builder")
	gui.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), 16)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
}
func pickFolder() string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rc, _, _ := ole.NewProc("OleInitialize").Call(0)
	require(rc <= 1, "Windows folder picker is unavailable. Paste the folder path instead.")
	defer ole.NewProc("OleUninitialize").Call()
	type browseInfo struct {
		Owner, Root     uintptr
		Display, Title  *uint16
		Flags           uint32
		Callback, Param uintptr
		Image           int32
	}
	var name, path [261]uint16
	owner, _, _ := gui.NewProc("GetForegroundWindow").Call()
	info := browseInfo{Owner: owner, Display: &name[0], Title: wide("Choose a folder for Civ V Modpack Builder"), Flags: 0x51}
	pidl, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info)
	runtime.KeepAlive(&name)
	if pidl == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(pidl)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pidl, uintptr(unsafe.Pointer(&path[0])))
	require(ok != 0, "Choose a local folder.")
	return syscall.UTF16ToString(path[:])
}
