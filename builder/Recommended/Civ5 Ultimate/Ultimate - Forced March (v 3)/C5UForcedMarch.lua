-- Civilization V Ultimate | Forced March, test 3 | Brave New World
-- One standalone InGameUIAddin. No database, DLL or UnitPanel.lua replacement.
local COST = 20
local TAG = "C5FMV3"
local log = function(s) print("[C5UFM3] " .. s) end
local function multiplayer()
    local v = Game.IsNetworkMultiPlayer()
    return v == true or v == 1
end
local waiting, waitTime = nil, 0
local button, stack, frame, bound, oldState
local function id(u) return u:GetOwner() .. "/" .. u:GetID() end
local function fieldUnit(u)
    return u and u:GetDomainType() == DomainTypes.DOMAIN_LAND
        and u:IsCombatUnit() and not u:IsEmbarked() and not u:IsCargo()
        and not u:IsDelayedDeath()
end

-- Save alongside the game, separate from unit script data and the gold grant.
-- Clients use the same owner, unit ID and creation turn, even with a different
-- local selection. An empty record is cached to avoid SQL on every UI refresh.
local db,cache = nil,{}
local function keyFor(u)
    return "C5UFM3_" .. u:GetOwner() .. "_" .. u:GetID() .. "_" .. u:GetGameTurnCreated()
end
local function storage()
    if not db then db = Modding.OpenSaveData() end
    return db
end
local function lookup(key)
    if cache[key] == nil then
        local value = storage().GetValue(key)
        cache[key] = value or ""
    end
    return cache[key]
end
local function record(u)
    local key = keyFor(u)
    local ok,value = pcall(lookup,key)
    if not ok then
        if not cache.warned then log("Save read failed " .. tostring(value)); cache.warned=true end
        return nil,nil,"Game save storage unavailable."
    end
    if value == "" then return end
    local t,hp = tostring(value):match("^(%d+):(%d+)$")
    if not t then return nil,nil,"Invalid saved march record." end
    return tonumber(t),tonumber(hp)
end
local function writeRecord(u,value)
    local key = keyFor(u)
    cache[key] = nil
    local ok,result = pcall(function()
        local save = storage()
        save.SetValue(key,value)
        return save.GetValue(key) or ""
    end)
    if not ok or result ~= value then
        log("Save write failed " .. key .. " expected " .. value .. " got " .. tostring(result))
        return false
    end
    cache[key] = value
    return true
end

-- The post-march HP is a one-turn ceiling. Never set HP upwards.
local function settle(u,turn)
    local t,hp = record(u)
    if not t or t >= turn then return end
    if not writeRecord(u,"") then return end
    if t ~= turn-1 or not hp or hp < 1 or u:IsDelayedDeath() then return end
    local gain = u:GetCurrHitPoints() - hp
    if gain > 0 then
        u:ChangeDamage(gain,-1)
        log("Removed " .. gain .. " HP recovery for " .. id(u) .. " at turn " .. turn)
    end
end
local function onTurn(pid)
    local player = Players[pid]
    if not player or not player:IsAlive() or pid < 0 or pid >= GameDefines.MAX_MAJOR_CIVS then return end
    local turn = Game.GetGameTurn()
    for u in player:Units() do settle(u,turn) end
end

-- Only game state here. A remote peer must not depend on its own selected unit.
local function whyNot(u, turn)
    if not fieldUnit(u) then return "Select a land combat unit on land." end
    if GameInfoTypes and GameInfoTypes.PROMOTION_C5U_RESERVE and u:IsHasPromotion(GameInfoTypes.PROMOTION_C5U_RESERVE) then return "Mobilise this unit first." end
    local used,_,problem = record(u)
    if problem then return problem end
    if used == turn then
        return "Already used this turn."
    end
    if u:GetCurrHitPoints() <= COST then return "Requires at least " .. (COST+1) .. " HP." end
    if u:MaxMoves() <= 0 or u:GetMoves() ~= u:MaxMoves() or u:HasMoved()
        or u:IsOutOfAttacks() or u:IsInCombat() or u:IsAttacking()
        or (u.IsMadeAttack and u:IsMadeAttack())
        or (u.GetNumAttacksMade and u:GetNumAttacksMade() > 0) then
        return "Use before moving or attacking."
    end
end

local function apply(u, turn)
    local reason = whyNot(u,turn)
    if reason then
        log("Rejected " .. id(u) .. " turn " .. turn .. " - " .. reason)
        return false,reason
    end
    local moves,damage = u:MaxMoves(),u:GetDamage()
    -- Verify the per-unit order before changing health or movement.
    local stamp = turn .. ":" .. (u:GetCurrHitPoints()-COST)
    if not writeRecord(u,stamp) then
        return false,"Game save did not confirm the march. No HP spent."
    end
    u:ChangeDamage(COST,-1)
    u:SetMoves(2 * moves) -- base game resets remaining moves on the next turn
    local ok = u:GetDamage() == damage+COST and u:GetMoves() == 2*moves
    if not ok then
        u:SetMoves(moves)
        u:SetDamage(damage,-1)
        writeRecord(u,"")
        log("Movement or damage rejected for " .. id(u))
        return false,"This game build did not accept the march."
    end
    log("Applied " .. id(u) .. " turn " .. turn .. " HP " .. u:GetCurrHitPoints()
        .. " movement " .. moves .. " -> " .. u:GetMoves())
    return true
end

-- Network experiment. A stock rename message is addressed to an owned unit.
-- Preserve its existing name *in* the message so reception does not require a
-- local cache. Check the unit identity and the whole name before consuming it.
-- The checksum rejects accidental matches. It is not an authentication scheme.
local function packet(u,turn,original)
    local s = id(u) .. "/" .. u:GetGameTurnCreated() .. "/" .. turn .. "/" .. original
    local h = 137
    for i=1,#s do h = (h*131 + s:byte(i)) % 65521 end
    return TAG .. turn .. "T" .. h .. "Z" .. original
end
local function receive(u)
    local raw = u:GetNameNoDesc() or ""
    if raw:sub(1,#TAG) ~= TAG then return end
    local t,original = raw:match("^C5FMV3(%d+)T%d+Z(.*)$")
    if not t or #t > 8 or raw ~= packet(u,tonumber(t),original) then return end
    local turn = tonumber(t)
    u:SetName(original)
    if waiting == id(u) then waiting = nil end
    if (u:GetNameNoDesc() or "") ~= original then
        log("Could not restore unit name for " .. id(u))
        return
    end
    if turn == Game.GetGameTurn() and Players[u:GetOwner()]:IsTurnActive() then
        local ok,reason = apply(u,turn)
        if not ok and u:GetOwner() == Game.GetActivePlayer() then
            Events.GameplayAlertMessage("Forced March - " .. reason)
        end
    else
        log("Discarded stale order for " .. id(u))
    end
end
local scanning = false
local function poll()
    if not multiplayer() or scanning then return end
    scanning = true
    local ok,err = pcall(function()
        for pid=0,GameDefines.MAX_MAJOR_CIVS-1 do
            local player = Players[pid]
            if player and player:IsAlive() and player:IsHuman() then
                for unit in player:Units() do
                    if unit:HasName() then receive(unit) end
                end
            end
        end
    end)
    scanning = false
    if not ok then log("Order check failed - " .. tostring(err)) end
end

local function selected()
    local p = Game.GetActivePlayer()
    local u = UI.GetHeadSelectedUnit()
    if p >= 0 and u and u:GetOwner() == p and fieldUnit(u) then return u end
end
local function unavailable(u)
    if not Players[u:GetOwner()]:IsTurnActive() then return "Wait for your turn." end
    if waiting then return "Waiting for the previous order." end
    if multiplayer() and not Network.SendRenameUnit then return "Network command unavailable." end
    if multiplayer() and #(u:GetNameNoDesc() or "") > 63 then return "Unit name too long for this test." end
    return whyNot(u,Game.GetGameTurn())
end
local function order(u)
    local reason = unavailable(u)
    if reason then return false,reason end
    local turn = Game.GetGameTurn()
    if not multiplayer() then return apply(u,turn) end
    local name = u:GetNameNoDesc() or ""
    if name:match("^C5FMV3%d+T%d+Z") then return false,"Order already pending." end
    waiting,waitTime = id(u),0
    log("Sending " .. waiting .. " turn " .. turn)
    local ok,result = pcall(Network.SendRenameUnit,u:GetID(),packet(u,turn,name))
    if not ok or result == false then waiting = nil; return false,"Could not send order." end
    -- Never spend HP locally on send. Even the sender waits for the game echo.
    poll()
    return true
end

local refresh
local function invoke(fromButton)
    local u = selected()
    if not u or (fromButton and bound ~= id(u)) then return false end
    local ok,reason = order(u)
    if not ok then Events.GameplayAlertMessage("Forced March - " .. reason) end
    refresh()
    return true
end
local title = "[COLOR_POSITIVE_TEXT]Forced March[ENDCOLOR]"
local hotkey = "(Ctrl+Shift+M)"
local function helpText(reason)
    local text = "Double movement this turn for [COLOR_NEGATIVE_TEXT]" .. COST .. " HP[ENDCOLOR]."
        .. "[NEWLINE]Use once before moving or attacking. You can still attack."
        .. "[NEWLINE]Next turn starts at no more than your HP after marching."
    if reason then text = text .. "[NEWLINE][COLOR_WARNING_TEXT]" .. reason .. "[ENDCOLOR]" end
    return text
end
-- This table is shared with Attack and the other stock actions. Only edit
-- it on our own hover. Replace all three fields even after a disabled action.
local nativeTip = false
local function bindTip()
    local tip = {}
    TTManager:GetTypeControlTable("TypeUnitAction",tip)
    assert(tip.UnitActionText and tip.UnitActionHotKey and tip.UnitActionHelp and tip.UnitActionMouseover)
    button:SetToolTipCallback(function()
        local u = selected()
        local reason = "Select a land combat unit on land."
        if u and bound == id(u) then reason = unavailable(u) end
        tip.UnitActionText:SetText(title)
        tip.UnitActionHotKey:SetText(hotkey)
        tip.UnitActionHelp:SetText(helpText(reason))
        local box = tip.UnitActionMouseover
        box:DoAutoSize()
        local size = box:GetSize()
        if size.x < 350 then box:SetSizeVal(350,size.y) end
    end)
end
local function attach()
    local root = "/InGame/WorldView/UnitPanel"
    local panel = ContextPtr:LookUpControl(root)
    if not panel then return false end
    local parent = ContextPtr:LookUpControl(root .. "/PrimaryStack")
    if not parent then parent = panel:LookUpControl("PrimaryStack") end
    if not parent then return false end
    local instance = {}
    panel:BuildInstanceForControl("UnitAction",instance,parent)
    if not instance.UnitActionButton then return false end
    button,stack = instance.UnitActionButton,parent
    frame = ContextPtr:LookUpControl(root .. "/PrimaryStretchy")
    button:SetHide(true)
    button:RegisterCallback(Mouse.eLClick,function() invoke(true) end)
    nativeTip = pcall(bindTip)
    if not nativeTip then log("Using plain text tooltip") end
    if instance.UnitActionIcon then
        local ok = pcall(function()
            include("IconSupport")
            local promo = GameInfo.UnitPromotions["PROMOTION_MOBILITY"]
                or GameInfo.UnitPromotions["PROMOTION_LOGISTICS"]
            local small = OptionsManager.GetSmallUIAssets() and not UI.IsTouchScreenEnabled()
            if promo then IconHookup(promo.PortraitIndex,small and 45 or 64,promo.IconAtlas,instance.UnitActionIcon) end
        end)
        if not ok then log("Action icon unavailable") end
    end
    log("Unit panel button attached")
    return true
end
local function render()
    if not button then return end
    local u = selected()
    local reason = u and unavailable(u)
    local key = u and (id(u) .. ":" .. (reason or "ready")) or "hidden"
    if key == oldState then return end
    oldState = key
    bound = u and id(u) or nil
    local before = stack:GetSize().y
    button:SetHide(not u)
    if u then
        button:SetDisabled(reason ~= nil)
        button:SetAlpha(reason and 0.45 or 1)
        if not nativeTip then
            button:SetToolTipString(title .. "  " .. hotkey .. "[NEWLINE]" .. helpText(reason))
        end
    end
    stack:CalculateSize()
    stack:ReprocessAnchoring()
    if frame and stack:GetSize().y ~= before then
        local size = frame:GetSize()
        frame:SetSizeVal(size.x,size.y + stack:GetSize().y - before)
    end
end
local fault,tries = false,0
refresh = function()
    if fault then return end
    local ok,err = pcall(render)
    if not ok then
        fault = true
        if button then pcall(function() button:SetHide(true) end) end
        log("Panel issue - use Ctrl+Shift+M. " .. tostring(err))
    end
end
local function dirty()
    poll()
    refresh()
end
local function connect()
    if button or tries >= 3 then return end
    tries = tries+1
    local ok,attached = pcall(attach)
    if not ok or not attached then
        log("Waiting for stock unit panel. Shortcut Ctrl+Shift+M. " .. tostring(attached))
    end
end
local seconds = 0
local function tick(dt)
    if waiting then
        waitTime = waitTime + dt
        if waitTime > 6 then
            log("No echo for " .. waiting)
            waiting = nil
            Events.GameplayAlertMessage("Forced March - no confirmation. Check unit HP before retrying.")
        end
    end
    seconds = seconds + dt
    if seconds >= 0.5 then
        seconds = 0
        if selected() and not button then connect() end
        dirty()
    end
end
local function shortcut(msg,key)
    if msg == KeyEvents.KeyDown and key == Keys.M and UIManager:GetControl()
        and UIManager:GetShift() and not UI.IsCityScreenUp() then return invoke(false) end
    return false
end
GameEvents.PlayerDoTurn.Add(onTurn)
ContextPtr:SetInputHandler(shortcut)
ContextPtr:SetUpdate(tick)
Events.SerialEventUnitInfoDirty.Add(dirty)
Events.UnitSelectionChanged.Add(refresh)
Events.GameplaySetActivePlayer.Add(refresh)
if Events.LoadScreenClose then
    Events.LoadScreenClose.Add(function() connect(); dirty() end)
end
log("Loaded. Network mode " .. tostring(multiplayer()))
