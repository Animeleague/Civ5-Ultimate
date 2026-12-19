//go:build player

package main

import (
	"os"

	"strings"
)

func steamPlay() {
	if os.Getenv("TEST_STEAM_FAIL") != "" {
		panic("Steam unavailable")
	}
	if p := os.Getenv("TEST_STEAM_LOG"); p != "" {
		save(p, []byte("steam://rungameid/8930"))
	}
}
func runGame(g string, args []string) <-chan error {
	if os.Getenv("TEST_GAME_FAIL") == "yes" {
		panic("start failed")
	}
	if p := os.Getenv("TEST_COMMAND_LOG"); p != "" {
		save(p, []byte(strings.Join(args, "|")))
	}
	c := make(chan error, 1)
	c <- nil
	return c
}
func openLauncherFolder(g string) {}
func menuLocations() (string, string, string) {
	return os.Getenv("TEST_MENU"), os.Getenv("TEST_PROGRAMS"), os.Getenv("TEST_STARTUP")
}
func refreshLinks(dir string)  {}
func desktopRoot() string      { return os.Getenv("TEST_DESKTOP") }
func writeLink(g, dest string) { save(dest, []byte(appPath(g))) }
func readLink(p string) (string, string) {
	target, args, _ := strings.Cut(string(get(p, 1<<20)), "\n")
	return target, args
}
func moveLink(src, dst string) error {
	if err := os.Link(src, dst); err != nil {
		return err
	}
	return os.Remove(src)
}
func steamRunning() bool { return os.Getenv("TEST_STEAM_RUNNING") == "yes" }
