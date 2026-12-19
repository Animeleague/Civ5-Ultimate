//go:build player && gamelauncher

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var launcherImage []byte

func pauseOnExit(int) bool { return false }
func run() {
	defer func() {
		if x := recover(); x != nil {
			reportErr(fmt.Sprint(x))
			panic(x)
		}
	}()
	p, e := os.Executable()
	check(e)
	g := validGame(filepath.Dir(filepath.Dir(p)))
	viaSteam := strings.EqualFold(p, steamPath(g))
	require(viaSteam || strings.EqualFold(p, appPath(g)), "Run the launcher from your Civilization V installation.")
	args := verifyTarget(g, os.Args[1:])
	if done := useTicket(g, args); done != nil {
		check(<-done)
		return
	}
	if len(args) > 0 && ((!exists(pathInGame(g)) && !exists(parkedPack(g))) || (viaSteam && !chooserAvailable(g))) {
		defaultGame(g, args)
		return
	}
	if exists(parkedPack(g)) && !pending(g) {
		withPackLock(g, func() { require(!pending(g), "Steam is starting."); setMode(g, inspectModes(g), true, func() {}) })
	}
	runScreen(nil, "", g, "", nil, false, true)
}
