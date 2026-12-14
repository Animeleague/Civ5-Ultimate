# Trade Fix 1 development archive

This experimental change concerns human diplomacy. The original playtest branch uses TradeLogic.lua beginning with SHA-256 `3E9B6FEA28C1`. This branch uses `D436E3C089C8`. Keep the [two-player checklist](../studio/Trade%20Fix%201%20-%20Test%20Notes.txt) for a future test. The separate Defender alert remains unresolved. Leave blocked downloads removed.

## Reproduce the data for source review

The original [source notes](src/README.txt) describe the historical bundle. Git omits its generated content.zip. With Python 3.9 or later, run the following from the repository root against a trusted local copy of the original manual data archive or the corresponding offline player build.

```sh
python3 updater/prepare.py /path/to/Civ5-Trade-Fix1-Manual-Update.zip
```

The script reads the ZIP data without executing the input. It checks the reconstructed archive against the SHA-256 recorded in [versions.go](src/versions.go) before writing the ignored file that Go embeds. Different compression libraries can produce different bytes. Keep the recorded hash intact. The hash identifies a historical build and does not establish safety.

The final interface is in `src`. The earlier native window source is in `history/native_windows.go.txt` for comparison. The integration tests require disposable v2 and v3 fixtures outside Git.

## Rollback reference

[Civ5-Outposts-v3-Rollback.zip](Civ5-Outposts-v3-Rollback.zip) contains the original diplomacy manifest, TradeLogic.lua, C5USync.lua and instructions. It is specific to the 13-mod Trade Fix 1 build. Preserve backups and game logs separately. The rollback does not resolve or explain any security alert.
