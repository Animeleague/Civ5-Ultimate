package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

func registry(sub, name string) string {
	p, _ := syscall.UTF16PtrFromString(sub)
	v, _ := syscall.UTF16PtrFromString(name)
	var k syscall.Handle
	if syscall.RegOpenKeyEx(syscall.HKEY_CURRENT_USER, p, 0, syscall.KEY_QUERY_VALUE, &k) != nil {
		return ""
	}
	defer syscall.RegCloseKey(k)
	var b [4096]uint16
	size := uint32(len(b) * 2)
	if syscall.RegQueryValueEx(k, v, nil, nil, (*byte)(unsafe.Pointer(&b[0])), &size) != nil {
		return ""
	}
	return syscall.UTF16ToString(b[:])
}
func steamRoots() []string {
	list := []string{registry("Software\\Valve\\Steam", "SteamPath")}
	for _, v := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		if x := os.Getenv(v); x != "" {
			list = append(list, filepath.Join(x, "Steam"))
		}
	}
	return list
}
func docs() string {
	p := registry("Software\\Microsoft\\Windows\\CurrentVersion\\Explorer\\Shell Folders", "Personal")
	if p != "" {
		return p
	}
	return filepath.Join(os.Getenv("USERPROFILE"), "Documents")
}
func playing() bool {
	return hasProcess(func(n string) bool { return strings.HasPrefix(n, "civilizationv") })
}
func steamRunning() bool { return hasProcess(func(n string) bool { return n == "steam.exe" }) }
func hasProcess(match func(string) bool) bool {
	h, e := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	check(e)
	defer syscall.CloseHandle(h)
	var p syscall.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	check(syscall.Process32First(h, &p))
	for {
		if match(strings.ToLower(syscall.UTF16ToString(p.ExeFile[:]))) {
			return true
		}
		e = syscall.Process32Next(h, &p)
		if e == syscall.ERROR_NO_MORE_FILES {
			return false
		}
		check(e)
	}
}

// Only query the local debug snapshot. No configuration, journal or game DB edits.
func readCache() {
	p := filepath.Join(docs(), "My Games", "Sid Meier's Civilization 5", "cache", "Civ5DebugDatabase.db")
	st, e := os.Stat(p)
	check(e)
	fmt.Println("Debug snapshot updated", st.ModTime().Format(time.RFC3339))
	lib, e := syscall.LoadDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "winsqlite3.dll"))
	check(e)
	defer lib.Release()
	call := func(name string, args ...uintptr) uintptr {
		fn, e := lib.FindProc("sqlite3_" + name)
		check(e)
		rc, _, _ := fn.Call(args...)
		return rc
	}
	path, e := syscall.BytePtrFromString(p)
	check(e)
	var db, stmt uintptr
	rc := call("open_v2", uintptr(unsafe.Pointer(path)), uintptr(unsafe.Pointer(&db)), 1, 0)
	runtime.KeepAlive(path)
	if db != 0 {
		defer call("close", db)
	}
	require(rc == 0, "Cannot open the debug database read-only (%d)", rc)
	query, _ := syscall.BytePtrFromString("SELECT StartingExploreUnits, StartingDefenseUnits FROM Eras WHERE Type='ERA_ANCIENT'")
	rc = call("prepare_v2", db, uintptr(unsafe.Pointer(query)), 0xffffffff, uintptr(unsafe.Pointer(&stmt)), 0)
	runtime.KeepAlive(query)
	require(rc == 0, "No suitable Eras table in the latest cache (%d)", rc)
	defer call("finalize", stmt)
	require(call("step", stmt) == 100, "No Ancient era row")
	a, b := call("column_int", stmt, 0), call("column_int", stmt, 1)
	require(call("step", stmt) == 101, "Expected only one Ancient era row")
	fmt.Printf("Ancient explorers = %d, defenders = %d. Scout target = 1 and 0.\n", a, b)
	fmt.Println("Compare the timestamp with your last launch. This alone cannot prove the DLC loaded.")
}
