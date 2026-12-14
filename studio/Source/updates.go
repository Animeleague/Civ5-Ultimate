//go:build !player

package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type change struct{ Table, Type, Column, Value, Mod string }

var idOK = regexp.MustCompile("^[a-zA-Z_][a-zA-Z0-9_]*$")
var number = regexp.MustCompile("^-?[0-9]{1,9}([.][0-9]{1,6})?$")

func changes(m source) []change {
	checkInputs(m)
	var stackNames []string
	seenRoot := false
	md := xml.NewDecoder(bytes.NewReader(m.Meta))
	for {
		t, e := md.Token()
		if e == io.EOF {
			break
		}
		check(e)
		if _, ok := t.(xml.EndElement); ok {
			stackNames = stackNames[:len(stackNames)-1]
		}
		if a, ok := t.(xml.StartElement); ok {
			stackNames = append(stackNames, a.Name.Local)
			path := strings.Join(stackNames, "/")
			if strings.HasPrefix(path, "Mod/Actions/") {
				require(path == "Mod/Actions/OnModActivated" || path == "Mod/Actions/OnModActivated/UpdateDatabase", "Unsupported mod action %s", a.Name.Local)
			}
			switch a.Name.Local {
			case "Mod":
				require(!seenRoot, "Mod dependencies or exclusions require a resolved pack: %s", m.Name)
				seenRoot = true
			case "Properties", "Files", "Actions", "OnModActivated", "UpdateDatabase", "Dependencies", "Blocks", "References", "EntryPoints":
			case "File":
				for _, att := range a.Attr {
					if att.Name.Local == "import" {
						require(att.Value == "0", "Imported VFS assets unsupported for %s", m.Name)
					}
				}
			case "Reference", "Dependency", "Block", "Dlc", "SetDllPath", "ModReference", "ModDependency", "ModBlock":
				panic(fmt.Errorf("Unsupported dependency, DLL or entry point in %s", m.Name))
			}
		}
	}
	var out []change
	for _, path := range m.DB {
		key := strings.ToLower(clean(path))
		b := m.Files[key]
		if strings.HasSuffix(key, ".sql") {
			out = append(out, sqlChanges(b, m)...)
			continue
		}
		require(strings.HasSuffix(key, ".xml"), "Unsupported database file %s in %s", path, m.Name)
		before := len(out)
		d := xml.NewDecoder(bytes.NewReader(b))
		var stack []string
		root := false
		var typ string
		var set []xml.Attr
		for {
			tk, e := d.Token()
			if e == io.EOF {
				break
			}
			check(e)
			switch v := tk.(type) {
			case xml.StartElement:
				stack = append(stack, v.Name.Local)
				switch len(stack) {
				case 1:
					require(!root && v.Name.Local == "GameData", "Expected one GameData root")
					root = true
				case 2:
					require(idOK.MatchString(v.Name.Local), "Invalid table")
				case 3:
					require(v.Name.Local == "Update", "Only Update supported in %s, found %s", m.Name, v.Name.Local)
					typ = ""
					set = nil
				case 4:
					if v.Name.Local == "Where" {
						require(typ == "" && len(v.Attr) == 1 && v.Attr[0].Name.Local == "Type" && idOK.MatchString(v.Attr[0].Value), "Expected one Type selector in %s", path)
						typ = v.Attr[0].Value
					} else {
						require(v.Name.Local == "Set" && len(v.Attr) > 0 && len(set) == 0, "Unsupported action in %s", path)
						set = append(set, v.Attr...)
					}
				default:
					panic(fmt.Errorf("Unsupported nested update in %s", path))
				}
			case xml.EndElement:
				if len(stack) == 3 {
					require(typ != "" && len(set) > 0, "Incomplete update in %s", path)
					for _, a := range set {
						col := a.Name.Local
						require(idOK.MatchString(col) && col != "Type" && col != "ID" && number.MatchString(a.Value), "Expected a numeric gameplay value for %s", col)
						out = append(out, change{stack[1], typ, col, a.Value, m.ID})
					}
				}
				stack = stack[:len(stack)-1]
			case xml.Directive:
				panic(fmt.Errorf("XML directives unsupported"))
			case xml.CharData:
				require(strings.TrimSpace(strings.TrimPrefix(string(v), "\ufeff")) == "", "Unexpected XML text in %s", path)
			}
		}
		require(len(out) > before, "No numeric updates in %s", path)
	}
	return out
}

type edit struct {
	from, to int
	value    string
}

// Patch only the selected row values, keeping original IDs, text, whitespace and order.
func patch(src []byte, ops []change) []byte {
	groups := map[string][]change{}
	wanted := map[string]bool{}
	for _, op := range ops {
		groups[op.Table+"/"+op.Type] = append(groups[op.Table+"/"+op.Type], op)
		wanted[op.Table] = true
	}
	d := xml.NewDecoder(bytes.NewReader(src))
	var stack []string
	var fields map[string]edit
	var typ string
	var start int
	var txt strings.Builder
	var edits []edit
	matched := map[string]bool{}
	for {
		off := int(d.InputOffset())
		tok, e := d.Token()
		if e == io.EOF {
			break
		}
		check(e)
		switch t := tok.(type) {
		case xml.StartElement:
			stack = append(stack, t.Name.Local)
			if len(stack) == 3 && stack[0] == "GameData" && wanted[stack[1]] && stack[2] == "Row" {
				fields = map[string]edit{}
				typ = ""
			}
			if fields != nil && len(stack) == 4 {
				start = int(d.InputOffset())
				txt.Reset()
			}
		case xml.CharData:
			if fields != nil && len(stack) == 4 {
				txt.Write(t)
			}
		case xml.EndElement:
			if fields != nil && len(stack) == 4 {
				v := strings.TrimSpace(txt.String())
				if t.Name.Local == "Type" {
					typ = v
				}
				fields[t.Name.Local] = edit{start, off, v}
			}
			if fields != nil && len(stack) == 3 {
				key := stack[1] + "/" + typ
				if ops := groups[key]; len(ops) > 0 {
					require(!matched[key], "Ambiguous row %s", key)
					matched[key] = true
					extra := ""
					for _, op := range ops {
						if pos, ok := fields[op.Column]; ok {
							require(pos.to > pos.from && number.MatchString(pos.value), "Cannot safely patch %s.%s", key, op.Column)
							edits = append(edits, edit{pos.from, pos.to, op.Value})
						} else {
							require(op.Table == "Eras" && slicesOfEraFields[op.Column], "Missing column %s.%s", key, op.Column)
							extra += "<" + op.Column + ">" + op.Value + "</" + op.Column + ">"
						}
					}
					if extra != "" {
						edits = append(edits, edit{off, off, extra})
					}
				}
				fields = nil
			}
			stack = stack[:len(stack)-1]
		}
	}
	for key := range groups {
		require(matched[key], "Missing gameplay row %s", key)
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].from < edits[j].from })
	var dst bytes.Buffer
	pos := 0
	for _, e := range edits {
		require(e.from >= pos, "Overlapping modifications")
		dst.Write(src[pos:e.from])
		dst.WriteString(e.value)
		pos = e.to
	}
	dst.Write(src[pos:])
	verifyXML(dst.Bytes())
	return dst.Bytes()
}

var slicesOfEraFields = map[string]bool{"StartingDefenseUnits": true, "StartingExploreUnits": true, "StartingWorkerUnits": true, "StartingGold": true, "StartingCulture": true}

func buildPack(x *inputs, game string) ([]byte, []change) {
	var base tree
	if x.base != nil {
		base = unpack(x.base, original)
	}
	used := map[string]bool{}
	var ops []change
	for _, m := range x.mods {
		if base != nil && compareSource(m, base) {
			fmt.Println("Verified against original pack:", m.Name)
			continue
		}
		for _, op := range changes(m) {
			key := op.Table + "." + op.Type + "." + op.Column
			require(!used[key], "Conflicting updates to %s", key)
			used[key] = true
			ops = append(ops, op)
		}
	}
	if base != nil {
		if len(ops) == 0 {
			return x.base, nil
		}
		base[masterXML] = patch(base[masterXML], ops)
		return makezip(base), ops
	}
	require(len(ops) > 0, "No supported source mods")
	files := tree{descriptor: pkg()}
	group := map[string][]change{}
	for _, op := range ops {
		switch op.Table {
		case "Eras", "Worlds", "GameSpeeds", "HandicapInfos":
		default:
			panic(fmt.Errorf("Standalone %s updates need a compiled base. No files published.", op.Table))
		}
		group[op.Table] = append(group[op.Table], op)
	}
	game = locate(game)
	for table, updates := range group {
		name := "CIV5" + table + ".xml"
		p := filepath.Join(filepath.Dir(eraFile(game)), name)
		b := get(p, 8<<20)
		files["Override/"+name] = patch(b, updates)
	}
	return makezip(files), ops
}
