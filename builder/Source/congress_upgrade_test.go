//go:build linux && player && !gamelauncher

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUltimateSixD(t *testing.T) {
	path := os.Getenv("CONGRESS_SETUP")
	if path == "" {
		t.Skip("Supply CONGRESS_SETUP")
	}
	blob := get(path, 160<<20)
	payload := embedded(blob)
	require(hash(payload) == "1c7317dfefcbee8b03c639b0793532b50ef942d50ecb6ca94edb165c45df5f5c", "changed gameplay")
	require(installerName(blob, payload) == "Test 6D" && testPreset(blob, payload), "installer settings")
	require(bytes.Contains(blob, launcherImage), "wrong launcher")
	base := unpack(payload, kind(payload))
	require(isFoundationCover(base) && bytes.Contains(launcherImage, cover) && bytes.Contains(blob, cover), "incorrect poster")
	for _, name := range []string{"fresh", "fromTest6C"} {
		upgrade := name != "fresh"
		prev3 := name == "fromTest3"
		prev6 := name == "fromTest6C"
		prev5 := name == "fromTest5" || prev6
		prev4 := name == "fromTest4" || prev5
		priorName, priorSetup, priorArt := "TEST8_LAUNCHER", "TEST2_SETUP", "PRIOR_ART"
		priorHash, setupHash := testEightLauncher, "e901f840d0d77a149ac70d180abb1fe7c44c123304bb2ff00cebf3bf560f7439"
		if prev3 {
			priorName, priorSetup, priorArt = "TEST3_LAUNCHER", "TEST3_SETUP", "TEST3_ART"
			priorHash, setupHash = foundationThreeLauncher, "67fa1c0efbab61da2fc6984465686df432da3c4f5df9a4e03ac69fee3eed38aa"
		}
		if prev4 {
			priorName, priorSetup, priorArt = "TEST4_LAUNCHER", "TEST4_SETUP", "TEST4_ART"
			priorHash, setupHash = foundationFourLauncher, "8607b639225ccb6ac4af4e466f52e0b102c989a0b5e155458d760f919ae8fd29"
		}
		if prev5 {
			priorName, priorSetup, priorArt = "U5_LAUNCHER", "U5_SETUP", "U5_ART"
			priorHash, setupHash = "36a5310e79efbf8f63af940b29d719df4acb358516d9bd7eb5525612439f08ce", "8f907fc45ce4aa2c67fd51b0026eebd4665564d0428edf04af24179b3d8d3c77"
		}
		previousPayload := "a0ae7cec45f8390310cf3d1d0dd64bf688b1e067c3dccd4dfd6d8895819c17b7"
		if prev6 {
			priorSetup, priorArt, priorName = "SUBSIDY_SETUP", "U6_ART", "U6_LAUNCHER"
			setupHash = "7cd19439904736d7d38825ebf0d5af10100622e69f43fedd1006e5cd95b85efd"
			previousPayload = "0c90c6400b6939ecb3e4a895e76fd3b1f8776e7b4b1b15b3950590840f3e9838"
		}
		t.Run(name, func(t *testing.T) {
			g, _ := launchFixture(t)
			makeMenus(g)
			addMainMenu(g)
			original := digest(readTree(filepath.Join(g, "Assets")))
			fixtureMenu(t)
			steamFixture(t, "")
			t.Setenv("TEST_STEAM_RUNNING", "yes")
			t.Setenv("TEST_GAME_RUNNING", "")
			expected := setupMenus(g, base)
			require(len(base) == 923 && len(expected) == 956, "counts")
			if upgrade {
				if os.Getenv(priorSetup) == "" || os.Getenv(priorArt) == "" {
					t.Skip(priorSetup, priorArt, priorName)
				}
				old := get(os.Getenv(priorSetup), 160<<20)
				require(hash(old) == setupHash && hash(embedded(old)) == previousPayload, "wrong previous EXE")
				prior := get(os.Getenv(priorName), 64<<20)
				require(hash(prior) == priorHash && bytes.Contains(old, prior), "wrong helper")
				before := setupMenus(g, unpack(embedded(old), kind(embedded(old))))
				changed := 0
				for key, b := range before {
					if !strings.HasPrefix(key, "FrontEnd/") || !strings.HasSuffix(key, ".dds") {
						continue
					}
					file := "Title.dds"
					if key == "FrontEnd/"+menuLogo {
						file = "C5U_Menu.dds"
					} else if strings.Contains(key, "Loading_") && !strings.Contains(key, "_en_") {
						file = "Harbour.dds"
					}
					oldTex := get(filepath.Join(os.Getenv(priorArt), file), 12<<20)
					require(bytes.Equal(b, oldTex) == (prev4 || prev3 && file == "Harbour.dds") && bytes.Contains(prior, oldTex), "wrong old texture %s", key)
					before[key] = oldTex
					if !bytes.Equal(b, oldTex) {
						changed++
					}
				}
				require((prev4 && changed == 0) || (prev3 && changed == 4) || (!prev4 && !prev3 && changed == 28), "texture count")
				deploy(g, before, kind(payload), false, true)
				directory(appFolder(g))
				save(appPath(g), prior)
				save(steamPath(g), prior)
			}
			w := welcomeScreen{Game: g, Files: base, Sum: digest(base), Label: kind(payload), Edition: installerName(blob, payload), loggingOff: true}
			v := w.inspect(g)
			require(v.FoundationCover && !v.Match && !v.LauncherReady && !v.UpdateLauncher && v.Ready && v.Count == 956 && len(v.Features) == 20, "bad preflight %s", v.Error)
			v = w.handle(action{Action: "install-local", Game: g, Stamp: v.Stamp})
			require(v.Match && v.Ready && v.LauncherReady && launcherInstalled(g), "installation failed %s %s", v.Error, v.LaunchNote)
			now := readTree(pathInGame(g))
			require(digest(now) == digest(expected) && w.inspect(g).Match, "bad install")
			require(now["FrontEnd/MainMenu.xml"] == nil && now["FrontEnd/MainMenu.lua"] == nil, "unsafe menu override")
			require(bytes.Contains(now["Mods/Ultimate - Territorial Expansion (v 1)/C5UTerritory.xml"], []byte("Choose next tile")) && !bytes.Contains(now["Mods/Ultimate - Territorial Expansion (v 1)/C5UTerritory.xml"], []byte("Toggle")), "old city controls")
			require(inspectModes(g).FoundationCover, "launcher poster")
			require(choose(g, "standard").Error == "" && original == digest(readTree(filepath.Join(g, "Assets"))), "Standard")
			require(choose(g, "ultimate").Error == "", "Ultimate")
			validateInstalled(g, now)
			require(choose(g, "uninstall").Error == "" && original == digest(readTree(filepath.Join(g, "Assets"))), "failed uninstall")
			t.Log("20 entries, 956 files including 28 native textures, both helpers verified, Standard clean, Ultimate restored, uninstall clean")
		})
	}
}
