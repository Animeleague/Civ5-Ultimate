//go:build player && linux && !gamelauncher

package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleXML = `<Context><Grid Style="Grid9Detail162" /><Image Texture="World.dds" ID="AtlasLogo" /><Image Anchor="R,T" Size="630,200" Texture="CivilzationV_Logo.dds" ID="Civ5Logo" /><Button ID="Other" Texture="CivilzationV_Logo.dds" /></Context>`
const sampleLua = `function Refresh()
  Controls.Civ5Logo:SetTexture( "CivilzationV_Logo.dds" );
  Controls.Other:SetTexture("CivilzationV_Logo.dds")
end`

func addMainMenu(g string) {
	for rel, data := range map[string]string{"UI/FrontEnd/MainMenu.xml": sampleXML, "DLC/Expansion2/UI/FrontEnd/MainMenu.lua": sampleLua, "UI/FrontEnd/MainMenu.lua": "base", "UI/FrontEnd/LoadScreen.xml": "leader", "UI/FrontEnd/LegalScreen.xml": "legal"} {
		p := filepath.Join(g, "Assets", rel)
		check(os.MkdirAll(filepath.Dir(p), 0755))
		save(p, []byte(data))
	}
}
func TestBrandTextures(t *testing.T) {
	for _, v := range []struct {
		b          []byte
		w, h, size int
	}{{menuTexture, 630, 200, 504128}, {startTexture, 1672, 940, 785968}, {titleTexture, 1920, 1200, 9216128}} {
		require(len(v.b) == v.size && string(v.b[:4]) == "DDS " && int(binary.LittleEndian.Uint32(v.b[12:])) == v.h && int(binary.LittleEndian.Uint32(v.b[16:])) == v.w, "texture dimensions")
	}
	require(string(startTexture[84:88]) == "DXT1", "loading codec")
	require(menuTexture[131] == 0 && menuTexture[len(menuTexture)-1] == 0, "opaque corners")
	require(!bytes.Contains(launcherPage, []byte("requestFullscreen")) && !bytes.Contains(launcherPage, []byte("ultimate.png")), "unexpected second splash")
	for i := 131; i < len(menuTexture); i += 4 {
		if menuTexture[i] > 2 {
			pixel := (i - 131) / 4
			x, y := pixel%630, pixel/630
			require(x >= 218 && x < 615 && y <= 142, "menu emblem too large")
			require(1366-630+x > 925, "touching 1366x768 menu frame")
		}
	}
	for i := 131; i < len(titleTexture); i += 4 {
		if titleTexture[i] > 2 {
			pixel := (i - 131) / 4
			x, y := pixel%1920, pixel/1920
			require(x >= 448 && x < 1472 && y >= 240 && y < 960, "cropped in 1024x768, 1280x720 or 1366x768")
		}
	}
}
func TestBrandRealUpgrade(t *testing.T) {
	path := os.Getenv("TEST8_SETUP")
	old := os.Getenv("TEST7_LAUNCHER")
	if path == "" || old == "" {
		t.Skip("Set TEST8_SETUP and TEST7_LAUNCHER")
	}
	prior := get(old, 64<<20)
	require(hash(prior) == testSevenLauncher, "wrong previous launcher")
	blob := get(path, 160<<20)
	payload := embedded(blob)
	require(hash(payload) == "d5ffc0b7d018353dbad16963bbef97cbf593d2fe9474a5315153590aa0abdb58", "gameplay archive changed")
	base := unpack(payload, kind(payload))
	g, _ := launchFixture(t)
	makeMenus(g)
	addMainMenu(g)
	original := digest(readTree(filepath.Join(g, "Assets")))
	fixtureMenu(t)
	steamFixture(t, "")
	t.Setenv("TEST_STEAM_RUNNING", "yes")
	t.Setenv("TEST_GAME_RUNNING", "")
	previous := goldMenus(g, base)
	v7 := goldMenus(g, base)
	v7["FrontEnd/MainMenu.xml"] = []byte(strings.Replace(sampleXML, "CivilzationV_Logo.dds", "C5U_Menu.dds", 1))
	v7["FrontEnd/MainMenu.lua"] = []byte(strings.Replace(sampleLua, "CivilzationV_Logo.dds", "C5U_Menu.dds", 1))
	v7["FrontEnd/C5U_Menu.dds"] = []byte("old emblem")
	for i := 1; i <= 24; i++ {
		v7[fmt.Sprintf("FrontEnd/Loading_%d.dds", i)] = []byte("old composite")
	}
	require(len(v7) == 943, "unexpected previous layout")
	deploy(g, v7, kind(payload), false, true)
	directory(appFolder(g))
	save(appPath(g), prior)
	save(steamPath(g), prior)
	w := welcomeScreen{Game: g, Files: base, Sum: digest(base), Label: kind(payload), Edition: installerName(blob, payload), loggingOff: true}
	v := w.inspect(g)
	require(!v.Match && v.Ready && v.Count == 944 && len(v.Features) == 17, "unexpected initial state %v %s", v.Count, v.Error)
	v = w.handle(action{Action: "install-local", Game: g, Stamp: v.Stamp})
	require(v.Match && v.LauncherReady && v.Ready && launcherInstalled(g), "upgrade failed %s %s", v.Error, v.LaunchNote)
	v = w.inspect(g)
	require(v.Match && v.Restore && v.Prior, "repeat failed")
	now := readTree(pathInGame(g))
	for k, b := range previous {
		require(bytes.Equal(b, now[k]), "changed existing file %s", k)
	}
	for i := 1; i <= 24; i++ {
		require(bytes.Equal(now[fmt.Sprintf("FrontEnd/Loading_%d.dds", i)], startTexture), "missing startup image")
	}
	require(bytes.Count(now[descriptor], []byte("<Skin>")) == 1 && bytes.Equal(now["FrontEnd/CivilzationV_Logo.dds"], menuTexture), "missing shared logo")
	for _, k := range []string{"Loading.dds", "Loading_en_US.dds", "Loading_en_GB.dds"} {
		require(bytes.Equal(now["FrontEnd/"+k], titleTexture), "missing title")
	}
	for k := range now {
		if _, known := previous[k]; !known {
			require(strings.HasSuffix(k, ".dds"), "UI override found %s", k)
		}
	}
	for _, k := range []string{"MainMenu.xml", "MainMenu.lua", "C5U_Menu.dds"} {
		require(now["FrontEnd/"+k] == nil, "stale v7 file %s", k)
	}
	require(string(get(filepath.Join(g, "Assets/UI/FrontEnd/MainMenu.xml"), 4096)) == sampleXML, "game menu changed")
	require(choose(g, "standard").Error == "", "standard failed")
	require(original == digest(readTree(filepath.Join(g, "Assets"))), "artwork remained in Standard")
	require(choose(g, "ultimate").Error == "", "ultimate failed")
	validateInstalled(g, now)
	t.Setenv("TEST_GAME_FAIL", "yes")
	require(choose(g, "standard").Error != "" && exists(pathInGame(g)), "failed handoff did not restore")
	t.Setenv("TEST_GAME_FAIL", "")
	require(choose(g, "uninstall").Error == "" && original == digest(readTree(filepath.Join(g, "Assets"))), "left artwork after uninstall")
	t.Log("7 to 8, 916 existing files unchanged, 944 verified, Standard clean, Ultimate restored, failed launch recovered, uninstall clean")
}
