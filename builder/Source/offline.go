//go:build !player

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// The trusted profile is derived from the 2023 MPMPM export, not a clean
// Firaxis database. Only matching content can enable a precomputed block.
//
//go:embed offline.zip
var offlineData []byte

type fragment struct {
	Owner, Table string
	On, Off      []byte
	Index, First int
}
type rowSet map[string][]map[string]string

var languageSections = regexp.MustCompile("(?s)<Language_[a-zA-Z_]+>.*?</Language_[a-zA-Z_]+>")

func readRows(m source) rowSet {
	out := rowSet{}
	for _, p := range m.DB {
		if !strings.HasSuffix(strings.ToLower(p), ".xml") {
			continue
		}
		data := m.Files[strings.ToLower(clean(p))]
		if !bytes.Contains(data, []byte("<GameData>")) {
			continue
		}
		var doc struct {
			Tables []struct {
				XMLName xml.Name
				Rows    []struct {
					Attrs  []xml.Attr `xml:",any,attr"`
					Fields []struct {
						XMLName xml.Name
						Value   string `xml:",chardata"`
					} `xml:",any"`
				} `xml:"Row"`
			} `xml:",any"`
		}
		if e := xml.Unmarshal(languageSections.ReplaceAll(data, nil), &doc); e != nil {
			panic(fmt.Errorf("%s in %s: %w", p, m.Name, e))
		}
		for _, t := range doc.Tables {
			for _, r := range t.Rows {
				fields := map[string]string{}
				for _, a := range r.Attrs {
					fields[a.Name.Local] = a.Value
				}
				for _, c := range r.Fields {
					fields[c.XMLName.Local] = c.Value
				}
				out[t.XMLName.Local] = append(out[t.XMLName.Local], fields)
			}
		}
	}
	return out
}

func renderProfile(src []byte, plan []fragment, enabled map[string]rowSet) []byte {
	var result bytes.Buffer
	result.Grow(len(src) + 512*1024)
	assigned := map[string]int{}
	segments := bytes.Split(src, []byte{1})
	require(len(segments)%2 == 1, "Truncated offline profile")
	for i, s := range segments {
		if i%2 == 0 {
			result.Write(s)
			continue
		}
		idx, e := strconv.Atoi(string(s))
		check(e)
		b := plan[idx]
		rows, ok := enabled[b.Owner]
		if !ok {
			result.Write(b.Off)
			continue
		}
		if b.Table == "" {
			result.Write(b.On)
			continue
		}
		require(b.Index < len(rows[b.Table]), "Missing row %d for %s", b.Index, b.Table)
		fields := rows[b.Table][b.Index]
		for j, x := range bytes.Split(b.On, []byte{2}) {
			if j%2 == 0 {
				result.Write(x)
				continue
			}
			if string(x) == "ID" {
				result.WriteString(strconv.Itoa(b.First + assigned[b.Table]))
				assigned[b.Table]++
			} else {
				v, ok := fields[string(x)]
				require(ok, "Missing offline field %s.%s", b.Table, x)
				check(xml.EscapeText(&result, []byte(v)))
			}
		}
	}
	return result.Bytes()
}

func addGold(g, l []byte, m source) ([]byte, []byte) {
	var opts struct {
		Labels []struct {
			Tag  string `xml:"Tag,attr"`
			Text string
		} `xml:"Language_en_US>Row"`
		Rows []struct {
			Data string `xml:",innerxml"`
		} `xml:"GameOptions>Row"`
	}
	check(xml.Unmarshal(m.Files["ultimategoldoptions.xml"], &opts))
	require(len(opts.Labels) == 2 && len(opts.Rows) == 17, "Unexpected Starting Gold schema")
	next := 0
	for _, row := range bytes.Split(section(g, "GameOptions"), []byte("</Row>")) {
		if !bytes.Contains(row, []byte("<Row>")) {
			continue
		}
		id, e := strconv.Atoi(string(section(row, "ID")))
		check(e)
		if id >= next {
			next = id + 1
		}
	}
	var a, b strings.Builder
	for i, r := range opts.Rows {
		fmt.Fprintf(&a, "<Row><ID>%d</ID>%s</Row>\r\n\t", next+i, r.Data)
	}
	for _, r := range opts.Labels {
		fmt.Fprintf(&b, "<Replace Tag=\"%s\"><Text>", r.Tag)
		check(xml.EscapeText(&b, []byte(r.Text)))
		b.WriteString("</Text></Replace>\r\n\t")
	}
	insert := func(src []byte, closing, extra string) []byte {
		require(bytes.Count(src, []byte(closing)) == 1, "Invalid offline section %s", closing)
		return bytes.Replace(src, []byte(closing), []byte(extra+closing), 1)
	}
	return insert(g, "</GameOptions>", a.String()), insert(l, "</Language_en_US>", b.String())
}

func offlineTree(ms []source) (tree, []change) {
	require(len(ms) > 0, "Select mods first.")
	data := new(inputs).readArchive(offlineData)
	var plan []fragment
	check(json.Unmarshal(data["blocks.json"], &plan))
	t := tree{descriptor: pkg(), "UI/InGame.lua": data["InGame.lua"], "UI/CityView.lua": data["CityView.lua"]}
	for _, p := range catalog.Empty {
		t[p] = []byte{}
	}
	enabled := map[string]rowSet{}
	var gold source
	var extra []change
	var more, dynamic []source
	useDB := false
	ms = ordered(ms)
	declaredCore(ms)
	for _, m := range ms {
		if msg := inspectMod(m); msg != "" {
			panic(m.Name + ": " + msg)
		}
		r, ok := recipeFor(m)
		switch {
		case ok:
			require(enabled[r.Owner] == nil, "Duplicate database content in %s", m.Name)
			enabled[r.Owner] = readRows(m)
			if m.Files["cvgamecore_expansion2.dll"] != nil {
				t["UI/LeaderHeadRoot.lua"] = []byte{}
			}
		case isGold(m):
			require(gold.ID == "", "Two mods provide the starting gold menu")
			gold = m
		default:
			dynamic = append(dynamic, m)
			if ops, ok := simple(m); ok {
				extra = append(extra, ops...)
			} else {
				useDB = useDB || len(m.DB) > 0
			}
		}
	}
	if useDB {
		more = dynamic
		extra = nil
	}
	g := renderProfile(data["game"], plan, enabled)
	l := renderProfile(data["text"], plan, enabled)
	if len(extra) > 0 {
		g = patch(g, extra)
	}
	if len(more) > 0 {
		g, l = expand(g, l, more)
	}
	if gold.ID != "" {
		g, l = addGold(g, l, gold)
	}
	verifyXML(g)
	ops := validateExport(ms, g, l)
	return assemble(t, ms, g, l), ops
}
