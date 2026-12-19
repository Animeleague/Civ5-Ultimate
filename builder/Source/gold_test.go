//go:build !player

package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const goldID = "40aa1e1a-0b05-4e70-a329-db15afc0219c"

func testSources() string {
	if dir := os.Getenv("CIV5_MODS"); dir != "" {
		return dir
	}
	return "../Recommended/Civ5 Ultimate"
}
func goldSource(t *testing.T) source {
	t.Helper()
	x := scan("../Recommended/Civ5 Ultimate/Ultimate - Starting Gold (v 2)")
	m := x.mods[0]
	require(len(x.mods) == 1 && inspectMod(m) == "" && isGold(m), "Expected a compatible Starting Gold module")
	return m
}

func TestGoldModule(t *testing.T) {
	m := goldSource(t)
	_, h := setupMod([]source{m}, "55555555555555555555555555555555")
	var parsed inputs
	parsed.parse(h)
	require(len(parsed.mods) == 1 && len(parsed.mods[0].DB) == 1 && bytes.Equal(h["C5_000_000.xml"], m.Files["ultimategoldoptions.xml"]), "Missing option in export")
	require(!bytes.Contains(h["Capture.lua"], []byte("ChangeGold")) && len(h) == 3, "Gameplay ran in export helper")
	m.Files["ultimatestartinggold.lua"] = []byte("changed")
	require(!isGold(m), "Modified script received special menu handling")
}

// Regression against an external legacy fixture.
func TestStartingGoldPreview(t *testing.T) {
	ref := os.Getenv("CIV5_REFERENCE")
	if ref == "" || os.Getenv("CIV5_MODS") == "" {
		t.Skip("Set CIV5_REFERENCE")
	}
	base := unpack(get(ref, 96<<20), original)
	orig := scan(testSources())
	require(len(orig.mods) == 9, "Expected nine sources")
	m := goldSource(t)
	var options struct {
		Rows []struct {
			Tag  string `xml:"Tag,attr"`
			Text string `xml:"Text"`
		} `xml:"Language_en_US>Row"`
		Option []struct {
			Data string `xml:",innerxml"`
		} `xml:"GameOptions>Row"`
	}
	check(xml.Unmarshal(m.Files["ultimategoldoptions.xml"], &options))
	require(len(options.Rows) == 2, "Expected two labels")
	g, l := base[masterXML], base[textXML]
	var eight []source
	for _, v := range orig.mods {
		if known(v) {
			eight = append(eight, v)
		}
	}
	require(len(eight) == 8, "Unexpected baseline")
	validateExport(eight, g, l)
	tab := section(g, "GameOptions")
	require(bytes.Count(tab, []byte("<Row>")) == 35 && !bytes.Contains(tab, []byte("<ID>35</ID>")), "Unexpected game options")
	put := func(src []byte, closing, data string) []byte {
		require(bytes.Count(src, []byte(closing)) == 1, "Expected one %s", closing)
		return bytes.Replace(src, []byte(closing), []byte(data+closing), 1)
	}
	require(len(options.Option) == 17, "Wrong gold flag count")
	for i, opt := range options.Option {
		g = put(g, "</GameOptions>", fmt.Sprintf("<Row><ID>%d</ID>%s</Row>\r\n\t", 35+i, opt.Data))
	}
	for _, r := range options.Rows {
		l = put(l, "</Language_en_US>", fmt.Sprintf("<Replace Tag=\"%s\"><Text>%s</Text></Replace>\r\n\t", r.Tag, r.Text))
	}
	validateExport(orig.mods, g, l)
	mustFail(t, func() { validateExport(eight, g, l) })
	mustFail(t, func() { validateExport(orig.mods, g, base[textXML]) })
	mustFail(t, func() { validateExport(orig.mods, base[masterXML], l) })
	mustFail(t, func() {
		validateExport(orig.mods, bytes.Replace(g, []byte("<ID>35</ID>\n      <Type>"+goldOption), []byte("<ID>35</ID><Type>WRONG"), 1), l)
	})
	modified := bytes.Replace(g, []byte("<SupportsMultiplayer>true</SupportsMultiplayer>\n    </Row>"), []byte("<SupportsMultiplayer>false</SupportsMultiplayer>\n    </Row>"), 1)
	mustFail(t, func() { validateExport(orig.mods, modified, l) })
	tmp := assemble(tree{"UI/InGame.lua": bytes.Clone(base["UI/InGame.lua"])}, []source{m}, g, l)
	for k, b := range tmp {
		if k == masterXML || k == textXML || k == "UI/InGame.lua" || base[k] == nil {
			base[k] = b
		}
	}
	require(bytes.Count(base["UI/InGame.lua"], []byte("LoadNewContext(\"UltimateStartingGold\")")) == 1, "Wrong hook count")
	archive := makeArchive(base, true)
	actual := unpack(archive, kind(archive))
	c := compare(actual)
	require(c.Same == 795 && c.Missing == 0 && c.Extra == 3 && c.Changed == 3, "Unexpected changes %+v", c)
	require(bytes.Equal(actual[coreName], base[coreName]) && digest(base) == digest(actual), "Round trip failed")
	const title = "Foundation Edition - Gold Test 2"
	exe := installer(player, archive, title)
	require(bytes.Equal(embedded(exe), archive) && installerName(exe, archive) == title, "Bad preview")
	gameDir := game(t)
	previous := unpack(get(ref, 96<<20), original)
	writeTree(pathInGame(gameDir), previous)
	makeMenus(gameDir)
	actual = setupMenus(gameDir, actual)
	require(len(actual) == 806, "Missing local menus")
	deploy(gameDir, actual, fresh, false, true)
	validateInstalled(gameDir, actual)
	deploy(gameDir, actual, fresh, false, true)
	deploy(gameDir, nil, "", true, true)
	validateInstalled(gameDir, previous)
	if dest := os.Getenv("CIV5_GOLD_PREVIEW"); dest != "" {
		save(dest, exe)
	}
}

func makeMenus(root string) {
	for _, rel := range []string{"Multiplayer/StagingRoom.xml", "Multiplayer/GameSetup/MPGameSetupScreen.xml", "GameSetup/AdvancedSetup.xml", "Multiplayer/GameSetup/MPGameOptions.lua", "GameSetup/AdvancedSetup.lua"} {
		p := filepath.Join(root, "Assets/UI/FrontEnd", rel)
		check(os.MkdirAll(filepath.Dir(p), 0755))
		content := `<Context><Stack ID="GameOptionsStack" /></Context>`
		if filepath.Ext(rel) == ".lua" {
			content = "function CanEditGameOptions() return true end\nfunction SendGameOptionChanged() end\nfunction RefreshGameOptions() end\nfunction RefreshCheckBoxGameOptions() end"
		}
		save(p, []byte(content))
	}
}
func TestMenuOverlay(t *testing.T) {
	root := t.TempDir()
	base := tree{descriptor: pkg()}
	require(digest(base) == digest(setupMenus(root, base)), "Original pack changed")
	base["Mods/Renamed (v 7)/UltimateStartingGold.lua"] = []byte("-- GAMEOPTION_C5UG_ ChangeGold")
	base[masterXML] = bytes.Repeat([]byte("<Type>"+goldOption), 17)
	mustFail(t, func() { setupMenus(root, base) })
	makeMenus(root)
	before := digest(readTree(root))
	actual := setupMenus(root, base)
	require(len(actual) == 8 && len(base) == 3 && digest(readTree(root)) == before, "Original menu changed")
	require(bytes.Contains(actual[descriptor], []byte("<Skin>")), "Missing frontend")
	for p, b := range actual {
		if !strings.HasPrefix(p, "FrontEnd/") {
			continue
		}
		if filepath.Ext(p) == ".xml" {
			require(bytes.Count(b, []byte(`ID="C5UGoldEdit"`)) == 1, "Wrong edit control count")
			var ctx struct {
				XMLName xml.Name `xml:"Context"`
			}
			check(xml.Unmarshal(b, &ctx))
		} else {
			require(!bytes.Contains(b, []byte("@MULTI@")) && bytes.Contains(b, []byte("C5URefreshGold()")), "Missing script")
		}
	}
	file := filepath.Join(root, "Assets/UI/FrontEnd/Multiplayer/StagingRoom.xml")
	check(os.WriteFile(file, []byte("<Context/>"), 0644))
	mustFail(t, func() { setupMenus(root, base) })
}
