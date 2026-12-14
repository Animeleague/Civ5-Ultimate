# Foundation Edition playtest record

## Reference build

Admin Studio R6.4.2 with 13 gameplay inputs and Fortress Borders v3, before Trade Fix 1. The offline player archive contains 886 game files. Installation adds five menu files prepared from the local game for a total of 891 on the tested machines. The optional map selection and the user's logging choice are independent of the gameplay fingerprint.

| Check | SHA-256 prefix |
| --- | --- |
| Game DLL | `90D679E5F6EE` |
| TradeLogic.lua | `3E9B6FEA28C1` |
| C5USync.lua | `3743F28A4755` |
| C5UFrontier.lua | `1273C1DF8053` |
| Sync Check PACK identifier | `862651e49755` |

These are comparison aids for a particular build. A matching subset cannot establish that all files match or that a file is safe.

## Live observations

- Fourth and fifth ring city working was observed in a Modern start. Unlocking a ring does not grant ownership.
- In the standard human diplomacy panel some accepted deals completed once, then reappeared when the panel reopened. This affected technology and Open Borders trades. Recheck actual ownership or access before interacting with an old proposal.
- Both players crashed at the end of the first Ancient turn. Their four checked active files matched. One machine also had a 798-file pack in `Assets/Maps/MP_MODSPACK` containing older v10 diplomacy files. The next test progressed after that folder was moved outside the game. Whether the game loaded that copy is unknown.
- A separate Windows Defender download detection is unresolved. The successful game test does not clear this alert.

## Before a wider playtest

1. Review the original installer detection and provenance. Do not ask testers to disable protection or allow a blocked file.
2. Check both machines for older pack descriptors anywhere under Assets. Current duplicate detection checks the DLC directory. A future installer should report other locations and offer reversible backup after explicit confirmation. Preserve unrelated files.
3. Keep both players on the same reviewed build. Start a fresh Ancient game, settle both capitals and finish five turns before introducing optional orders. Record turn numbers and the last action on each PC.
4. Exercise the [march](../studio/Forced%20March%20-%20Test%20Notes.txt), [unit sale](../studio/Arms%20Trading%20-%20Test%20Notes.txt) and [outpost](../studio/Fortress%20Borders%20-%20Test%20Notes.txt) scenarios separately. Test save and reload, a rejected offer, transfer of a captured outpost and adjacent rival settlement.
5. Compare the PACK identifiers and checkpoints on both PCs. If a crash occurs, preserve Lua.log and Database.log before relaunching, together with both matching Sync Check sessions. Never commit real player logs. The examples under Source/Tests/Sync are synthetic.

## Artwork and copy

Use Foundation Edition for the community announcement. The front cover lives in `studio/Source/cover.png`. Retain the 3D concept for reference. Correct its 10 HP caption to 20 HP before reusing the back panel. No public release date is set.
