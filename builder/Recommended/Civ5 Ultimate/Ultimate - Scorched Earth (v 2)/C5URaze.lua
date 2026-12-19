-- Civ V Ultimate | Scorched Earth 2 | DLL-VMC 92
-- No UI/selection tests or per-frame game writes. The capture screen,
-- orders, population loss, interruption and destruction remain native.
local MAX=GameDefines.MAX_MAJOR_CIVS
local LIMIT=GameDefines.MAX_CIV_PLAYERS or GameDefines.MAX_PLAYERS
local DOM=GameInfoTypes.VICTORY_DOMINATION or GameInfo.Victories.VICTORY_DOMINATION.ID
local function yes(v) return v==true or v==1 end
local function log(s) print("[C5URC1] "..s) end
local function off() return yes(Game.IsOption("GAMEOPTION_NO_CITY_RAZING")) end
local function enabled() return yes(Game.IsVictoryValid(DOM)) end
local function major(i) return i and i>=0 and i<MAX end
-- Only major originals enter the Domination ledger, even after a city-state falls.
local function original(c)
    if c and yes(c:IsOriginalCapital()) then
        local i=c:GetOriginalOwner()
        if major(i) then return i end
    end
end
local store
local function db()
    if not store then store=Modding.OpenSaveData() end
    return store
end
local function key(i) return "C5URC1_"..i end
local function get(i)
    local v=db().GetValue(key(i))
    return (v and tostring(v)) or ""
end
local function put(i,v)
    db().SetValue(key(i),v)
    assert(get(i)==v,"Save write failed")
end
local function identity(c)
    return table.concat({c:GetX(),c:GetY(),c:GetGameTurnFounded()},":")
end
-- The final standing original capital must remain a victory target.
-- Count other capitals already burning as committed to destruction.
local function another(exclude)
    for i=0,MAX-1 do
        local p=Players[i]
        if p and p:IsAlive() then
            for c in p:Cities() do
                local who=original(c)
                if who and who~=exclude and not yes(c:IsRazing()) and get(who)~="gone" then return true end
            end
        end
    end
    return false
end
local function allowed(i,id)
    if not major(i) or off() then return false end
    local p=Players[i]
    if not p or not p:IsAlive() then return false end
    local c=p:GetCityByID(id)
    if not c or c:GetOwner()~=i then return false end
    local founder=c:GetOriginalOwner()
    if not founder or founder<0 or founder==i or founder>=LIMIT then return false end
    if not yes(c:IsOriginalCapital()) then return false end
    -- Capturing its sole city can already have eliminated the city-state.
    -- Check the founder's identity, never its survival or the previous owner.
    if not major(founder) then
        local minor=Players[founder]
        return minor~=nil and yes(minor:IsMinorCiv())
    end
    local who=founder
    if not enabled() or get(who)=="gone" then return true end
    return another(who)
end
-- PlayerCanRaze is a positive override. False leaves normal rules intact.
GameEvents.PlayerCanRaze.Add(function(i,id)
    local ok,answer=pcall(allowed,i,id)
    if not ok then log("Order error permission "..tostring(answer));return false end
    return answer
end)
-- The DLL fires PlayerDoTurn before the city's razing tick. Persist its
-- identity here, never on a permission query or a local UI event.
local function observe(i)
    if not major(i) or off() or not enabled() then return end
    local p=Players[i]
    if not p or not p:IsAlive() then return end
    for c in p:Cities() do
        if yes(c:IsRazing()) then
            local who=original(c)
            if who and who~=i and c:GetOwner()==i then
                local stamp=identity(c)
                local old=get(who)
                if old~="gone" and old~=stamp then
                    put(who,stamp)
                    log("Started "..Game.GetGameTurn().." "..who.." "..i)
                end
            end
        end
    end
end
-- A recapture preserves founding turn. A settlement on the ruins is new.
-- Once a capital is gone, the retired objective stays retired after reload.
local function reconcile()
    local retired,any={},false
    for i=0,MAX-1 do
        local v=get(i)
        if v~="" and v~="gone" then
            local x,y,t=v:match("^(%d+):(%d+):(%-?%d+)$")
            assert(x and y and t,"Invalid record for capital "..i)
            local plot=assert(Map.GetPlot(tonumber(x),tonumber(y)),"Missing capital plot")
            local c=plot:GetPlotCity()
            if not c or identity(c)~=v then
                put(i,"gone")
                log("Removed "..Game.GetGameTurn().." "..i)
                v="gone"
            elseif not yes(c:IsRazing()) or original(c)~=i then
                put(i,"")
                log("Stopped "..Game.GetGameTurn().." "..i)
            end
        end
        if v=="gone" then retired[i]=true;any=true end
    end
    if any then return retired end
end
local function victory()
    if off() or not enabled() or Game.GetWinner()~=-1 or Game.GetVictory()~=-1 then return end
    if Game.GetGameState()~=GameplayGameStateTypes.GAMESTATE_ON then return end
    local retired=reconcile()
    if not retired then return end
    local team,total=nil,0
    for i=0,LIMIT-1 do
        local p=Players[i]
        if p and p:IsAlive() then
            for c in p:Cities() do
                local who=original(c)
                if who and not retired[who] then
                    -- A surviving objective held by a city-state blocks a
                    -- major-team win. A burning city still counts in full.
                    if not major(i) or p:GetTeam()<0 then return end
                    if team and team~=p:GetTeam() then return end
                    team=p:GetTeam()
                    total=total+1
                end
            end
        end
    end
    if team and total>0 then
        log("Domination "..Game.GetGameTurn().." "..team.." "..total)
        Game.SetWinner(team,DOM)
    end
end
local function guard(fn)
    return function(...)
        local ok,err=pcall(fn,...)
        if not ok then log("Order error "..tostring(err)) end
    end
end
GameEvents.PlayerDoTurn.Add(guard(observe))
GameEvents.GameCoreTestVictory.Add(guard(victory))
log("Loaded")
