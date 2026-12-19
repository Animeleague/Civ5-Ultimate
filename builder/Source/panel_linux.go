//go:build !player

package main

import (
	"fmt"
	"os"
)

func launch(url string)  { fmt.Println(url) }
func openDir(dir string) { fmt.Println("Test open", dir) }
func pickFolder() string { return os.Getenv("TEST_PICK") }
func reportErr(s string) { fmt.Println(s) }
