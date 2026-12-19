//go:build !player

package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

//go:embed player.stub
var player []byte

func pauseOnExit(c int) bool {
	if panelMode {
		return false
	}
	return len(os.Args) == 1 || len(os.Args) == 2 && !strings.HasPrefix(os.Args[1], "-")
}
func publish(dest string, stub, archive []byte, x *inputs, ops []change) string {
	return publishNamed(dest, stub, archive, x, ops, "")
}
func publishNamed(dest string, stub, archive []byte, x *inputs, ops []change, name string) string {
	return publishMaps(dest, stub, archive, x, ops, name, nil)
}
func publishMaps(dest string, stub, archive []byte, x *inputs, ops []change, name string, maps tree) string {
	// Reject an older embedded installer if Studio was rebuilt without refreshing player.stub.
	require(bytes.Contains(stub, []byte(`data-pack-scan="assets-v1"`)), "Rebuild player.stub with the Assets pack check before building Ultimate Civ5 Builder.")
	require(bytes.Contains(stub, []byte(`data-c5u-launcher="v1"`)), "Rebuild player.stub with the mode launcher.")
	require(bytes.Contains(stub, []byte(`data-native-art="11"`)), "Rebuild the Ultimate launcher and installer before building Ultimate Civ5 Builder.")
	require(bytes.Contains(stub, panelCover) && bytes.Contains(stub, menuTexture) && bytes.Contains(stub, titleTexture) && bytes.Contains(stub, startTexture), "Rebuild the launcher and installer with the current cover and textures.")
	name = editionName(name)
	label := kind(archive)
	t := unpack(archive, label)
	validateFunding(t)
	originalStub := stub
	if !x.loggingOff {
		stub = append(bytes.Clone(stub), testFlag...)
	}
	setup := withMaps(installer(stub, archive, name), maps)
	info := map[string]any{"release": "Ultimate Civ5 Builder " + builderVersion, "launcher": true, "profile": label, "inputs": x.mods, "updates": ops, "pack_sha256": digest(t), "archive_sha256": hash(archive), "setup_sha256": hash(setup), "files": len(t), "base_included": x.base != nil}
	info["dlc_name"] = name
	info["match_codes"] = matchText(t, maps)
	info["source_lock"] = identity(x.mods)
	info["ultimate_art"] = map[string]any{"cover_png": hash(panelCover), "menu_dds": hash(menuTexture), "loading_dds": hash(startTexture), "mode": "FrontEnd", "native_title_dds": hash(titleTexture), "texture_only": true}
	info["pack_scan"] = "assets-v1"
	info["player_stub_sha256"] = hash(originalStub)
	info["sync_check"] = len(t[observerPath]) > 0
	info["logging_preselected"] = !x.loggingOff
	if label == offline {
		info["reference_derived"] = true
		info["reference_sha256"] = origHash
		info["profile_sha256"] = hash(offlineData)
	}
	if len(maps) > 0 {
		info["maps"] = mapTitles(maps)
		info["maps_sha256"] = digest(maps)
		info["map_files"] = names(maps)
	}
	if x.base != nil {
		info["original_sha256"] = hash(x.base)
	}
	data, e := json.MarshalIndent(info, "", "  ")
	check(e)
	abs, e := filepath.Abs(dest)
	check(e)
	check(os.MkdirAll(abs, 0755))
	tmp, e := os.MkdirTemp(abs, ".stage-")
	check(e)
	defer os.RemoveAll(tmp)
	admin := filepath.Join(tmp, "Admin")
	directory(admin)
	if len(maps) > 0 {
		save(filepath.Join(admin, "Maps.zip"), mapZip(maps))
	}
	if len(x.mods) > 0 {
		save(filepath.Join(admin, "Sources.zip"), archiveSources(x.mods))
	}
	if x.base != nil {
		save(filepath.Join(admin, "UPDATED_MP_MODSPACK.zip"), x.base)
	}
	save(filepath.Join(admin, pack+".zip"), archive)
	save(filepath.Join(admin, "Build.json"), data)
	save(filepath.Join(admin, "Match-Codes.txt"), []byte(matchText(t, maps)+"\r\n"))
	var sums strings.Builder
	for _, p := range names(t) {
		fmt.Fprintf(&sums, "%s  %s\n", hash(t[p]), p)
	}
	save(filepath.Join(admin, "Files.sha256"), []byte(sums.String()))
	save(filepath.Join(tmp, "Civ5-Pack-Setup.exe"), setup)
	delivery, embeddedMaps := splitMaps(get(filepath.Join(tmp, "Civ5-Pack-Setup.exe"), 160<<20))
	require(bytes.HasPrefix(delivery, originalStub), "Player installer changed during packaging")
	require(testPreset(delivery, archive) == !x.loggingOff, "Logging preset verification failed")
	require(digest(maps) == digest(embeddedMaps), "Map packaging failed")
	require(bytes.Equal(embedded(delivery), archive) && installerName(delivery, archive) == name && bytes.Equal(get(filepath.Join(admin, pack+".zip"), 96<<20), archive), "Output verification failed")
	dest = filepath.Join(abs, time.Now().Format("20060102-150405-")+strings.TrimPrefix(filepath.Base(tmp), ".stage-"))
	shift(tmp, dest)
	fmt.Printf("\nBuilt %s. Verified %d files.\nSend players just this file:\n%s\n\nKeep the Admin subfolder and its manifest for your own records.\n", label, len(t), filepath.Join(dest, "Civ5-Pack-Setup.exe"))
	return dest
}
func run() {
	input := flag.String("input", "", "Mod source folder")
	game := flag.String("game", "", "Civ V installation")
	out := flag.String("out", "", "Output folder")
	flag.Bool("panel", false, "Open admin panel")
	flag.Parse()
	panelMode = true
	if flag.NArg() == 1 {
		*input = flag.Arg(0)
	}
	runPanel(*input, *out, *game)
}
