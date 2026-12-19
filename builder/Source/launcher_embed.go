//go:build player && !gamelauncher

package main

import _ "embed"

//go:embed launcher.stub
var launcherImage []byte
