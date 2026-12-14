//go:build !player

package main

import (
	"bytes"
	"encoding/xml"
	"io"
	"path/filepath"
	"sort"
	"strings"
)

// Read declarations only. Helper libraries receive a badge but never count
// as game-core replacements unless a SetDllPath action designates one.
func dllDetails(m source) (files []string, core bool) {
	d := xml.NewDecoder(bytes.NewReader(m.Meta))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		check(err)
		n, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		if strings.EqualFold(n.Name.Local, "SetDllPath") {
			core = true
		}
		if !strings.EqualFold(n.Name.Local, "File") {
			continue
		}
		var raw string
		check(d.DecodeElement(&raw, &n))
		path := strings.ReplaceAll(strings.TrimSpace(raw), "\\", "/")
		base := strings.ToLower(filepath.Base(path))
		if !strings.HasSuffix(base, ".dll") {
			continue
		}
		files = append(files, path)
		switch base {
		case "cvgamecore.dll", "cvgamecore_expansion1.dll", "cvgamecore_expansion2.dll", "cvgamecoredll.dll", "cvgamecoredll_expansion1.dll", "cvgamecoredll_expansion2.dll":
			core = true
		}
	}
	sort.Strings(files)
	return
}
func checkSelection(rows []item, selected map[string]bool) {
	var competing []string
	for _, r := range rows {
		if selected[r.ID] && r.GameDLL {
			competing = append(competing, r.Name)
		}
	}
	require(len(competing) < 2, "Competing game DLLs in %s. Select only one of these mods.", strings.Join(competing, ", "))
	for _, r := range rows {
		if selected[r.ID] {
			require(r.Issue == "", "%s", r.Issue)
		}
	}
}
