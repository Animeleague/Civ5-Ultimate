-- Civ V Ultimate | Fortress Borders v3 | DLL-VMC v92
-- Original implementation inspired by preffect and Serp's Outposts.
-- Game events only. Never use local selection or the active player for rules.
local POST,BUILD = GameInfoTypes.IMPROVEMENT_C5U_OUTPOST,GameInfoTypes.BUILD_C5U_OUTPOST
local NONE,LIMIT = -1,5
local MARK = "%[C5UFB1:(%-?%d+):(%d+):(%-?%d+):([%d,]*)%]"
local posts,loaded = {},false
if not POST or not BUILD then print("[C5UFB] Missing database rows") return end

local function live(id)
    local p = id and id >= 0 and Players[id]
    return p and p:IsAlive() and not p:IsBarbarian()
end
local function soldier(u)
    if u and GameInfoTypes.PROMOTION_C5U_RESERVE and u:IsHasPromotion(GameInfoTypes.PROMOTION_C5U_RESERVE) then return false end
    return u and u:IsCombatUnit() and u:GetDomainType() == DomainTypes.DOMAIN_LAND
        and not u:IsEmbarked() and not u:IsCargo() and not u:IsDelayedDeath()
end
local function tell(id,p,msg)
    if live(id) and Players[id]:IsHuman() then
        Players[id]:AddNotification(NotificationTypes.NOTIFICATION_GENERIC,
            msg,"Frontier Outpost",p:GetX(),p:GetY())
    end
end
local function dist(p,x,y)
    return Map.PlotDistance(p:GetX(),p:GetY(),x,y)
end
local function frontier(p)
    for i=0,(GameDefines.MAX_CIV_PLAYERS or GameDefines.MAX_PLAYERS)-1 do
        local pl = Players[i]
        if pl and pl:IsAlive() then
            for city in pl:Cities() do
                if dist(p,city:GetX(),city:GetY()) <= 3 then return false end
            end
        end
    end
    return true
end
local function unclaimed(p)
    if not p or p:GetOwner() ~= NONE or p:IsCity() then return false end
    local imp = p:GetImprovementType()
    return imp ~= POST and imp ~= GameInfoTypes.IMPROVEMENT_BARBARIAN_CAMP
        and imp ~= GameInfoTypes.IMPROVEMENT_GOODY_HUT
end
local function eligible(p)
    return unclaimed(p) and frontier(p)
end
local function candidates(p)
    local ring,seen = {},{}
    for d=0,5 do
        local q = Map.PlotDirection(p:GetX(),p:GetY(),d)
        if eligible(q) then
            local k = q:GetPlotIndex()
            if k ~= p:GetPlotIndex() and not seen[k] then
                ring[#ring+1],seen[k] = k,true
            end
        end
    end
    return ring
end
local function canBuild(id,uid,x,y,build)
    if build ~= BUILD then return true end
    if not live(id) or not Players[id]:IsHuman() then return false end
    local p = Map.GetPlot(x,y)
    return p ~= nil and p:GetImprovementType() == NONE and not p:IsWater()
        and eligible(p) and #candidates(p) > 0
end

-- Persist the specific ring in the centre plot, preserving other script data.
local function save(p,s)
    posts[p:GetPlotIndex()] = s
    local raw = p:GetScriptData() or ""
    local data = raw:gsub(MARK,"")
    if s then
        data = data.."[C5UFB1:"..s.owner..":"..s.empty..":"..s.turn..":"..table.concat(s.ring,",").."]"
    end
    if raw ~= data then p:SetScriptData(data) end
end
local function load()
    if loaded then return end
    loaded = true
    for k=0,Map.GetNumPlots()-1 do
        local p = Map.GetPlotByIndex(k)
        local owner,empty,turn,list = (p:GetScriptData() or ""):match(MARK)
        if owner then
            local s = {owner=tonumber(owner),empty=tonumber(empty),turn=tonumber(turn),ring={}}
            for word in list:gmatch("%d+") do
                local j = tonumber(word)
                if j < Map.GetNumPlots() and j ~= k and #s.ring < 6 then
                    local q = Map.GetPlotByIndex(j)
                    if dist(p,q:GetX(),q:GetY()) == 1 then s.ring[#s.ring+1] = j end
                end
            end
            posts[k] = s
        end
    end
end
local function ordered()
    load()
    local keys = {}
    for k in pairs(posts) do keys[#keys+1] = k end
    table.sort(keys)
    return keys
end
-- A city purchase ID of -1 keeps outpost claims separate from city territory.
local function holds(p,id)
    return not p:IsCity() and p:GetOwner() == id and (id == NONE or p:GetCityPurchaseID() < 0)
end
local function assign(p,id)
    -- Avoid forcing another movement event while resolving a capture.
    p:SetOwner(id,NONE,false,true)
end
local function retire(p,s)
    -- Founding right on the centre already assigned this city's ring in CvCity::init.
    -- Drop the old record without releasing tiles or sending an abandonment notice.
    if p:IsCity() and p:GetOwner()==s.owner then
        save(p,nil)
        return
    end
    if s.owner ~= NONE then
        for _,k in ipairs(s.ring) do
            local q = Map.GetPlotByIndex(k)
            if holds(q,s.owner) then assign(q,NONE) end
        end
    end
    save(p,nil)
    if p:GetImprovementType() == POST and not p:IsCity() then
        p:SetImprovementType(NONE,NONE)
    end
    if holds(p,s.owner) and s.owner ~= NONE then assign(p,NONE) end
    tell(s.owner,p,"Outpost closed. Its remaining claims have been released.")
end
local function valid(p,s)
    if p:GetImprovementType() == POST and holds(p,s.owner) then return true end
    retire(p,s)
    return false
end
local function remaining(s)
    local ring = {}
    for _,k in ipairs(s.ring) do
        if holds(Map.GetPlotByIndex(k),s.owner) then ring[#ring+1] = k end
    end
    return ring
end
local function transfer(p,s,id)
    local old = s.owner
    local ring
    if old ~= NONE then
        ring = remaining(s)
    elseif frontier(p) then
        ring = candidates(p)
    elseif posts[p:GetPlotIndex()] then
        -- A rival may now live two or three tiles away. Reoccupy only
        -- surviving neutral claims of an existing abandoned post.
        ring = {}
        for _,k in ipairs(s.ring) do
            if unclaimed(Map.GetPlotByIndex(k)) then ring[#ring+1] = k end
        end
    else
        return -- Construction still requires the original city clearance.
    end
    s.owner,s.empty,s.turn,s.ring = id,0,Game.GetGameTurn(),ring
    if id == NONE and frontier(p) then s.ring = {} end
    save(p,s)
    assign(p,id)
    for _,k in ipairs(ring) do assign(Map.GetPlotByIndex(k),id) end
    if old ~= NONE then
        tell(old,p,id == NONE and "Five turns without a garrison. Outpost abandoned." or "Your outpost has been captured.")
    end
    if id ~= NONE then
        tell(id,p,"Outpost secured. Keep a land combat unit here. Base upkeep is 5 Gold per turn.")
    end
    print("[C5UFB] turn="..s.turn.." plot="..p:GetPlotIndex().." owner="..id.." ring="..#s.ring)
end
local function built(id,x,y,imp)
    if imp ~= POST or not live(id) then return end
    local p = Map.GetPlot(x,y)
    if not p or p:GetImprovementType() ~= POST or p:GetOwner() ~= NONE then return end
    load()
    if posts[p:GetPlotIndex()] then return end
    transfer(p,{owner=NONE,ring={}},id)
end
local function occupy(p,s,id)
    if not live(id) then return end
    -- Passing through cannot reset abandonment. Check friendly guards on the owner turn.
    if id == s.owner then return end
    if s.owner == NONE or Teams[Players[id]:GetTeam()]:IsAtWar(Players[s.owner]:GetTeam()) then
        transfer(p,s,id)
    end
end
local function moved(id,uid,x,y)
    if not x or not y or x < 0 or y < 0 or not live(id) then return end
    local p = Map.GetPlot(x,y)
    if not p or p:GetImprovementType() ~= POST then return end
    local u = Players[id]:GetUnitByID(uid)
    if not soldier(u) or u:GetX() ~= x or u:GetY() ~= y then return end
    load()
    local s = posts[p:GetPlotIndex()]
    if s and valid(p,s) then occupy(p,s,id) end
end
local function check(p,s,id,turn)
    if not valid(p,s) or s.owner == NONE then return end
    if not live(s.owner) then transfer(p,s,NONE) return end
    if id ~= s.owner or s.turn == turn then return end
    s.turn = turn
    local guard = false
    for i=0,p:GetNumUnits()-1 do
        local u = p:GetUnit(i)
        if soldier(u) then
            local who = u:GetOwner()
            if who == id then guard = true
            else
                occupy(p,s,who)
                if s.owner ~= id then return end
            end
        end
    end
    s.ring = remaining(s)
    s.empty = guard and 0 or s.empty+1
    if s.empty >= LIMIT then transfer(p,s,NONE) return end
    save(p,s)
    if s.empty == 1 then tell(id,p,"No garrison. Send a land combat unit within four more turns.") end
    if s.empty == LIMIT-1 then tell(id,p,"Last chance to garrison this outpost before it becomes neutral.") end
end
local function tick(id)
    for _,k in ipairs(ordered()) do
        if posts[k] then check(Map.GetPlotByIndex(k),posts[k],id,Game.GetGameTurn()) end
    end
end
-- A city site can be tested many times by the AI. Read at most seven
-- plots without changing state or depending on which client has sight.
local function rivalPost(p,id)
    if not p or p:GetImprovementType() ~= POST then return false end
    local owner = p:GetOwner()
    return owner ~= NONE and owner ~= id and holds(p,owner)
end
local function canFound(id,x,y)
    local p = Map.GetPlot(x,y)
    if not p then return true end
    if rivalPost(p,id) then return false end
    for d=0,5 do
        if rivalPost(Map.PlotDirection(x,y,d),id) then return false end
    end
    return true -- Other Civ V restrictions still apply.
end
local function founded(id,x,y)
    for _,k in ipairs(ordered()) do
        local p,s = Map.GetPlotByIndex(k),posts[k]
        -- Only the owner can replace their own outpost by settling nearby.
        -- Neutral ruins still give way to cities as before.
        if s and (s.owner == id or s.owner == NONE) and dist(p,x,y) <= 4 then
            if dist(p,x,y) <= 3 then
                retire(p,s)
            elseif valid(p,s) then
                local keep = {}
                for _,j in ipairs(remaining(s)) do
                    local q = Map.GetPlotByIndex(j)
                    if dist(q,x,y) <= 3 then assign(q,NONE)
                    else keep[#keep+1] = j end
                end
                s.ring = keep
                save(p,s)
            end
        end
    end
end
GameEvents.PlayerCanBuild.Add(canBuild)
GameEvents.BuildFinished.Add(built)
GameEvents.UnitSetXY.Add(moved)
GameEvents.PlayerDoTurn.Add(tick)
GameEvents.PlayerCanFoundCity.Add(canFound)
GameEvents.PlayerCityFounded.Add(founded)
print("[C5UFB] Frontier Outposts ready")
