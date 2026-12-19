//go:build !player

package main

import (
	"bytes"
	"crypto/md5"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"hash/adler32"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

//go:embed capture.lua
var capture string

func rootDocs() string { return filepath.Join(docs(), "My Games", "Sid Meier's Civilization 5") }

type job struct{ Key, Nonce, Folder, Name, Manifest string }

func setupMod(ms []source, n string) (string, tree) {
	id := fmt.Sprintf("%s-%s-4%s-a%s-%s", n[:8], n[8:12], n[13:16], n[17:20], n[20:32])
	name := "Civ5 Export " + n[:8]
	t := tree{"Capture.lua": []byte(strings.NewReplacer("@NONCE@", n, "@ID@", id).Replace(capture))}
	var actions strings.Builder
	for i, m := range ms {
		for j, p := range m.DB {
			k := strings.ToLower(clean(p))
			ext := filepath.Ext(k)
			require((ext == ".sql" || ext == ".xml") && len(m.Files[k]) > 0, "Invalid update %s", p)
			file := fmt.Sprintf("C5_%03d_%03d%s", i, j, ext)
			t[file] = m.Files[k]
			fmt.Fprintf(&actions, "<UpdateDatabase>%s</UpdateDatabase>\n", file)
		}
	}
	var meta strings.Builder
	fmt.Fprintf(&meta, `<?xml version="1.0" encoding="utf-8"?>
<Mod id="%s" version="1"><Properties><Name>%s</Name><Description>Temporary database export for %d mods. Enable this alone.</Description><Authors>Ultimate Civ5 Builder</Authors><Teaser>Private build</Teaser><AffectsSavedGames>1</AffectsSavedGames><SupportsSinglePlayer>1</SupportsSinglePlayer><SupportsMultiplayer>0</SupportsMultiplayer></Properties><Dependencies/><References/><Blocks/><Files>
`, id, name, len(ms))
	for _, p := range names(t) {
		fmt.Fprintf(&meta, "<File md5=\"%X\" import=\"0\">%s</File>\n", md5.Sum(t[p]), p)
	}
	fmt.Fprintf(&meta, `</Files><Actions><OnModActivated>%s</OnModActivated></Actions>
<EntryPoints><EntryPoint type="InGameUIAddin" file="Capture.lua"><Name>Database export</Name><Description>Capture to Lua.log</Description></EntryPoint></EntryPoints></Mod>`, actions.String())
	t[name+" (v 1).modinfo"] = []byte(meta.String())
	return name, t
}
func prepare(ms []source, key string) *job {
	root := rootDocs()
	require(loggingOn(), "Could not enable export logging in config.ini")
	folder := filepath.Join(root, "MODS")
	directory(folder)
	var b [16]byte
	_, e := rand.Read(b[:])
	check(e)
	n := hex.EncodeToString(b[:])
	name, t := setupMod(ms, n)
	dest := filepath.Join(folder, name+" (v 1)")
	temp, e := os.MkdirTemp(root, ".export-")
	check(e)
	defer os.RemoveAll(temp)
	for k, v := range t {
		save(filepath.Join(temp, k), v)
	}
	require(digest(readTree(temp)) == digest(t), "Export mod verification failed")
	shift(temp, dest)
	return &job{key, n, dest, name, digest(t)}
}
func (j *job) cleanup() {
	if j == nil || !exists(j.Folder) {
		return
	}
	require(!playing(), "Close Civ V before clearing the export mod.")
	require(digest(readTree(j.Folder)) == j.Manifest, "Export mod changed. Keep it for manual inspection at %s", j.Folder)
	for k := range readTree(j.Folder) {
		check(os.Remove(filepath.Join(j.Folder, k)))
	}
	check(os.Remove(j.Folder))
}
func decodeLog(log []byte, n string) ([]byte, []byte) {
	prefix := []byte("C5R3|" + n + "|")
	var data [2][]byte
	phase, count := 0, 0
	for len(log) > 0 {
		line, rest, _ := bytes.Cut(log, []byte("\n"))
		log = rest
		_, body, ok := bytes.Cut(line, prefix)
		if !ok {
			continue
		}
		parts := strings.Split(strings.TrimSpace(string(body)), "|")
		if parts[0] == "ERROR" {
			panic("Civ V reported " + string(body))
		}
		if phase == 2 && parts[0] == "DONE" {
			phase++
			continue
		}
		require(phase < 2, "Duplicate export. Start a single game only.")
		tag := []string{"G", "T"}[phase]
		if parts[0] == tag+"END" {
			sum := adler32.Checksum(data[phase])
			require(count > 0 && string(bytes.TrimSpace(body)) == fmt.Sprintf("%sEND|%d|%d|%d|", tag, count, sum&65535, sum>>16), "Incomplete or corrupt %s export", tag)
			phase++
			count = 0
			continue
		}
		count++
		require(len(parts) == 4 && parts[0] == tag && parts[1] == strconv.Itoa(count) && parts[3] == "" && len(parts[2]) <= 600, "Missing or damaged export chunk %d", count)
		b, e := hex.DecodeString(parts[2])
		check(e)
		data[phase] = append(data[phase], b...)
	}
	require(phase == 3, "No complete export for this selection. Start a new game with only the named export mod, wait for completion and exit Civ V. Check Logs/Lua.log if this persists.")
	return data[0], data[1]
}
func gameFiles(game string) tree {
	t := tree{descriptor: pkg()}
	for _, sub := range []string{"", "DLC/DLC_01", "DLC/DLC_02", "DLC/DLC_03", "DLC/DLC_04", "DLC/DLC_05", "DLC/DLC_06", "DLC/DLC_07", "DLC/DLC_Deluxe", "DLC/Expansion", "DLC/Expansion2"} {
		path := filepath.Join(game, "Assets", sub, "Gameplay")
		if !exists(path) && sub != "" && sub != "DLC/Expansion2" {
			continue
		}
		check(filepath.WalkDir(path, func(p string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.IsDir() {
				expectDir(p)
				return nil
			}
			if strings.EqualFold(filepath.Ext(p), ".xml") {
				t["Override/"+d.Name()] = []byte{}
			}
			return nil
		}))
	}
	require(len(t) > 1, "No game XML files found")
	for _, sub := range []string{"InGame.lua", "CityView/CityView.lua", "LeaderHead/LeaderHeadRoot.lua"} {
		p := filepath.Join(game, "Assets/DLC/Expansion2/UI/InGame", sub)
		extra := filepath.Join(game, "Assets/DLC/UI_bc1", sub)
		if sub != "InGame.lua" && exists(extra) {
			p = extra
		}
		t["UI/"+filepath.Base(sub)] = get(p, 8<<20)
	}
	return t
}
func audioFile(root, sections string) []byte {
	s := "<?xml version=\"1.0\" encoding=\"utf-8\"?> \n<!-- generated by MP Modpacks Maker (Gedemon) -->\n<" + root + "> \n\n"
	for _, p := range strings.Fields(sections) {
		s += "\t<" + p + ">\n\t</" + p + ">\n"
	}
	return []byte(strings.ReplaceAll(s+"</"+root+"> \n\n", "\n", "\r\n"))
}

const textXML = "Override/CIV5Units_Mongol.xml"

func assemble(t tree, mods []source, g, l []byte) tree {
	t[masterXML] = g
	t[textXML] = l
	t["Override/Audio2DScriptsExpansion1.xml"] = audioFile("Script2DFile", "Script2DSounds")
	t["Override/AudioDefinesExpansion1.xml"] = audioFile("AudioDefinesFile", "SoundDatas")
	t["Override/Civ5_Dialog_Adolphus.xml"] = audioFile("GameData", "Audio_3DSounds Audio_SoundScapeElementScripts Audio_SoundScapeElements Audio_SoundScapes")
	var hooks strings.Builder
	for _, m := range mods {
		require(strings.TrimSpace(m.Name) != "" && !strings.ContainsAny(m.Name, "/\\:*?\"<>|") && len(m.Name) < 125, "Unsuitable mod folder name %s", m.Name)
		stem := fmt.Sprintf("%s (v %d)", m.Name, m.Version)
		pre := "Mods/" + stem + "/"
		require(t[pre+stem+".modinfo"] == nil, "Duplicate folder %s", stem)
		t[pre+stem+".modinfo"] = m.Meta
		var meta manifest
		check(xml.Unmarshal(m.Meta, &meta))
		core := gameDLL(m)
		for _, p := range meta.Files {
			p = clean(p)
			b := m.Files[strings.ToLower(p)]
			k := pre + p
			if strings.HasSuffix(strings.ToLower(p), ".pdb") {
				continue
			}
			if strings.EqualFold(p, core) {
				require(t[coreName] == nil, "Competing game DLLs")
				k = coreName
			}
			require(t[k] == nil, "Duplicate output %s", k)
			if p == "XML/Gameplay/CIV5GameOptions.xml" {
				k = strings.TrimSuffix(k, ".xml") + "_RENAMED.xml"
			}
			if q := "UI/" + filepath.Base(p); t[q] != nil || q == "UI/LeaderHeadRoot.lua" {
				t[q] = b
			}
			t[k] = b
		}
		var ui struct {
			Entries []struct {
				Kind string `xml:"type,attr"`
				Path string `xml:"file,attr"`
			} `xml:"EntryPoints>EntryPoint"`
		}
		check(xml.Unmarshal(m.Meta, &ui))
		for _, h := range ui.Entries {
			require(h.Kind == "InGameUIAddin", "Unsupported hook")
			name := filepath.Base(clean(h.Path))
			fmt.Fprintf(&hooks, "ContextPtr:LoadNewContext(\"%s\")\r\n", strings.TrimSuffix(name, filepath.Ext(name)))
		}
	}
	t["UI/InGame.lua"] = append(t["UI/InGame.lua"], hooks.String()...)
	return t
}

// Check mod contributions in either a live export or an offline build.
func validateExport(ms []source, g, l []byte) []change {
	require(bytes.Count(g, []byte("<Name>MPMP_MAKER_DLL</Name>")) == 1 && bytes.Contains(g, []byte("<Units>")) && bytes.Contains(l, []byte("<Replace Tag=")), "Missing gameplay or localisation data")
	active := map[string]bool{}
	var ops []change
	gold := false
	for _, m := range ms {
		if r, ok := recipeFor(m); ok {
			active[r.Owner] = true
			continue
		}
		if isGold(m) {
			gold = true
			continue
		}
		if simpleOps, ok := simple(m); ok {
			ops = append(ops, simpleOps...)
		}
	}
	validateGold(gold, g, l)
	for _, r := range catalog.Recipes {
		present := bytes.Contains(g, []byte("<Type>"+r.Marker+"</Type>"))
		require(!active[r.Owner] || present, "Export disagrees with selected content for %s. Check active DLC.", r.Marker)
	}
	seen := map[string]bool{}
	for _, op := range ops {
		k := op.Table + "." + op.Type + "." + op.Column
		require(!seen[k], "Conflicting changes to %s", k)
		seen[k] = true
		part := section(g, op.Table)
		row := lookupRow(part, op.Type)
		v := string(section(row, op.Column))
		got, err := strconv.ParseFloat(v, 64)
		want, e := strconv.ParseFloat(op.Value, 64)
		require(err == nil && e == nil && got == want, "Expected %s to be %s, got %s", k, op.Value, v)
	}
	return ops
}
func section(b []byte, name string) []byte {
	_, tail, ok := bytes.Cut(b, []byte("<"+name+">"))
	require(ok, "Missing %s in live export", name)
	v, _, ok := bytes.Cut(tail, []byte("</"+name+">"))
	require(ok, "Unclosed %s", name)
	return v
}
func lookupRow(b []byte, typ string) []byte {
	for _, r := range bytes.Split(b, []byte("</Row>")) {
		if bytes.Contains(r, []byte("<Type>"+typ+"</Type>")) {
			return r
		}
	}
	panic("Missing row " + typ)
}

// Game files can change while the panel is open. Include the relevant setup
// in the export key, without retaining any configuration text.
func gameSignature(game string) string {
	data := tree{}
	for _, p := range []string{"CivilizationV.exe", "CivilizationV_DX11.exe", "CivilizationV_Tablet.exe", "Assets/DLC/Expansion/CvGameCore_Expansion1.dll", "Assets/DLC/Expansion2/CvGameCore_Expansion2.dll"} {
		if f := filepath.Join(game, p); exists(f) {
			data[p] = []byte(hash(get(f, 128<<20)))
		}
	}
	root := filepath.Join(game, "Assets/DLC")
	folders, e := os.ReadDir(root)
	check(e)
	for _, folder := range folders {
		if !folder.IsDir() {
			continue
		}
		files, e := os.ReadDir(filepath.Join(root, folder.Name()))
		check(e)
		for _, f := range files {
			if strings.EqualFold(filepath.Ext(f.Name()), ".Civ5Pkg") {
				p := filepath.Join(folder.Name(), f.Name())
				data[p] = get(filepath.Join(root, p), 4<<20)
			}
		}
	}
	cfg := get(filepath.Join(rootDocs(), "config.ini"), 4<<20)
	lines := regexp.MustCompile(`(?mi)^[ \t]*(?:Language|AudioLanguage)[ \t]*=[^\r\n]*`).FindAll(cfg, -1)
	data["settings"] = bytes.Join(lines, []byte("\n"))
	return digest(data)
}
