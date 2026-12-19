@echo off
setlocal
pushd "%~dp0Source" || exit /b 1
set "GOOS=windows"
set "GOARCH=amd64"
set "CGO_ENABLED=0"
set "FLAGS=-buildvcs=false -trimpath"
cd Recorder || goto failed
go build %FLAGS% -ldflags="-H windowsgui -s -w -buildid=" -o ..\recorder.stub syncagent.go syncpaths.go syncpaths_windows.go host_windows.go recorder.go synccompare.go || goto failed
cd .. || goto failed
go build %FLAGS% -ldflags="-H windowsgui -s -w -buildid=" -overlay=player-overlay.json -tags "player gamelauncher" -o launcher.stub . || goto failed
go build %FLAGS% -ldflags="-H windowsgui -s -w -buildid=" -overlay=player-overlay.json -tags player -o player.stub . || goto failed
go build %FLAGS% -ldflags="-H windowsgui -s -w -buildid=" -o "..\Ultimate Civ5 Builder.exe" . || goto failed
popd
echo Built Ultimate Civ5 Builder.exe
exit /b 0
:failed
popd
exit /b 1
