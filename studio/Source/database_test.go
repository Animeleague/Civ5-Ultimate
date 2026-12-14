//go:build !player

package main

import (
	"bytes"
	"testing"
)

func TestOpenSelectionDatabase(t *testing.T) {
	g := []byte(`<GameData><Table name="Things"><Column name="Type" type="text" primarykey="true"/><Column name="Count" type="integer"/></Table><Things><Row Type="ONE" Count="2"/></Things></GameData>`)
	l := []byte(`<GameData><Language_en_US><Replace Tag="TXT_KEY_1"><Text>First</Text></Replace></Language_en_US></GameData>`)
	m := source{Name: "Uncatalogued", DB: []string{"schema.sql", "data.xml"}, Files: tree{
		"schema.sql": []byte("ALTER TABLE Things ADD Bonus INTEGER DEFAULT 0; UPDATE Things SET Count=Count+4; CREATE TABLE Extra(Foo TEXT); INSERT INTO Extra VALUES ('Test');"),
		"data.xml":   []byte(`<GameData><Things><Update><Where Type="ONE"/><Set Bonus="3"/></Update><Row Type="TWO" Count="7"/></Things><Language_en_US><Update><Where Tag="TXT_KEY_1"/><Set Text="Civ &amp; Friends"/></Update></Language_en_US></GameData>`),
	}}
	a, b := expand(g, l, []source{m})
	for _, needle := range []string{"<Count>6</Count>", "<Bonus>3</Bonus>", "<Type>TWO</Type>", "<Foo>Test</Foo>"} {
		if !bytes.Contains(a, []byte(needle)) {
			t.Fatal(needle)
		}
	}
	if !bytes.Contains(b, []byte("Civ &amp; Friends")) {
		t.Fatal(string(b))
	}
	for _, q := range []string{"ATTACH DATABASE ':memory:' AS other", "PRAGMA writable_schema=ON", "SELECT random()"} {
		m.DB = []string{"schema.sql"}
		m.Files["schema.sql"] = []byte(q)
		mustFail(t, func() { expand(g, l, []source{m}) })
	}
}
func TestSelectionOrder(t *testing.T) {
	a := source{ID: "mod-a", Name: "A", Version: 2, Meta: []byte("<Mod/>")}
	b := source{ID: "mod-b", Name: "B", Version: 1, Meta: []byte(`<Mod><Dependencies><Mod id="mod-a" minversion="2" maxversion="2"/></Dependencies></Mod>`)}
	if ordered([]source{b, a})[0].ID != a.ID {
		t.Fatal("wrong order")
	}
	mustFail(t, func() { ordered([]source{b}) })
	a.Version = 3
	mustFail(t, func() { ordered([]source{a, b}) })
	a.Version = 2
	a.Meta = []byte(`<Mod><Dependencies><Mod id="mod-b"/></Dependencies></Mod>`)
	mustFail(t, func() { ordered([]source{a, b}) })
}
func TestNoPreset(t *testing.T) {
	for _, s := range []string{"Original eight", "Foundation Edition", "Original 8"} {
		if bytes.Contains(page, []byte(s)) {
			t.Fatal(s)
		}
	}
}

func TestExportOnlyTargetLanguages(t *testing.T) {
	game := []byte("<GameData></GameData>")
	langs := []byte("<GameData><Language_en_US></Language_en_US><Language_ZH_Hant_HK></Language_ZH_Hant_HK></GameData>")
	// Both Chinese variants can be supplied by a mod, but only one exists
	// in this target. Unknown tables must never reach the shared override.
	m := source{Name: "Locales", DB: []string{"strings.xml"}, Files: tree{"strings.xml": []byte(`<GameData>
	<Language_en_US><Row Tag="TXT_KEY_GAME_OPTION_HUMAN_VASSALS"><Text>Allow Human Vassalage</Text></Row></Language_en_US>
	<Language_zh_CN><Row Tag="TXT_KEY_ONE"><Text>Simplified</Text></Row></Language_zh_CN>
	<Language_zh_Hant_HK><Row Tag="TXT_KEY_ONE"><Text>Traditional</Text></Row></Language_zh_Hant_HK>
	<Language_example><Row Tag="TXT_KEY_OTHER"><Text>Example</Text></Row></Language_example>
	</GameData>`)}}
	g, l := expand(game, langs, []source{m})
	if !bytes.Equal(game, g) || !bytes.Contains(l, []byte("Allow Human Vassalage")) || !bytes.Contains(l, []byte("Traditional")) || bytes.Contains(l, []byte("Language_zh_CN")) || bytes.Contains(l, []byte("Language_example")) {
		t.Fatalf("Incompatible language override: %s", l)
	}
	// A different target with the extra language should still retain it.
	extended := bytes.Replace(langs, []byte("</GameData>"), []byte("<Language_zh_CN></Language_zh_CN></GameData>"), 1)
	_, l = expand(game, extended, []source{m})
	if !bytes.Contains(l, []byte("Simplified")) {
		t.Fatal("Lost target language")
	}
}

func TestLocalisationLayout(t *testing.T) {
	// Preserve spaces and intentional breaks inside the original string.
	base := []byte("<GameData><Language_en_US>" +
		"<Replace Tag=\"NAME\"><Text>\r\n\t\t\t\tSpain\r\n\t\t\t</Text></Replace>" +
		"<Replace Tag=\"PROMPT\"><Text>\n\t\t\t\t {1_Name} [NEWLINE] Next line \n\t\t\t</Text></Replace>" +
		"<Replace Tag=\"SIMPLE\"><Text> leading space </Text></Replace>" +
		"</Language_en_US></GameData>")
	mod := source{Name: "New wording", DB: []string{"new.xml"}, Files: tree{"new.xml": []byte(`<GameData><Language_en_US><Row Tag="DIPLO"><Text> A &amp; B </Text></Row></Language_en_US></GameData>`)}}
	_, out := expand([]byte("<GameData></GameData>"), base, []source{mod})
	for _, v := range []string{"Spain", " {1_Name} [NEWLINE] Next line ", " leading space ", " A &amp; B "} {
		if !bytes.Contains(out, []byte("<Text>"+v+"</Text>")) {
			t.Fatalf("Unexpected label padding in %s", out)
		}
	}
}
