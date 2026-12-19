# Ultimate Civ5 Builder

Build a custom Civilization V multiplayer pack and give your group one Windows installer. Start with **Civ5 Ultimate**, our recommended pack, or choose your own combination.

**100 mods and 50 maps**, plus a separate Atlas collection of geographical map scripts. You can also import local maps and mods downloaded through Steam Workshop.

## Host a game

1. [Build Ultimate Civ5 Builder](builder/Source/Build.txt) and run `Ultimate Civ5 Builder.exe` on Windows. This repository contains the source for **7.0 Test 14**. Compiled installers stay out of Git.
2. Start with the **20 trusted mods and 10 recommended maps** selected on a fresh launch. The recommended group controls affect only those mods. The required DLL stays ticked. Extras are individual choices.
3. On **Maps**, use **Select all** or **Deselect all** for the entire map list, including entries hidden by a search. Review any Lua scripts you import.
4. Click **Check selection**, then **Build player installer**. Keep the Admin folder with your build records. Give each player the same `Civ5-Pack-Setup.exe` once you have checked compatibility and sharing permissions.

Players need Civilization V on Windows with Gods & Kings and Brave New World for the recommended pack. Check any additional requirements for your chosen mods. Compare the pack and map codes before starting a new game. Keep the original installer for existing saves.

## Guides and development

- [Builder quick start](builder/START-HERE.txt) and [Civ5 Ultimate gameplay guide](builder/Guides/Player-Guide.txt)
- [Optional mod settings](builder/Guides/Options.txt) and [map descriptions and credits](builder/Guides/Worlds.txt)
- [Source, build instructions and tests](builder/Source/Build.txt)

Pull requests are welcome. Include the change, the reason for it and the checks you ran. Keep real logs, player data, save files and installers out of commits.

## Playtest status

Test 14 is a development build. Automated checks cover pack generation, map selection and simulated installation and restoration. Windows gameplay and live multiplayer still need testing. The earlier Foundation playtest recorded an unresolved Defender alert on a player download. Investigate blocked files before distributing builds.

## Earlier releases

The [original Foundation Edition](docs/Foundation-README.md) and Admin Studio R6.4.2 are preserved under [studio](studio/). The older [playtest notes](docs/Playtesting.md) and scripts under `tools/` apply to that version. The experimental trade fix remains separate.

An unofficial fan project by Mike Towers and Animeleague. See [credits](builder/Credits.txt), [third-party notices](builder/Notices) and [the original licences](studio/Licences.txt). Each component retains its own terms. Check rights before redistributing third-party files or publishing a pack.
