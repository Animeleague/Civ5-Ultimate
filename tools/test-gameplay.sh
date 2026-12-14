#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../studio/Source"
lua51=${LUA51:-lua5.1}
gold=${LUA_GOLD:-texlua}
"$gold" TestGold.lua
for name in a b gold hp miss base; do
    slot=1
    if [ "$name" = a ]; then slot=0; fi
    "$lua51" Tests/SyncSample.lua "$slot" "$name" | diff -u "Tests/Sync/$name.log" -
done
echo "PASS six simulated Sync Check sessions"
cd Tests
"$lua51" ArmsTrading.lua "../../Mods/Ultimate - Arms Trading (v 1)/C5UArms.lua"
"$lua51" ForcedMarch.lua "../../Mods/Ultimate - Forced March (v 3)/C5UForcedMarch.lua"
"$lua51" RunFrontier.lua "../../Mods/Ultimate - Fortress Borders (v 3)/C5UFrontier.lua"
if [ -f TradePanel.lua ]; then
    trade="../../Mods/Civilization IV Diplomatic Features (v 11)/LUA/TradeLogic.lua"
    "$lua51" TradePanel.lua "$trade"
    "$lua51" TradePanel.lua "$trade" reopen
fi
