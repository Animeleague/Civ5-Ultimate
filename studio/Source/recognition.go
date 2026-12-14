//go:build !player

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// The catalogue describes cached database transformations. A miss falls
// through to the generic parsers, including for a new release of an old mod.
//
//go:embed catalog.json
var catalogueData []byte

type recipe struct {
	Owner, Marker  string
	Actions, Hooks []string
}

var catalog struct {
	Empty   []string
	Recipes map[string]recipe
}

func init() { check(json.Unmarshal(catalogueData, &catalog)) }
func recipeFor(m source) (recipe, bool) {
	r, ok := catalog.Recipes[digest(m.Files)]
	if !ok || !slices.Equal(m.DB, r.Actions) || !slices.Equal(scriptPaths(m), r.Hooks) {
		return recipe{}, false
	}
	return r, true
}
func scriptPaths(m source) []string {
	var doc struct {
		Hooks []struct {
			Kind string `xml:"type,attr"`
			Path string `xml:"file,attr"`
		} `xml:"EntryPoints>EntryPoint"`
	}
	check(xml.Unmarshal(m.Meta, &doc))
	var paths []string
	for _, h := range doc.Hooks {
		require(h.Kind == "InGameUIAddin", "Unsupported entry point %s in %s", h.Kind, m.Name)
		paths = append(paths, clean(h.Path))
	}
	return paths
}

var hookName = regexp.MustCompile(`(?i)^[a-z0-9_][a-z0-9_ -]*\.lua$`)

func plainLua(b []byte) bool {
	return len(bytes.TrimSpace(b)) > 0 && utf8.Valid(b) && !bytes.ContainsAny(b, "\x00\x1b")
}
func checkInputs(m source) {
	seen := map[string]bool{}
	claim := func(p string) []byte {
		k := strings.ToLower(clean(p))
		require(!seen[k] && len(m.Files[k]) > 0, "Duplicate, missing or empty action file %s in %s", p, m.Name)
		seen[k] = true
		return m.Files[k]
	}
	for _, p := range m.DB {
		claim(p)
	}
	for _, p := range scriptPaths(m) {
		name := strings.ToLower(filepath.Base(p))
		require(hookName.MatchString(name) && name != "ingame.lua" && name != "cityview.lua" && name != "leaderheadroot.lua" && plainLua(claim(p)), "Expected a standalone text Lua add-in with a unique name in %s", m.Name)
	}
	require(len(seen) > 0 && len(seen) == len(m.Files), "%s has additional assets or unsupported actions. Use numeric database updates or standalone Lua add-ins.", m.Name)
}

// Fast path for constant numeric assignments. Other actions use the isolated database.
var updateSQL = regexp.MustCompile(`(?i)^UPDATE\s+([a-z_][a-z0-9_]*)\s+SET\s+([a-z_][a-z0-9_]*)\s*=\s*(-?[0-9]{1,9}(?:\.[0-9]{1,6})?)\s+WHERE\s+Type\s*=\s*'([a-z_][a-z0-9_]*)'$`)

func sqlChanges(b []byte, m source) []change {
	var result []change
	for _, s := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), ";") {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		v := updateSQL.FindStringSubmatch(s)
		require(v != nil && !strings.EqualFold(v[2], "ID") && !strings.EqualFold(v[2], "Type"), "Unsupported SQL in %s. Use one numeric SET per UPDATE with WHERE Type = '…'.", m.Name)
		result = append(result, change{v[1], v[4], v[2], v[3], m.ID})
	}
	require(len(result) > 0, "Empty SQL in %s", m.Name)
	return result
}
func claimsFor(m source) []string {
	var claims []string
	for _, p := range scriptPaths(m) {
		claims = append(claims, strings.ToLower(filepath.Base(p)))
	}
	if r, ok := recipeFor(m); ok {
		return append(claims, r.Marker)
	}
	if isGold(m) {
		return append(claims, "Eras.ERA_ANCIENT.StartingGold")
	}
	ops, _ := simple(m)
	for _, op := range ops {
		claims = append(claims, op.Table+"."+op.Type+"."+op.Column)
	}
	return claims
}
func checkCombination(ms []source) {
	names := map[string]string{}
	for _, m := range ms {
		for _, k := range claimsFor(m) {
			prev, dup := names[k]
			require(!dup, "Conflict between %s and %s on %s", prev, m.Name, k)
			names[k] = m.Name
		}
	}
}
