Civ V Ultimate • Growth & Empire • Trade Fix 1
Windows 64-bit standalone updater for the existing 13-mod pack with Outposts v2 or v3.

Close the game on both PCs. Use Install update on each PC. The updater checks
the pack, stages the update and verifies both the backup and the result.
Run the updater again and choose Restore previous setup to undo the change.
Backups are kept under Civ5PackBackups/Trade-Fix-1 in the game directory.
The only live folders replaced are Assets/DLC/MP_MODSPACK/Mods and Override.
Saves, logging settings, the existing game DLL and startup tasks are untouched.

The window uses Edge or the default browser with a temporary loopback server
on this PC. Finish or Cancel stops the server. Closing the window directly
allows the idle timeout to stop it after about three minutes. No remote
content is required. The build is unsigned. Do not override security alerts.

Build on Windows using Go 1.27.5 with the standard library from this folder
    go build -buildvcs=false -trimpath -ldflags="-H windowsgui" -o Civ5-Trade-Fix1-Setup.exe .

The source includes the artwork and content.zip used in this build.
Integration tests require separate unmodified MP_MODSPACK fixtures in
../cases/v2 and ../cases/v3. The Linux preview build uses a disposable copy
of a game directory specified by DEMO and has no running-game guard.
Never point that test build at a live game. The Windows build uses Steam
discovery, the Windows folder picker and the running-game check.
