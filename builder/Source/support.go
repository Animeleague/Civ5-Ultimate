package main

import (
	"archive/zip"
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"time"
)

//go:embed support.html
var supportUI []byte

//go:embed Credits.txt
var creditsText []byte

//go:embed ThirdParty.txt
var licenceText []byte

const toolsVersion = "7.0 Test 2"

type reportOptions struct {
	Pick          []string
	Note, Context string
}
type reportItem struct {
	ID, Name, Kind, Modified string
	Size                     int64
	path                     string
	info                     os.FileInfo
}

func supportPage(page []byte) []byte {
	return bytes.Replace(page, []byte("<!--support-->"), supportUI, 1)
}

var dumpPattern = regexp.MustCompile(`(?i)^(?:civilizationv(?:_dx11|_tablet)?(?:\.exe)?|civ5|cvminidump|minidump)[_. -][a-z0-9_. -]*\.(?:mdmp|dmp)$|^(?:civilizationv(?:_dx11|_tablet)?|civ5|cvminidump|minidump)\.(?:mdmp|dmp)$`)
var syncPattern = regexp.MustCompile(`^Civ5-[0-9]{8}-[0-9]{6}-[0-9]+\.c5sync\.txt$`)
var userPart = regexp.MustCompile(`(?i)([a-z]:[\\/]users[\\/]|/(?:home|users)/)[^\\/\r\n]+`)

func reportClean(b []byte) []byte {
	return userPart.ReplaceAll(b, []byte("${1}[user]"))
}
func reportDir(p string) bool {
	if !filepath.IsAbs(p) || strings.HasPrefix(p, `\\`) || strings.HasPrefix(p, "//") {
		return false
	}
	for {
		s, e := os.Lstat(p)
		if e != nil || !s.IsDir() || s.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return false
		}
		next := filepath.Dir(p)
		if next == p {
			return true
		}
		p = next
	}
}

// Only fixed local directories and known Civ V file types can become
// attachments. The browser receives opaque IDs, never source paths.
func attachments(game string) ([]reportItem, []string) {
	root := rootDocs()
	chosen := map[string]reportItem{}
	ignored := map[string]bool{}
	add := func(dir, file, name, kind string, limit int64) {
		p := filepath.Join(dir, file)
		info, e := os.Lstat(p)
		if e != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return
		}
		if info.Size() > limit {
			ignored[name] = true
			return
		}
		if old, ok := chosen[name]; ok && !info.ModTime().After(old.info.ModTime()) {
			return
		}
		id := hash([]byte(fmt.Sprintf("%s|%s|%d|%d", p, name, info.Size(), info.ModTime().UnixNano())))
		chosen[name] = reportItem{id, name, kind, info.ModTime().UTC().Format(time.RFC3339), info.Size(), p, info}
	}
	logs := filepath.Join(root, "Logs")
	if reportDir(logs) {
		for _, n := range []string{"Lua.log", "Database.log", "xml.log", "net_message_debug.log", "Network.log"} {
			add(logs, n, "Logs/"+n, "log", 32<<20)
		}
	}
	scan := func(dir, kind string) {
		if !reportDir(dir) {
			return
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			n := e.Name()
			switch kind {
			case "sync":
				if syncPattern.MatchString(n) {
					add(dir, n, "Latest.c5sync.txt", kind, 24<<20)
				}
			case "save":
				if strings.HasSuffix(strings.ToLower(n), ".civ5save") {
					add(dir, n, "Multiplayer-Autosave.Civ5Save", kind, 32<<20)
				}
			case "dump":
				if dumpPattern.MatchString(n) && (!strings.HasPrefix(strings.ToLower(n), "minidump") || dir == game || dir == root || dir == logs) {
					add(dir, n, "Civ5-crash.mdmp", kind, 64<<20)
				}
			}
		}
	}
	scan(filepath.Join(root, "Sync Check"), "sync")
	scan(filepath.Join(root, "Saves", "multi", "auto"), "save")
	scan(root, "dump")
	scan(logs, "dump")
	if reportDir(game) && gameOK(game) {
		scan(game, "dump")
	}
	for _, d := range steamRoots() {
		if d != "" {
			scan(filepath.Join(d, "dumps"), "dump")
		}
	}
	if d := os.Getenv("LOCALAPPDATA"); d != "" {
		scan(filepath.Join(d, "CrashDumps"), "dump")
	}
	list := []reportItem{}
	for _, v := range chosen {
		list = append(list, v)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Name < list[j].Name })
	skipped := []string{}
	for n := range ignored {
		skipped = append(skipped, n)
	}
	sort.Strings(skipped)
	return list, skipped
}
func reportBytes(v reportItem) ([]byte, error) {
	changed := fmt.Errorf("%s changed or is unavailable. Reopen the report to refresh.", v.Name)
	if !reportDir(filepath.Dir(v.path)) {
		return nil, changed
	}
	f, e := os.Open(v.path)
	if e != nil {
		return nil, changed
	}
	defer f.Close()
	same := func() bool {
		info, e := f.Stat()
		return e == nil && info.Mode().IsRegular() && os.SameFile(info, v.info) && info.Size() == v.Size && info.ModTime().Equal(v.info.ModTime())
	}
	if !same() {
		return nil, changed
	}
	if v.Kind == "log" && v.Size > 2<<20 {
		if _, e = f.Seek(v.Size-(2<<20), io.SeekStart); e != nil {
			return nil, changed
		}
	}
	data, e := io.ReadAll(io.LimitReader(f, v.Size+1))
	if e != nil || !same() {
		return nil, changed
	}
	switch v.Kind {
	case "dump":
		if !bytes.HasPrefix(data, []byte("MDMP")) {
			return nil, fmt.Errorf("Unrecognised crash file. Untick the dump and try again.")
		}
	case "save":
		if !bytes.HasPrefix(data, []byte("CIV5")) {
			return nil, fmt.Errorf("Unrecognised autosave. Untick the save and try again.")
		}
	case "log", "sync":
		if bytes.IndexByte(data, 0) >= 0 {
			return nil, fmt.Errorf("Cannot read %s as text. Untick it and try again.", v.Name)
		}
		data = reportClean(data)
	}
	return data, nil
}
func makeReport(items []reportItem, opt reportOptions, tool string, now time.Time) ([]byte, error) {
	pick := map[string]bool{}
	for _, id := range opt.Pick {
		pick[id] = true
	}
	var total int64
	var rows []reportItem
	for _, item := range items {
		if !pick[item.ID] {
			continue
		}
		delete(pick, item.ID)
		total += item.Size
		rows = append(rows, item)
	}
	if len(pick) != 0 {
		return nil, fmt.Errorf("The available files changed. Reopen the report to refresh.")
	}
	if total > 120<<20 {
		return nil, fmt.Errorf("Select fewer files to stay within 120 MB.")
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "Ultimate Civ5 Builder | %s | %s\r\n%s | %s/%s\r\n\r\n%s\r\n\r\nPlayer notes\r\n%s\r\n\r\nAttachments (source sizes and times in UTC)\r\n", tool, toolsVersion, now.UTC().Format(time.RFC3339), runtime.GOOS, runtime.GOARCH, opt.Context, opt.Note)
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	add := func(name string, data []byte) error {
		dest, e := z.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: now.UTC()})
		if e != nil {
			return e
		}
		_, e = dest.Write(data)
		return e
	}
	for _, v := range rows {
		data, e := reportBytes(v)
		if e != nil {
			return nil, e
		}
		fmt.Fprintf(&summary, "%s | %d bytes | %s\r\n", v.Name, v.Size, v.Modified)
		if e = add(v.Name, data); e != nil {
			return nil, e
		}
	}
	summary.WriteString("\r\nGame logs contain up to the last 2 MiB per file. Review before sharing privately.\r\n")
	if e := add("Report.txt", reportClean([]byte(summary.String()))); e != nil {
		return nil, e
	}
	if e := z.Close(); e != nil {
		return nil, e
	}
	return b.Bytes(), nil
}

// Inside the existing loopback session's origin and token checks.
func handleSupport(w http.ResponseWriter, action string, opts reportOptions, game, tool string) (ok bool) {
	if !strings.HasPrefix(action, "help-") {
		return false
	}
	defer func() {
		if recover() != nil {
			http.Error(w, "Could not read the local report files.", 500)
			ok = true
		}
	}()
	switch action {
	case "help-credits", "help-licences":
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if action == "help-credits" {
			w.Write(creditsText)
		} else {
			w.Write(licenceText)
		}
	case "help-files", "help-zip":
		list, skipped := attachments(game)
		if action == "help-files" {
			json.NewEncoder(w).Encode(map[string]any{"Files": list, "Skipped": skipped})
			return true
		}
		now := time.Now()
		data, e := makeReport(list, opts, tool, now)
		if e != nil {
			http.Error(w, e.Error(), 409)
			return true
		}
		w.Header().Set("Content-Type", "application/zip")
		w.Header().Set("Content-Disposition", "attachment; filename=Civ5-Report-"+now.Format("20060102-150405")+".zip")
		w.Write(data)
	default:
		http.Error(w, "Unknown report action", 400)
	}
	return true
}
