package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

func api(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(join(os.Getenv("SystemRoot"), "System32", name+".dll"))
}

var ui = api("user32")
var shell = api("shell32")
var ole = api("ole32")

func text(s string) *uint16 { p, e := syscall.UTF16PtrFromString(s); check(e); return p }
func dialog(s string, style uintptr) uintptr {
	a, b := text(s), text("Civ V Ultimate  |  Trade Fix 1")
	v, _, _ := ui.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), style|0x10000)
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
	return v
}
func playing() bool {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	check(e)
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	check(syscall.Process32First(h, &p))
	for {
		if strings.HasPrefix(strings.ToLower(syscall.UTF16ToString(p.ExeFile[:])), "civilizationv") {
			return true
		}
		err := syscall.Process32Next(h, &p)
		if err == syscall.ERROR_NO_MORE_FILES {
			return false
		}
		check(err)
	}
}
func selectGame() string {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole.NewProc("OleInitialize").Call(0)
	need(hr == 0 || hr == 1, "Windows could not open the folder picker.")
	defer ole.NewProc("OleUninitialize").Call()
	type browse struct {
		owner, root     uintptr
		name, title     *uint16
		flags           uint32
		callback, param uintptr
		image           int32
	}
	var name, path [261]uint16
	msg := text("Select the Civilization V installation folder containing CivilizationV.exe.")
	info := browse{name: &name[0], title: msg, flags: 0x51}
	pid, _, _ := shell.NewProc("SHBrowseForFolderW").Call(uintptr(unsafe.Pointer(&info)))
	runtime.KeepAlive(info)
	runtime.KeepAlive(msg)
	runtime.KeepAlive(&name)
	if pid == 0 {
		return ""
	}
	defer ole.NewProc("CoTaskMemFree").Call(pid)
	ok, _, _ := shell.NewProc("SHGetPathFromIDListW").Call(pid, uintptr(unsafe.Pointer(&path[0])))
	need(ok != 0, "Select a local game folder.")
	return syscall.UTF16ToString(path[:])
}
func findGame() string {
	var roots []string
	for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if path := os.Getenv(env); filepath.IsAbs(path) {
			roots = append(roots, join(path, "Steam"))
		}
	}
	kpath := text(`Software\Valve\Steam`)
	var key syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, kpath, 0, syscall.KEY_QUERY_VALUE, &key) == nil {
		defer syscall.RegCloseKey(key)
		var val [512]uint16
		n := uint32(len(val) * 2)
		if syscall.RegQueryValueEx(key, text("SteamPath"), nil, nil, (*byte)(unsafe.Pointer(&val[0])), &n) == nil {
			roots = append(roots, syscall.UTF16ToString(val[:]))
		}
	}
	local := func(p string) bool {
		return filepath.IsAbs(p) && !strings.HasPrefix(p, `\\`) && len(filepath.VolumeName(p)) == 2
	}
	pattern := regexp.MustCompile(`(?im)^\s*"path"\s*"([^"]+)"`)
	for _, r := range roots {
		if !local(r) {
			continue
		}
		path := join(r, "steamapps", "libraryfolders.vdf")
		if st, e := os.Stat(path); e == nil && st.Mode().IsRegular() && st.Size() < 2<<20 {
			v, e := os.ReadFile(path)
			if e != nil {
				continue
			}
			for _, m := range pattern.FindAllSubmatch(v, -1) {
				roots = append(roots, strings.ReplaceAll(string(m[1]), `\\`, `\`))
			}
		}
	}
	games := map[string]string{}
	for _, r := range roots {
		if !local(r) {
			continue
		}
		g := join(r, "steamapps", "common", "Sid Meier's Civilization V")
		if normal(join(pack(g), "MPModsPack.Civ5Pkg")) {
			games[strings.ToLower(g)] = g
		}
	}
	if len(games) == 1 {
		for _, g := range games {
			return g
		}
	}
	return ""
}
func main() {
	defer func() {
		if err := recover(); err != nil {
			dialog(fmt.Sprint(err), 16)
		}
	}()
	serve()
}
func launch(url string) {
	p := text(url)
	rc, _, _ := shell.NewProc("ShellExecuteW").Call(0, 0, uintptr(unsafe.Pointer(p)), 0, 0, 1)
	runtime.KeepAlive(p)
	need(rc > 32, "Windows could not open the setup window.")
}

// Use an app window when Edge is available. Keep the default browser as fallback.
func showInstaller(url string) {
	for _, root := range []string{os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramFiles")} {
		if !filepath.IsAbs(root) {
			continue
		}
		p := filepath.Join(root, "Microsoft", "Edge", "Application", "msedge.exe")
		if st, err := os.Stat(p); err == nil && st.Mode().IsRegular() {
			c := exec.Command(p, "--app="+url, "--window-size=1050,736")
			if c.Start() == nil {
				go c.Wait()
				return
			}
		}
	}
	launch(url)
}
