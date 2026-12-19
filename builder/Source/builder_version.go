//go:build !player

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
)

const builderVersion = "7.0 Test 14"

//go:embed collection.json
var collectionRaw []byte

//go:embed discover.json
var discoverData json.RawMessage
var collection map[string]string

func init() {
	check(json.Unmarshal(collectionRaw, &collection))
	creditsText = bytes.Replace(creditsText, []byte("7.0 Test 2"), []byte(builderVersion), 1)
	creditsText = append(creditsText, []byte("\nOptional rules by Ultimate Civ5 Builder. Core switches use William Howard’s DLL v92, including Pazyryk, JdH and Ninakoru contributions. Workshop entries link to their authors. Vox Populi scripts and attribution are separate in Vox-Companion.\n")...)
}
func validateCoreSwitches(ms []source) {
	ready, needed := false, false
	for _, m := range ms {
		if m.ID == "d1b6328c-ff44-4b0d-aad7-c657f83610cd" && collection[modKey(m)] == "Ultimate" {
			ready = true
		}
		if collection[modKey(m)] == "Core option" {
			needed = true
		}
	}
	require(!needed || ready, "These core options need the original Civ5 Ultimate DLL v92. Choose the recommended DLL or untick the core options.")
}
