//go:build player

package main

import (
	"fmt"
	"os"
)

func showScreen(url string, launcher bool) { fmt.Println(url) }
func pickFolder() string                   { return os.Getenv("TEST_PICK") }
func reportErr(s string)                   { fmt.Println(s) }

func openCopies() { fmt.Println(archiveFolder()) }
