//go:build player

package main

import (
	"fmt"
	"os"
)

func showInstaller(url string) { fmt.Println(url) }
func pickFolder() string       { return os.Getenv("TEST_PICK") }
func reportErr(s string)       { fmt.Println(s) }

func openCopies() { fmt.Println(archiveFolder()) }
