//go:build !player

package main

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	sql "github.com/ncruces/go-sqlite3"
	_ "github.com/ncruces/go-sqlite3/embed"
	"golang.org/x/text/encoding/charmap"
)

// Build in a private, ephemeral database. Export only modified tables, leaving
// untouched sections of the MPMPM profile byte-for-byte intact.
type element struct {
	XMLName xml.Name
	Attr    []xml.Attr `xml:",any,attr"`
	Text    string     `xml:",chardata"`
	Kids    []element  `xml:",any"`
}

func (x element) attr(k string) string {
	for _, a := range x.Attr {
		if a.Name.Local == k {
			return a.Value
		}
	}
	return ""
}
func ident(s string) string {
	require(idOK.MatchString(s), "Invalid database identifier %q", s)
	return `"` + s + `"`
}
func literal(v string) string {
	require(!strings.ContainsRune(v, 0), "NUL in database value")
	return "'" + strings.ReplaceAll(v, "'", "''") + "'"
}
func value(v string) string {
	if v == "true" {
		return "1"
	}
	if v == "false" {
		return "0"
	}
	return literal(v)
}
func (x element) fields() ([]string, []string) {
	var keys, vals []string
	for _, a := range x.Attr {
		keys = append(keys, ident(a.Name.Local))
		vals = append(vals, value(a.Value))
	}
	for _, c := range x.Kids {
		require(len(c.Kids) == 0, "Unexpected nested field %s", c.XMLName.Local)
		keys = append(keys, ident(c.XMLName.Local))
		v := c.Text
		if c.XMLName.Local != "Text" {
			v = strings.TrimSpace(v)
		}
		vals = append(vals, value(v))
	}
	return keys, vals
}
func (x element) pairs(sep string) string {
	k, v := x.fields()
	require(len(k) > 0, "Missing %s fields", x.XMLName.Local)
	for i := range k {
		k[i] += "=" + v[i]
	}
	return strings.Join(k, sep)
}
func createTable(x element) string {
	var cols []string
	for _, c := range x.Kids {
		require(c.XMLName.Local == "Column", "Unsupported table definition %s", c.XMLName.Local)
		typ := strings.ToLower(c.attr("type"))
		if typ == "" {
			typ = "text"
		}
		require(idOK.MatchString(typ), "Bad column type")
		s := ident(c.attr("name")) + " " + typ
		for _, key := range []string{"primarykey", "autoincrement", "unique", "notnull"} {
			if c.attr(key) == "true" || c.attr(key) == "1" {
				s += map[string]string{"primarykey": " PRIMARY KEY", "autoincrement": " AUTOINCREMENT", "unique": " UNIQUE", "notnull": " NOT NULL"}[key]
			}
		}
		if def := c.attr("default"); def != "" && !strings.EqualFold(def, "null") {
			s += " DEFAULT " + value(def)
		}
		cols = append(cols, s)
	}
	return "CREATE TABLE " + ident(x.attr("name")) + "(" + strings.Join(cols, ",") + ")"
}

type storeDB struct {
	db    *sql.Conn
	dirty map[string]bool
	used  map[string]string
}

func lang(n string) bool { return strings.HasPrefix(strings.ToLower(n), "language_") }
func (d *storeDB) exec(q string) {
	require(!strings.ContainsRune(q, 0), "NUL in SQL")
	if err := d.db.Exec(q); err != nil {
		panic(fmt.Errorf("%w near %.95s", err, q))
	}
}
func (d *storeDB) apply(x element, base bool) {
	name := x.XMLName.Local
	if name == "Table" {
		d.exec(createTable(x))
		d.used[strings.ToLower(x.attr("name"))] = x.attr("name")
		return
	}
	key := strings.ToLower(name)
	if _, known := d.used[key]; !known {
		if lang(name) {
			d.exec("CREATE TABLE " + ident(name) + "(Tag TEXT PRIMARY KEY, Text TEXT, Gender TEXT, Plurality TEXT)")
			d.used[key] = name
		} else if base {
			return
		}
	}
	t := ident(name)
	var q strings.Builder
	for _, op := range x.Kids {
		switch op.XMLName.Local {
		case "Row", "Replace":
			if base && lang(name) {
				// MPMPM wraps imported text in indented lines. Re-encoding
				// those tabs as character references makes them visible in
				// Civ V. Remove just that wrapper, never user-authored spaces.
				for i, field := range op.Kids {
					if field.XMLName.Local == "Text" {
						if v, ok := strings.CutPrefix(field.Text, "\n\t\t\t\t"); ok {
							if v, ok = strings.CutSuffix(v, "\n\t\t\t"); ok {
								op.Kids[i].Text = v
							}
						}
					}
				}
			}
			keys, vals := op.fields()
			verb := "INSERT"
			if op.XMLName.Local == "Replace" || lang(name) {
				verb = "INSERT OR REPLACE"
			}
			fmt.Fprintf(&q, "%s INTO %s (%s) VALUES(%s);", verb, t, strings.Join(keys, ","), strings.Join(vals, ","))
		case "Update":
			where, set := "", ""
			var match, change element
			for _, sub := range op.Kids {
				switch sub.XMLName.Local {
				case "Where":
					match = sub
					where = " WHERE " + sub.pairs(" AND ")
				case "Set":
					change = sub
					set = sub.pairs(",")
				default:
					panic("Unknown Update operation " + sub.XMLName.Local)
				}
			}
			require(set != "", "Empty update on %s", name)
			fmt.Fprintf(&q, "UPDATE %s SET %s%s;", t, set, where)
			if lang(name) && match.attr("Tag") != "" {
				keys, vals := change.fields()
				fmt.Fprintf(&q, "INSERT OR IGNORE INTO %s(Tag,%s) VALUES(%s,%s);", t, strings.Join(keys, ","), literal(match.attr("Tag")), strings.Join(vals, ","))
			}
		case "Delete":
			if base {
				continue
			}
			fmt.Fprintf(&q, "DELETE FROM %s WHERE %s;", t, op.pairs(" AND "))
		default:
			panic("Unsupported GameData operation " + op.XMLName.Local + " in " + name)
		}
		if q.Len() > 256*1024 {
			d.exec(q.String())
			q.Reset()
		}
	}
	if q.Len() > 0 {
		d.exec(q.String())
	}
}

var entity = regexp.MustCompile(`&amp;(amp|lt|gt|quot|apos|#[0-9]+|#x[0-9a-fA-F]+);`)

func (d *storeDB) load(raw []byte, base bool) {
	if !utf8.Valid(raw) {
		var e error
		raw, e = charmap.Windows1252.NewDecoder().Bytes(raw)
		check(e)
	}
	if bytes.Contains(raw, []byte("&")) {
		raw = bytes.ReplaceAll(raw, []byte("&"), []byte("&amp;"))
		raw = entity.ReplaceAll(raw, []byte("&$1;"))

	}
	dec := xml.NewDecoder(bytes.NewReader(raw))
	root := false
	for {
		tok, e := dec.Token()
		if e == io.EOF {
			break
		}
		check(e)
		switch s := tok.(type) {
		case xml.Directive:
			panic("Unsupported XML directive")
		case xml.StartElement:
			if !root {
				require(s.Name.Local == "GameData", "Expected GameData")
				root = true
				continue
			}
			var x element
			check(dec.DecodeElement(&x, &s))
			d.apply(x, base)
		}
	}
	require(root, "No GameData")
}
func (d *storeDB) allow(op sql.AuthorizerActionCode, a, b, db, internal string) sql.AuthorizerReturnCode {
	switch op {
	case sql.AUTH_CREATE_TABLE, sql.AUTH_INSERT, sql.AUTH_DELETE, sql.AUTH_UPDATE:
		if !strings.HasPrefix(strings.ToLower(a), "sqlite_") {
			d.dirty[strings.ToLower(a)] = true
		}
	case sql.AUTH_ALTER_TABLE:
		d.dirty[strings.ToLower(b)] = true
	case sql.AUTH_READ, sql.AUTH_SELECT, sql.AUTH_CREATE_INDEX, sql.AUTH_REINDEX:
	case sql.AUTH_FUNCTION:
		switch strings.ToLower(b) {
		case "load_extension", "readfile", "writefile", "eval", "random", "randomblob", "datetime", "julianday", "time", "date", "strftime", "current_timestamp", "current_date", "current_time", "unixepoch":
			return sql.AUTH_DENY
		}
	default:
		return sql.AUTH_DENY
	}
	return sql.AUTH_OK
}
func (d *storeDB) query(q string, fn func(*sql.Stmt)) {
	s, _, e := d.db.Prepare(q)
	check(e)
	defer s.Close()
	for s.Step() {
		fn(s)
	}
	check(s.Err())
}
func esc(s string) string {
	var b strings.Builder
	check(xml.EscapeText(&b, []byte(s)))
	return b.String()
}
func (d *storeDB) dump(name string) []byte {
	var out strings.Builder
	var cols, types []string
	if !lang(name) {
		fmt.Fprintf(&out, "<Table name=\"%s\">\r\n", name)
	}
	d.query("PRAGMA table_info("+ident(name)+")", func(s *sql.Stmt) {
		k, typ := s.ColumnText(1), strings.ToLower(s.ColumnText(2))
		ident(k)
		if typ == "" {
			typ = "text"
		}
		ident(typ)
		cols = append(cols, k)
		types = append(types, typ)
		if lang(name) {
			return
		}
		fmt.Fprintf(&out, "\t\t<Column name=\"%s\" type=\"%s\"", k, typ)
		if s.ColumnInt(5) > 0 {
			out.WriteString(` primarykey="true"`)
			if k == "ID" && typ == "integer" {
				out.WriteString(` autoincrement="true"`)
			}
		}
		if k == "Type" && len(cols) > 1 && cols[0] == "ID" {
			out.WriteString(` unique="true"`)
		}
		if s.ColumnInt(3) > 0 {
			out.WriteString(` notnull="true"`)
		}
		if s.ColumnType(4) != sql.NULL {
			v := s.ColumnText(4)
			if len(v) > 1 && v[0] == '\'' {
				v = strings.ReplaceAll(v[1:len(v)-1], "''", "'")
			}
			fmt.Fprintf(&out, " default=\"%s\"", esc(v))
		}
		out.WriteString(" />\r\n")
	})
	require(len(cols) > 0, "Missing table %s", name)
	if !lang(name) {
		out.WriteString("\t</Table>\r\n\t")
	}
	out.WriteString("<" + name + ">\r\n")
	if !lang(name) {
		out.WriteString("\t\t<Delete />\r\n")
	}
	d.query("SELECT * FROM "+ident(name)+" ORDER BY rowid", func(s *sql.Stmt) {
		tag := "Row"
		first := 0
		if lang(name) {
			require(cols[0] == "Tag", "Unexpected language schema")
			tag = "Replace"
			first = 1
			fmt.Fprintf(&out, "\t\t<Replace Tag=\"%s\">", esc(s.ColumnText(0)))
		} else {
			out.WriteString("\t\t<Row>")
		}
		for i := first; i < len(cols); i++ {
			if s.ColumnType(i) == sql.NULL {
				continue
			}
			v := s.ColumnText(i)
			if types[i] == "boolean" || types[i] == "bool" {
				if v == "1" {
					v = "true"
				} else if v == "0" {
					v = "false"
				}
			}
			out.WriteString("<" + cols[i] + ">" + esc(v) + "</" + cols[i] + ">")
		}
		out.WriteString("</" + tag + ">\r\n")
		require(out.Len() < 32<<20, "Table too large")
	})
	out.WriteString("\t</" + name + ">")
	return []byte(out.String())
}
func (d *storeDB) export(src []byte, language bool) []byte {
	var edits []edit
	var add strings.Builder
	for _, key := range sortedKeys(d.dirty) {
		if lang(key) != language {
			continue
		}
		name := d.used[key]
		require(name != "", "No output table %s", key)
		start := bytes.Index(src, []byte("<"+name+">"))
		// A missing locale table can roll back the entire Civ V text file.
		// Only publish locales present in the target database profile, even
		// if the mod has supplied extra translations in the staging database.
		if language && start < 0 {
			continue
		}
		table := string(d.dump(name))
		if start < 0 {
			add.WriteString("\t" + table + "\r\n")
			continue
		}
		endTag := []byte("</" + name + ">")
		end := bytes.Index(src[start:], endTag)
		require(end > 0, "Missing close for %s", name)
		end += start + len(endTag)
		if !language {
			start = bytes.LastIndex(src[:start], []byte(`<Table name="`+name+`">`))
			require(start >= 0, "Missing schema for %s", name)
		}
		edits = append(edits, edit{start, end, table})
	}
	sort.Slice(edits, func(i, j int) bool { return edits[i].from < edits[j].from })
	var out bytes.Buffer
	pos := 0
	for _, e := range edits {
		require(e.from >= pos, "Overlapping tables")
		out.Write(src[pos:e.from])
		out.WriteString(e.value)
		pos = e.to
	}
	end := bytes.LastIndex(src, []byte("</GameData>"))
	require(end >= pos, "Missing GameData close")
	out.Write(src[pos:end])
	out.WriteString(add.String())
	out.Write(src[end:])
	require(out.Len() <= 32<<20, "Generated XML is too large")
	return out.Bytes()
}
func sortedKeys(m map[string]bool) []string {
	var keys []string
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
func expand(g, l []byte, more []source) ([]byte, []byte) {
	hasDB := false
	for _, m := range more {
		hasDB = hasDB || len(m.DB) > 0
	}
	if !hasDB {
		return g, l
	}
	db, e := sql.Open(":memory:")
	check(e)
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	db.SetInterrupt(ctx)
	d := storeDB{db, map[string]bool{}, map[string]string{}}
	d.exec("PRAGMA temp_store=MEMORY; PRAGMA trusted_schema=OFF; PRAGMA max_page_count=32768; BEGIN")
	d.load(g, true)
	d.load(l, true)
	check(db.SetAuthorizer(d.allow))
	for _, m := range more {
		for _, path := range m.DB {
			func() {
				defer badFile(m, path)
				raw := m.Files[strings.ToLower(clean(path))]
				if strings.HasSuffix(strings.ToLower(path), ".sql") {
					d.exec(strings.TrimPrefix(string(raw), "\ufeff"))
				} else {
					d.load(raw, false)
				}
			}()
		}
	}
	check(db.SetAuthorizer(nil))
	d.query("SELECT name FROM sqlite_schema WHERE type='table' AND name NOT LIKE 'sqlite_%'", func(s *sql.Stmt) { n := s.ColumnText(0); d.used[strings.ToLower(n)] = n })
	return d.export(g, false), d.export(l, true)
}
