package main

import (
	"bytes"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

var mapEntry = regexp.MustCompile(`(?m)^\s*(?:function\s+GetMapScriptInfo\s*\(|GetMapScriptInfo\s*=\s*function\s*\()`)
var mapIncludes = regexp.MustCompile(`(?m)^\s*include\s*\(?\s*["']([^"']+)["']`)

func customLua(p string) bool {
	return strings.EqualFold(filepath.Ext(p), ".lua") && p != sixScript && p != sixHelper
}
func scriptSource(p string, b []byte) {
	require(len(b) > 0 && len(b) <= 4<<20 && utf8.Valid(b) && !bytes.ContainsAny(b, "\x00\x1b") && !strings.ContainsAny(p, "\r\n"), "Expected a UTF-8 map script or helper in %s", p)
}
func isMapRoot(p string, b []byte) bool {
	if p == sixHelper {
		return false
	}
	return !customLua(p) || mapEntry.Match(bytes.TrimPrefix(b, []byte{0xef, 0xbb, 0xbf}))
}

// Resolve local literal includes recursively. Engine-provided libraries have
// no local copy. Never read paths requested by the script or run its code.
func mapGroup(t tree, p string) tree {
	out := tree{p: t[p]}
	if p == sixScript {
		out[sixHelper] = t[sixHelper]
	}
	if !customLua(p) {
		return out
	}
	lookup := map[string]string{}
	for f := range t {
		if customLua(f) {
			lookup[strings.ToLower(f)] = f
		}
	}
	var visit func(string)
	visit = func(file string) {
		for _, m := range mapIncludes.FindAllSubmatch(t[file], -1) {
			k := strings.ToLower(string(m[1]))
			if !strings.HasSuffix(k, ".lua") {
				k += ".lua"
			}
			if f := lookup[k]; f != "" && out[f] == nil {
				require(!isMapRoot(f, t[f]), "A map script cannot be a helper for %s", p)
				out[f] = t[f]
				visit(f)
			}
		}
	}
	visit(p)
	return out
}
func validateScripts(t tree) {
	used := map[string]bool{}
	for p, b := range t {
		if isMapRoot(p, b) {
			for k := range mapGroup(t, p) {
				used[k] = true
			}
		}
	}
	for p := range t {
		require(used[p], "%s has no GetMapScriptInfo entry point or linked map. Use a separate folder for each map with its literal include helpers.", p)
	}
}
func shortCode(hex string) string { return strings.ToUpper(hex[:4] + "-" + hex[4:8] + "-" + hex[8:12]) }
func gameCode(t tree) string {
	// The verified observer carries the complete pre-install gameplay digest.
	// Client-specific front-end files are added afterwards.
	if b := t[observerPath]; len(b) > 0 {
		return shortCode(hash(b))
	}
	return shortCode(digest(t))
}
func mapCodes(t tree) []string {
	var codes []string
	for p, b := range t {
		if isMapRoot(p, b) {
			codes = append(codes, fmt.Sprintf("%s  ·  %s", mapName(p), shortCode(digest(mapGroup(t, p)))))
		}
	}
	sort.Strings(codes)
	return codes
}
func matchText(t, maps tree) string {
	return strings.Join(append([]string{"Pack  ·  " + gameCode(t)}, mapCodes(maps)...), "\r\n")
}
