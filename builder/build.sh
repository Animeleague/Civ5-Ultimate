#!/usr/bin/env bash
# Run from any directory. Keep the release folder together after compilation.
set -euo pipefail
cd "$(dirname "$0")/Source"
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
build_windows() {
    go build -buildvcs=false -trimpath -ldflags="-H windowsgui -s -w -buildid=" "$@"
}
(cd Recorder && build_windows -o ../recorder.stub syncagent.go syncpaths.go syncpaths_windows.go host_windows.go recorder.go synccompare.go)
build_windows -overlay=player-overlay.json -tags 'player gamelauncher' -o launcher.stub .
build_windows -overlay=player-overlay.json -tags player -o player.stub .
build_windows -o '../Ultimate Civ5 Builder.exe' .
