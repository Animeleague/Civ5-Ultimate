//go:build player

package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func steamPath(g string) string       { return filepath.Join(appFolder(g), "Steam Start.exe") }
func launchOption(path string) string { return "\"" + path + "\" --steam %command%" }

type steamField struct {
	start, end int
	value      string
	app        bool
}

// Scan text KeyValues, retaining offsets. Never reserialise the rest of
// localconfig (including other games, user settings or unknown escapes).
func readSteamField(b []byte) (out steamField) {
	const bad = "Unrecognised Steam settings. Use Steam & shortcuts."
	i := 0
	if bytes.HasPrefix(b, []byte{0xef, 0xbb, 0xbf}) {
		i = 3
	}
	skip := func() {
		for i < len(b) {
			switch b[i] {
			case ' ', '\t', '\r', '\n':
				i++
			case '/':
				require(i+1 < len(b) && b[i+1] == '/', bad)
				for i < len(b) && b[i] != '\n' {
					i++
				}
			default:
				return
			}
		}
	}
	word := func() string {
		require(i < len(b) && b[i] == '"', bad)
		i++
		var v strings.Builder
		for i < len(b) {
			c := b[i]
			i++
			if c == '"' {
				return v.String()
			}
			if c == '\\' {
				require(i < len(b), bad)
				if b[i] == '\\' || b[i] == '"' {
					c = b[i]
					i++
				}
			}
			v.WriteByte(c)
		}
		panic(bad)
	}
	path := []string{"UserLocalConfigStore", "Software", "Valve", "Steam", "apps", "8930"}
	var parse func(int, bool)
	parse = func(depth int, matched bool) {
		require(depth < 96, bad)
		for {
			skip()
			if i == len(b) {
				require(depth == 0, bad)
				return
			}
			if b[i] == '}' {
				require(depth > 0, bad)
				if matched && depth == len(path) {
					require(!out.app, bad)
					out.app = true
					if out.end == 0 {
						out.start = i
						out.end = i
					}
				}
				i++
				return
			}
			key := word()
			skip()
			require(i < len(b), bad)
			field := matched && depth == len(path) && strings.EqualFold(key, "LaunchOptions")
			next := matched && depth < len(path) && strings.EqualFold(key, path[depth])
			if b[i] == '{' {
				require(!field, bad)
				i++
				parse(depth+1, next)
				continue
			}
			start := i
			v := word()
			if field {
				require(out.end == 0, bad)
				out.start = start
				out.end = i
				out.value = v
			}
		}
	}
	parse(0, true)
	return
}

func steamConfig() (file string, data []byte, field steamField) {
	seen := map[string]bool{}
	for _, root := range steamRoots() {
		if !filepath.IsAbs(root) {
			continue
		}
		dir := filepath.Join(root, "userdata")
		key := strings.ToLower(dir)
		if seen[key] || !exists(dir) {
			continue
		}
		seen[key] = true
		expectDir(dir)
		profiles, e := os.ReadDir(dir)
		check(e)
		for _, user := range profiles {
			id := user.Name()
			if !user.IsDir() || id == "0" || strings.Trim(id, "0123456789") != "" {
				continue
			}
			cfg := filepath.Join(dir, id, "config")
			if !exists(cfg) {
				continue
			}
			expectDir(cfg)
			p := filepath.Join(cfg, "localconfig.vdf")
			if !exists(p) {
				continue
			}
			b := get(p, 32<<20)
			f := readSteamField(b)
			if !f.app {
				continue
			}
			require(file == "", "Multiple Steam accounts. Connect yours via Steam & shortcuts.")
			file, data, field = p, b, f
		}
	}
	require(file != "", "Steam profile unavailable. See Steam & shortcuts in the desktop launcher.")
	return
}

func replaceOption(p string, b []byte, f steamField, value string) {
	quote := "\"" + strings.NewReplacer("\\", "\\\\", "\"", "\\\"").Replace(value) + "\""
	if f.start == f.end {
		nl := "\n"
		if bytes.Contains(b, []byte("\r\n")) {
			nl = "\r\n"
		}
		line := b[bytes.LastIndexByte(b[:f.start], '\n')+1 : f.start]
		indent := string(line)
		if strings.TrimSpace(indent) != "" {
			indent = ""
			quote = nl + "\t\"LaunchOptions\"\t\t" + quote + nl
		} else {
			quote = "\t\"LaunchOptions\"\t\t" + quote + nl + indent
		}
	}
	out := append(append(bytes.Clone(b[:f.start]), quote...), b[f.end:]...)
	parsed := readSteamField(out)
	require(parsed.app && parsed.value == value, "Could not verify Steam settings.")
	tmp, e := os.CreateTemp(filepath.Dir(p), "civ5-*.tmp")
	check(e)
	defer os.Remove(tmp.Name())
	defer tmp.Close()
	_, e = tmp.Write(out)
	check(e)
	check(tmp.Sync())
	check(tmp.Close())
	require(bytes.Equal(get(tmp.Name(), 32<<20), out) && bytes.Equal(get(p, 32<<20), b), "Steam settings changed. Retry.")
	require(!steamRunning(), "Steam is running. You can connect later from Steam & shortcuts.")
	check(os.Rename(tmp.Name(), p))
	require(bytes.Equal(get(p, 32<<20), out), "Steam changed its settings. Check Launch Options.")
}

// Only manage a blank field, this version or our exact previous command.
// Never stop Steam or assume a particular account on a shared PC.
func steamLink(g, operation string) (ready bool, note string) {
	defer func() {
		if x := recover(); x != nil {
			ready = false
			note = fmt.Sprint(x)
		}
	}()
	if operation == "setup" && steamRunning() {
		return false, "Open Civilization 5 Ultimate from Start or your desktop."
	}
	p, b, f := steamConfig()
	option := steamOption(g)
	ready = f.value == option
	if operation == "check" {
		return ready, ""
	}
	if operation == "remove" {
		if !ready {
			return false, ""
		}
		if steamRunning() {
			return false, "Clear the Civ V launch option in Steam."
		}
		replaceOption(p, b, f, "")
		return false, "Steam disconnected."
	}
	if !ready {
		require(f.value == "" || f.value == launchOption(appPath(g)), "Custom Steam options kept. See Steam & shortcuts.")
		require(!strings.ContainsAny(g, "%\"\r\n"), "Use the desktop shortcut for this game folder.")
		require(!steamRunning(), "You can play now. Use Connect Steam next time Steam is closed.")
		replaceOption(p, b, f, option)
	}
	return true, "Steam connected. Ultimate is the default."
}
