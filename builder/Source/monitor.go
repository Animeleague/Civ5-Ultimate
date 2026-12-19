//go:build !player

package main

import (
	"bytes"
	_ "embed"
	"path/filepath"
	"strings"
)

//go:embed C5USync.lua
var observer []byte

// Attach after all selected gameplay hooks, irrespective of the export route.
func includeObserver(t tree) {
	for path := range t {
		require(!strings.EqualFold(filepath.Base(path), "C5USync.lua") && !strings.EqualFold(filepath.Base(path), "C5USync.xml"), "Remove the old Sync Check add-on. Studio includes it automatically.")
	}
	ui := t["UI/InGame.lua"]
	require(len(ui) > 0 && !bytes.Contains(bytes.ToLower(ui), []byte("c5usync")), "Missing game UI or existing Sync Check hook")
	lua := bytes.ReplaceAll(observer, []byte("@PACK@"), []byte(digest(t)))
	gold := "false"
	if hasGoldMenu(t) {
		gold = "true"
	}
	lua = bytes.ReplaceAll(lua, []byte("@GOLD@"), []byte(gold))
	hasEmergency := bytes.Contains(ui, []byte(`LoadNewContext("C5UEmergency")`))
	emergency := "false"
	if hasEmergency {
		emergency = "true"
	}
	lua = bytes.ReplaceAll(lua, []byte("@EMERGENCY@"), []byte(emergency))
	abandon := "false"
	if bytes.Contains(ui, []byte(`LoadNewContext("C5UAbandon")`)) {
		abandon = "true"
	}
	lua = bytes.ReplaceAll(lua, []byte("@ABANDON@"), []byte(abandon))
	territory := "false"
	if bytes.Contains(ui, []byte(`LoadNewContext("C5UTerritory")`)) {
		territory = "true"
	}
	lua = bytes.ReplaceAll(lua, []byte("@TERRITORY@"), []byte(territory))
	t[observerPath] = lua
	t["UI/InGame.lua"] = append(bytes.Clone(ui), []byte("\r\nContextPtr:LoadNewContext(\"C5USync\")\r\n")...)
}
