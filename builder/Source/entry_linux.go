//go:build player

package main

import "os"

func launcherProcess(name string) bool { return os.Getenv("TEST_OPEN_CHOOSER") == name }
