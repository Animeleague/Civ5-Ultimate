# Civilization V Ultimate — Foundation Edition

> **Trade Fix 1 experiment** · For the original playtest, switch to [main](https://github.com/Animeleague/Civ5-Ultimate/tree/main). This branch includes the [trade panel test plan](studio/Trade%20Fix%201%20-%20Test%20Notes.txt) and [updater sources and rollback](updater/README.md). Distribution remains on hold.

An unofficial multiplayer expansion for Civilization V on Windows with Gods & Kings and Brave New World. This private repository holds the thirteen gameplay inputs, Admin Studio R6.4.2, player setup, Sync Check, artwork and test fixtures.

![Foundation Edition box concept](docs/Civ5-Foundation-3D.png)

The original box mock-up shows an earlier Forced March cost. The current cost is **20 HP**.

## Playtest status

- **main** preserves the Outposts v3 playtest with the original diplomacy screen. Some test builds were labelled Growth & Empire or Multiplayer pack. A display label does not identify a build.
- **experiment/trade-fix-1** isolates an attempt to stop completed human trades reappearing as pending offers. Keep this separate until two players have tested the fix.
- **Distribution is on hold.** Windows Defender blocked a player installer during a download. The detection is unresolved. Keep blocked files removed and investigate before distributing any executable. No compiled installers are tracked.

## Gameplay

| Area | Included features |
| --- | --- |
| Opening | Convenient Start, Starting Scout and Starting Gold. The default grant is 500 extra gold when a major civilisation founds its first city. |
| Growth | More Luxuries, Strategic Buildings, Unique Policy Buildings, Colonists and Pioneers, and Extended City Radius. Civil Service unlocks ring four and Railroad unlocks ring five. |
| Frontiers | Fortress Borders v3 gives garrisoned outposts territorial claims. Forced March v3 doubles eligible land-unit movement for one turn at a cost of 20 HP. |
| Diplomacy | Arms Trading lets human players agree a price for a unit in the buyer’s territory. Civilisation IV Diplomatic Features v11 adds technology and map trading, vassalage and capitulation. |
| Shared core | Various Mod Components v92 supplies the single game DLL. Manual tile selection is excluded. |

## Development

1. Start with [the playtest notes](docs/Playtesting.md) and [the bundled licences](studio/Licences.txt). Treat the repository as private pending an attribution and redistribution review of the included third-party components.
2. Run `python3 tools/verify.py` from the project root to validate all thirteen inputs. Run `bash tools/test-gameplay.sh` with Lua 5.1 and texlua on PATH. Set LUA51 or LUA_GOLD to absolute interpreter paths if needed.
3. Read [the build instructions](studio/Source/Build.txt). Run the build from `studio/Source`. The recorder and player stubs are generated in that order before compiling Admin Studio. The admin Go tests also require the generated player stub.
4. For a local developer build, use `studio/Mods` as the input directory. Nine mods are editable folders, including all three new unit and outpost features. Four bundled dependencies are individual ZIP inputs that Studio reads directly. Avoid keeping an extracted duplicate beside its ZIP. The optional historical profile generator assumes unpacked reference sources and a separate original archive.
5. For acceptance testing see [the player and admin guide](studio/Start%20here.txt). Keep real session logs, saved games, local builds and crash dumps outside Git.

The Lua tests simulate game events. A passing run does not establish live multiplayer compatibility. Retain original author credits and licence terms. No blanket licence is granted for the combined pack.
