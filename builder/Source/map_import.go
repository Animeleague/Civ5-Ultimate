//go:build !player

package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const suggestedSHA = "44142869a9ae24a1e24e083e7d39b29224f1e310c492064bd4b48bc6fad64690"
const atlasSHA = "1b924d30cd5c9bccee366c45e9fd1a0db9937e14c70528a170c0537ab509e7c8"
const optionalSHA = "4958265eff90238cf164004e97cad9e7e78d2be9650a6e110da8293e83a9f5c0"

func (s *session) importMaps(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	require(s.active == nil, "Finish the game export first.")
	r.Body = http.MaxBytesReader(w, r.Body, (40<<20)+(1<<20))
	parts, e := r.MultipartReader()
	check(e)
	files := tree{}
	total := 0
	add := func(p string, b []byte) {
		total += len(b)
		require(len(files) < 128 && total <= maxMapBytes, "Import up to 32 MiB of maps at once.")
		require(files[p] == nil, "Duplicate file %s", p)
		mapFile(p, b)
		files[p] = b
	}
	for {
		part, e := parts.NextPart()
		if e == io.EOF {
			break
		}
		check(e)
		p := part.FileName()
		require(p != "" && part.FormName() == "maps", "Choose map files.")
		b, e := io.ReadAll(part)
		check(e)
		check(part.Close())
		if strings.EqualFold(filepath.Ext(p), ".zip") {
			for name, body := range readMaps(b, true) {
				add(name, body)
			}
		} else {
			add(p, b)
		}
	}
	require(len(files) > 0, "Choose at least one map.")
	root := s.libraryRoot
	expectDir(root)
	incoming := mapZip(files)
	existing := mapCatalog(root)
	var count int
	size := 0
	known := map[string]string{}
	for _, row := range existing {
		for n, v := range row.Files {
			known[strings.ToLower(n)] = hash(v)
			size += len(v)
		}
	}
	for _, n := range names(files) {
		if isMapRoot(n, files[n]) {
			count++
		}
		if v, ok := known[strings.ToLower(n)]; ok {
			require(v == hash(files[n]) && !isMapRoot(n, files[n]), "%s is already in your library. Existing files were left alone.", n)
		}
	}
	require(len(existing)+count <= 256 && size+total <= 96<<20, "This exceeds the map library limit.")
	dest := filepath.Join(root, "Imported-"+hash(incoming)[:12]+".zip")
	f, e := os.OpenFile(dest, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	check(e)
	keep := false
	defer func() {
		if !keep {
			f.Close()
			os.Remove(dest)
		}
	}()
	_, e = f.Write(incoming)
	check(e)
	check(f.Close())
	updated := mapCatalog(root)
	require(len(updated) == len(existing)+count, "Map verification failed.")
	keep = true
	check(json.NewEncoder(w).Encode(map[string]any{"notice": fmt.Sprintf("Added %d to your library. Tick the maps to include them.", count), "pack": filepath.Base(dest)}))
}
