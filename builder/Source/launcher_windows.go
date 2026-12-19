//go:build player

package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

func steamPlay()                  { launch("steam://rungameid/8930") }
func openLauncherFolder(g string) { launch(appFolder(g)) }
func runGame(g string, args []string) <-chan error {
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Dir = g
	check(cmd.Start())
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	return done
}

type comLink struct{ v *[21]uintptr }

func (p *comLink) release() {
	syscall.SyscallN(p.v[2], uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}
func (p *comLink) set(n int, value string, extra uintptr) {
	v := wide(value)
	r, _, _ := syscall.SyscallN(p.v[n], uintptr(unsafe.Pointer(p)), uintptr(unsafe.Pointer(v)), extra)
	runtime.KeepAlive(v)
	runtime.KeepAlive(p)
	require(int32(r) >= 0, "Windows could not write the desktop shortcut.")
}
func desktopRoot() string { return shellLocation(16) }
func menuLocations() (string, string, string) {
	return shellLocation(0x400b), shellLocation(2), shellLocation(0x4007) // DONT_VERIFY for optional folders
}
func refreshLinks(dir string) {
	path := wide(dir)
	// SHCNE_UPDATEDIR, SHCNF_PATHW. Ask Explorer to refresh this directory only.
	shell.NewProc("SHChangeNotify").Call(0x1000, 5, uintptr(unsafe.Pointer(path)), 0)
	runtime.KeepAlive(path)
}
func shellLocation(id uintptr) string {
	var folder [261]uint16
	rc, _, _ := shell.NewProc("SHGetFolderPathW").Call(0, id, 0, 0, uintptr(unsafe.Pointer(&folder[0])))
	dir := syscall.UTF16ToString(folder[:])
	require(rc == 0 && filepath.IsAbs(dir), "Windows shortcut folder unavailable.")
	return dir
}

func moveLink(src, dst string) error { return syscall.MoveFile(wide(src), wide(dst)) }

func withShellLink(fn func(*comLink, *comLink)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rc, _, _ := ole.NewProc("OleInitialize").Call(0)
	require(rc <= 1, "Desktop shortcut unavailable.")
	defer ole.NewProc("OleUninitialize").Call()
	cls := syscall.GUID{Data1: 0x00021401, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
	iid := cls
	iid.Data1 = 0x000214f9 // IShellLinkW
	persist := cls
	persist.Data1 = 0x0000010b // IPersistFile
	var obj, file *comLink
	rc, _, _ = ole.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&cls)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&obj)))
	require(rc == 0 && obj != nil, "Cannot create a shortcut.")
	defer obj.release()
	rc, _, _ = syscall.SyscallN(obj.v[0], uintptr(unsafe.Pointer(obj)), uintptr(unsafe.Pointer(&persist)), uintptr(unsafe.Pointer(&file)))
	require(rc == 0 && file != nil, "Cannot save shortcut.")
	defer file.release()
	fn(obj, file)
}

func writeLink(g, dest string) {
	withShellLink(func(obj, file *comLink) {
		obj.set(20, appPath(g), 0)
		obj.set(9, appFolder(g), 0)
		obj.set(7, "Choose Civilization V Ultimate or Standard", 0)
		for _, n := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe"} {
			if exists(filepath.Join(g, n)) {
				obj.set(17, filepath.Join(g, n), 0)
				break
			}
		}

		file.set(6, dest, 1)
	})
}

// Read only the stored target and arguments. Never resolve or run it.
func readLink(path string) (target, args string) {
	withShellLink(func(obj, file *comLink) {
		file.set(5, path, 0) // IPersistFile.Load, STGM_READ
		var p [261]uint16
		var a [32768]uint16
		rc, _, _ := syscall.SyscallN(obj.v[3], uintptr(unsafe.Pointer(obj)), uintptr(unsafe.Pointer(&p[0])), uintptr(len(p)), 0, 4) // SLGP_RAWPATH
		if rc != 0 {
			return
		}
		rc, _, _ = syscall.SyscallN(obj.v[10], uintptr(unsafe.Pointer(obj)), uintptr(unsafe.Pointer(&a[0])), uintptr(len(a)))
		runtime.KeepAlive(obj)
		if rc != 0 {
			return
		}
		if len(syscall.UTF16ToString(p[:])) >= 259 || len(syscall.UTF16ToString(a[:])) >= 32767 {
			return
		}
		target = syscall.UTF16ToString(p[:])
		args = syscall.UTF16ToString(a[:])
	})
	return
}
