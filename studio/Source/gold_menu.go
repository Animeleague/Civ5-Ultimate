package main

import (
	"bytes"
	_ "embed"
	"path/filepath"
	"regexp"
	"strings"
)

//go:embed GoldField.xml
var fieldXML []byte

//go:embed GoldField.lua
var fieldLua string

const goldOption = "GAMEOPTION_C5UG_"

func goldScript(b []byte) bool {
	return bytes.Contains(b, []byte(goldOption)) && bytes.Contains(b, []byte("ChangeGold"))
}
func hasGoldMenu(src tree) bool {
	if bytes.Count(src[masterXML], []byte("<Type>"+goldOption)) != 17 {
		return false
	}
	for k, b := range src {
		if strings.HasPrefix(k, "Mods/") && strings.EqualFold(filepath.Base(k), "UltimateStartingGold.lua") && goldScript(b) {
			return true
		}
	}
	return false
}

var optionsStack = regexp.MustCompile(`(?i)<Stack\b[^>]*\bID\s*=\s*["']GameOptionsStack["'][^>]*>`)

// Prepare a separate copy in the DLC's FrontEnd skin. The player's installed
// menu sources are read-only and are never distributed with the installer.
func setupMenus(game string, src tree) tree {
	if !hasGoldMenu(src) {
		return src
	}
	t := make(tree, len(src)+5)
	for k, v := range src {
		t[k] = v
	}
	require(bytes.Equal(src[descriptor], pkg()), "Unexpected DLC descriptor")
	t[descriptor] = bytes.Replace(src[descriptor], []byte("<GameplaySkin>"),
		[]byte("<Skin>\r\n\t\t<Directory>FrontEnd</Directory>\r\n\t</Skin>\r\n\t<GameplaySkin>"), 1)
	for _, rel := range []string{
		"Multiplayer/GameSetup/MPGameOptions.lua",
		"Multiplayer/GameSetup/MPGameSetupScreen.xml",
		"Multiplayer/StagingRoom.xml",
		"GameSetup/AdvancedSetup.lua",
		"GameSetup/AdvancedSetup.xml",
	} {
		var stock []byte
		for _, base := range []string{"DLC/Expansion2/UI", "DLC/Expansion/UI", "UI"} {
			p := filepath.Join(game, "Assets", base, "FrontEnd", rel)
			if exists(p) {
				stock = get(p, 4<<20)
				break
			}
		}
		require(len(stock) > 0, "Civ V setup file missing (%s). No changes made.", rel)
		require(!bytes.Contains(stock, []byte("C5UGoldEdit")), "Found a modified Starting Gold menu in %s", rel)
		dest := "FrontEnd/" + filepath.Base(rel)
		if strings.HasSuffix(rel, ".xml") {
			positions := optionsStack.FindAllIndex(stock, -1)
			require(len(positions) == 1, "Unsupported Civ V setup layout in %s. No changes made.", rel)
			i := positions[0][0]
			t[dest] = bytes.Join([][]byte{stock[:i], fieldXML, stock[i:]}, nil)
		} else {
			fn, mp := "RefreshCheckBoxGameOptions", "false"
			if strings.HasPrefix(rel, "Multiplayer/") {
				fn, mp = "RefreshGameOptions", "true"
				for _, key := range []string{"CanEditGameOptions", "SendGameOptionChanged"} {
					require(bytes.Contains(stock, []byte(key)), "Expected %s in %s", key, rel)
				}
			}
			anchor := regexp.MustCompile(`(?m)^[ \t]*function[ \t]+` + fn + `\s*\(\s*\)`)
			matches := anchor.FindAllIndex(stock, -1)
			require(len(matches) == 1, "Unsupported Civ V setup script in %s. No changes made.", rel)
			i, j := matches[0][0], matches[0][1]
			addon := strings.ReplaceAll(fieldLua, "@MULTI@", mp)
			t[dest] = bytes.Join([][]byte{stock[:i], []byte(addon + "\r\n"), stock[i:j], []byte("\r\n    C5URefreshGold()\r\n"), stock[j:]}, nil)
		}
	}
	return t
}
