-- Capital grant 2.5 for Studio R6.2's Starting Gold menu.
-- The host chooses an amount. Each peer reads the shared game options.
local receipt = "[a6fa3cab:capital:paid]"
local function enabled(v)
    return v == true or v == 1
end

local function startingGold()
    local code = 0
    for bit = 0, 16 do
        if enabled(Game.IsOption(string.format("GAMEOPTION_C5UG_%02d", bit))) then
            code = code + 2^bit
        end
    end
    if code == 0 then return 500 end
    if code > 100000 then return 0 end
    return code - 1
end

local function grant(id, fallback)
    if id == nil or id < 0 or id >= GameDefines.MAX_MAJOR_CIVS then return end
    local p = Players[id]
    if not p or p:GetNumCities() ~= 1 or p:GetCitiesLost() ~= 0 then return end
    if not enabled(p:IsAlive()) or enabled(p:IsMinorCiv()) or enabled(p:IsBarbarian()) then return end
    local data = p:GetScriptData() or ""
    if data:find(receipt, 1, true) or data:find("[C5U:starting-gold:paid]", 1, true) then return end

    -- Only recover a missed event on the turn after founding this capital.
    if fallback then
        local city = p:GetCapitalCity()
        if not city or city:GetOriginalOwner() ~= id or
           city:GetGameTurnFounded() ~= Game.GetGameTurn() - 1 then return end
    end

    local amount = startingGold()
    if amount == 0 then return end
    local before = p:GetGold()
    p:ChangeGold(amount)
    if p:GetGold() == before + amount then
        p:SetScriptData((p:GetScriptData() or "") .. receipt)
    end
end

GameEvents.PlayerCityFounded.Add(function(id) grant(id, false) end)
GameEvents.PlayerDoTurn.Add(function(id) grant(id, true) end)
