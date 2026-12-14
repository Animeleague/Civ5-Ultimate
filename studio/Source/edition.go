package main

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Optional display data goes between the player and the ZIP. The existing
// ZIP, R3 trailer, game manifest and restore identity are unchanged.
const editionMark = "C5-EDITION-1!"

func editionName(s string) string {
	s = strings.TrimSpace(s)
	require(utf8.ValidString(s) && utf8.RuneCountInString(s) <= 48, "Use up to 48 characters for the DLC name.")
	for _, c := range s {
		require(unicode.IsPrint(c), "Use a single line of printable text for the DLC name.")
	}
	return s
}
func installer(stub, archive []byte, name string) []byte {
	name = editionName(name)
	if name == "" {
		return combine(stub, archive)
	}
	b := append(bytes.Clone(stub), name...)
	b = append(b, hash([]byte(name))...)
	b = binary.LittleEndian.AppendUint16(b, uint16(len(name)))
	return combine(append(b, editionMark...), archive)
}
func installerName(exe, archive []byte) string {
	off := len(exe) - len(footer) - 40 - len(archive)
	require(off > 0, "Incomplete installer")
	if !bytes.HasSuffix(exe[:off], []byte(editionMark)) {
		return ""
	}
	end := off - len(editionMark) - 66
	require(end > 0, "Invalid installer title")
	start := end - int(binary.LittleEndian.Uint16(exe[end+64:end+66]))
	require(start > 0 && start < end && hash(exe[start:end]) == string(exe[end:end+64]), "Damaged installer title")
	return editionName(string(exe[start:end]))
}

const observerPath = "Mods/Studio Diagnostics/C5USync.lua"
const testFlag = "C5-SYNC-PRESET-1!"

// This UI preference travels outside the DLC. Both presets install identical files.
func testPreset(exe, archive []byte) bool {
	name := installerName(exe, archive)
	end := len(exe) - len(footer) - 40 - len(archive)
	if name != "" {
		end -= len(editionMark) + 66 + len(name)
	}
	return end >= len(testFlag) && bytes.HasSuffix(exe[:end], []byte(testFlag))
}
