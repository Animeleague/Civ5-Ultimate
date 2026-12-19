package main

import "os"

func steamRoots() []string { return []string{os.Getenv("TEST_STEAM")} }
func docs() string         { return os.Getenv("TEST_DOCS") }
func playing() bool        { return os.Getenv("TEST_GAME_RUNNING") == "yes" }
func readCache()           { panic("Live check requires Windows") }
