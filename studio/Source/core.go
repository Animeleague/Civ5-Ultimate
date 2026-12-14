package main

import (
	"bytes"
	"debug/pe"
	"path/filepath"
	"strings"
)

const coreName = "CvGameCore_Expansion2.dll"

func verifyCore(raw []byte) {
	f, err := pe.NewFile(bytes.NewReader(raw))
	require(err == nil, "Invalid game DLL. Choose a Civ V BNW game core.")
	defer f.Close()
	require(f.Machine == pe.IMAGE_FILE_MACHINE_I386 && f.Characteristics&pe.IMAGE_FILE_DLL != 0 && len(f.Sections) > 0, "Civ V needs a 32-bit Windows game DLL")
}
func asset(p string) bool {
	ext := strings.ToLower(filepath.Ext(p))
	return ext != "" && strings.Contains("|.xml|.modinfo|.lua|.dds|.sql|.gr2|.fxsxml|.ggxml|.png|.jpg|.jpeg|.tga|.wav|.mp3|.ogg|.ttf|.otf|.fpk|.ftsxml|.fxo|.fsmxml|.artdef|.txt|.csv|.ini|.civ5map|.civ5maptype|.civ5mapscript|.civ5proj|.pdf|", "|"+ext+"|")
}
