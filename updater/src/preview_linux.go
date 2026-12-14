//go:build linux && preview

package main

import (
	"fmt"
	"os"
)

func main()                     { serve() }
func findGame() string          { return os.Getenv("DEMO") }
func selectGame() string        { return findGame() }
func playing() bool             { return false }
func showInstaller(link string) { fmt.Println(link) }
