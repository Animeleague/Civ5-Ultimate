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
	t[observerPath] = lua
	t["UI/InGame.lua"] = append(bytes.Clone(ui), []byte("\r\nContextPtr:LoadNewContext(\"C5USync\")\r\n")...)
}
