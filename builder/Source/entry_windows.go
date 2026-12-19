//go:build player

package main

import "strings"

func launcherProcess(name string) bool {
	return hasProcess(func(n string) bool { return strings.EqualFold(n, name) })
}
