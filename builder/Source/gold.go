//go:build !player

package main

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// The optional player menu expects this specific v2 options schema.
func isGold(m source) bool {
	if len(m.DB) != 1 || !strings.EqualFold(m.DB[0], "UltimateGoldOptions.xml") {
		return false
	}
	hooks := scriptPaths(m)
	script := m.Files["ultimatestartinggold.lua"]
	if len(hooks) != 1 || !strings.EqualFold(hooks[0], "UltimateStartingGold.lua") || !plainLua(script) || !goldScript(script) {
		return false
	}
	var doc struct {
		Rows   []struct{ Type, Description, Help string } `xml:"GameOptions>Row"`
		Labels []element                                  `xml:"Language_en_US>Row"`
	}
	if xml.Unmarshal(m.Files["ultimategoldoptions.xml"], &doc) != nil || len(doc.Rows) != 17 || len(doc.Labels) != 2 {
		return false
	}
	for i, r := range doc.Rows {
		if r.Type != fmt.Sprintf("%s%02d", goldOption, i) || r.Description != "TXT_KEY_C5U_START_GOLD" || r.Help != "TXT_KEY_C5U_START_GOLD_HELP" {
			return false
		}
	}
	return true
}

func validateGold(selected bool, g, l []byte) {
	n := 0
	if selected {
		n = 17
	}
	require(bytes.Count(g, []byte("<Type>"+goldOption)) == n, "Starting Gold option does not match this export.")
	for _, key := range []string{"TXT_KEY_C5U_START_GOLD", "TXT_KEY_C5U_START_GOLD_HELP"} {
		tag := []byte(`<Replace Tag="` + key + `">`)
		require(bytes.Contains(l, tag) == selected, "Starting Gold text does not match this export.")
		if selected {
			en := section(l, "Language_en_US")
			require(bytes.Count(en, tag) == 1, "Missing or duplicate English text for %s", key)
			_, after, _ := bytes.Cut(en, tag)
			body, _, ok := bytes.Cut(after, []byte("</Replace>"))
			require(ok && len(bytes.TrimSpace(section(body, "Text"))) > 0, "Blank text for %s", key)
		}
	}
	if !selected {
		return
	}
	tab := section(g, "GameOptions")
	for i := 0; i < 17; i++ {
		row := lookupRow(tab, fmt.Sprintf("%s%02d", goldOption, i))
		for _, k := range []string{"Default", "Visible"} {
			v := string(section(row, k))
			require(v == "false" || v == "0", "Unexpected public or enabled gold flag")
		}
		require(string(section(row, "Description")) == "TXT_KEY_C5U_START_GOLD" && string(section(row, "Help")) == "TXT_KEY_C5U_START_GOLD_HELP", "Wrong Starting Gold labels.")
		for _, k := range []string{"SupportsSinglePlayer", "SupportsMultiplayer"} {
			v := string(section(row, k))
			require(v == "true" || v == "1", "Starting Gold is missing %s", k)
		}
	}
}
