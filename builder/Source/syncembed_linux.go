//go:build player

package main

import "os"

var helper, _ = os.ReadFile(os.Getenv("TEST_HELPER"))
