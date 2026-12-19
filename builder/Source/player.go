//go:build player && !gamelauncher

package main

import (
	"flag"
	"fmt"
	"os"
)

func pauseOnExit(c int) bool { return false }
func run() {
	defer func() {
		if x := recover(); x != nil {
			reportErr(fmt.Sprint(x))
			panic(x)
		}
	}()

	game := flag.String("game", "", "Optional local Civ V folder")
	restore := flag.Bool("restore", false, "Restore or remove this pack")
	verify := flag.Bool("verify", false, "Check installed files")
	skip := flag.Bool("skip-maps", false, "Skip bundled custom maps")
	flag.Parse()
	require(flag.NArg() == 0 && !(*restore && *verify), "Unknown arguments")
	exe, e := os.Executable()
	check(e)
	data, maps := splitMaps(get(exe, 160<<20))
	if *skip {
		maps = nil
	}
	b := embedded(data)
	require(b != nil, "No pack found in this installer")
	label := kind(b)
	fmt.Println("CIV V   /   Offline installation   /   " + label)
	t := unpack(b, label)
	if !*restore && !*verify {
		runWelcome(t, label, *game, installerName(data, b), maps, testPreset(data, b))
		return
	}
	if *game == "" {
		paths := detectedGames()
		if len(paths) != 1 {
			*game = pickFolder()
			require(*game != "", "No game selected")
		}
	}
	g := locate(*game)
	t = setupMenus(g, t)
	if *verify {
		require(installedPack(g) == pathInGame(g), "Ultimate is disabled in the launcher.")
		checkExpansions(g)
		require(len(extraPacks(g)) == 0, "Another copy of this pack is active")
		validateInstalled(g, t)
		require(len(missingMaps(maps)) == 0, "Some custom maps are missing")
		return
	}
	if *restore {
		validateInstalled(g, t)
		deploy(g, nil, "", true, true)
		fmt.Println(shortcutChanges(g, true))
		steamLink(g, "remove")
		configureAuto(false)
		return
	}
	deploy(g, t, label, false, true)
}
