-- Civ V Ultimate | Sync Check 2. Read-only, no database or game state writes.
-- One checkpoint per game turn, at the first living human's PlayerDoTurn.
-- Keep local slot out of the values being compared. Never log names or chat.
if not (Game.IsNetworkMultiPlayer() == true or Game.IsNetworkMultiPlayer() == 1) then return end
local hasGold = "@GOLD@" == "true"
local hasEmergency = "@EMERGENCY@" == "true"
local war=GameInfoTypes and GameInfoTypes.BUILDING_C5U_WAR_ECONOMY
local territory="@TERRITORY@"=="true"
local abandon="@ABANDON@"=="true"
local reserve=GameInfoTypes and GameInfoTypes.PROMOTION_C5U_RESERVE
local tag="[C5US1] "
local last,world,stage=nil,nil,"start"
local function emit(s) print(tag..s) end
local function flag(x) return (x==true or x==1) and 1 or 0 end
local function fold(h,n) return (h*65599+n+101)%2147483629 end
local function hash(s)
    local h=1
    for i=1,#s do h=fold(h,s:byte(i)) end
    return h
end
local function fingerprint()
    local x,y=Map.GetGridSize()
    local h=fold(fold(x,y),Game.GetStartTurn())
    for n=0,Map.GetNumPlots()-1 do
        local q=Map.GetPlotByIndex(n)
        h=fold(h,q:GetTerrainType()*8+q:GetPlotType())
    end
    for i=0,GameDefines.MAX_MAJOR_CIVS-1 do
        local p=Players[i]
        if p and p:IsAlive() then h=fold(fold(h,i),p:GetCivilizationType()) end
    end
    return h
end
local function first()
    for i=0,GameDefines.MAX_MAJOR_CIVS-1 do
        local p=Players[i]
        if p and p:IsAlive() and p:IsHuman() then return i end
    end
end
local function checkpoint(id)
    local t=Game.GetGameTurn()
    if last==t or first()~=id then return end
    last=t
    stage="map"
    world=world or fingerprint()
    local count,sum=0,0
    local function row(key,...)
        local line=key.." "..table.concat({...}," ")
        count=count+1
        sum=(sum+hash(line))%2147483629
        emit("D "..line)
    end
    emit("B "..t.." "..Game.GetActivePlayer().." "..world.." "..id.." "..flag(Game.IsNetworkMultiPlayer()))
    stage="storage"
    local storage=Modding and Modding.OpenSaveData and Modding.OpenSaveData()
    local function saved(k)
        if not storage then return -1 end
        local v=storage.GetValue(k)
        if v==nil or v=="" then return 0 end
        return hash(tostring(v))
    end
    if hasEmergency then
        local endTurn=storage and tonumber((storage.GetValue("C5UEP1_ModernTurn")))
        row("Emergency",endTurn or -1)
    end
    if storage then
        for who=0,GameDefines.MAX_MAJOR_CIVS-1 do
            local v=saved("C5URC1_"..who)
            if v~=0 then row("CapitalRecord/"..who,v) end
        end
    end
    local code=0
    for i=0,16 do
        if hasGold and flag(Game.IsOption(string.format("GAMEOPTION_C5UG_%02d",i)))==1 then code=code+2^i end
    end
    row("Gold",not hasGold and -1 or code==0 and 500 or (code>100000 and 0 or code-1))
    for i=0,GameDefines.MAX_MAJOR_CIVS-1 do
        local p=Players[i]
        if p and p:IsAlive() then
            stage="diplomacy"
            local team=p:GetTeam()
            local tm=Teams[team]
            local wars=0
            for j=0,GameDefines.MAX_MAJOR_CIVS-1 do
                local q=Players[j]
                if q and q:IsAlive() and team~=q:GetTeam() and tm:IsAtWar(q:GetTeam()) then wars=fold(wars,j) end
            end
            row("Diplomacy/"..i,team,tm.GetMaster and tm:GetMaster() or -1,wars,flag(p:IsHuman()))
            if p:IsHuman() then
                stage="treasury"
                local paid=hasGold and (p:GetScriptData() or ""):find("[a6fa3cab:capital:paid]",1,true)
                row("Player/"..i,p:GetGold(),p.GetImprovementGoldMaintenance and p:GetImprovementGoldMaintenance() or -1,paid and 1 or 0,
                    saved("C5UArms1_S"..i),p:GetNumCities(),p:GetNumUnits())
                if hasEmergency then
                    local counts=storage and storage.GetValue("C5UEP2_Empire_"..i)
                    local draft,fund=tostring(counts or "0:0"):match("^(%d+):(%d+)$")
                    row("Powers/"..i,tonumber(draft) or -1,tonumber(fund) or -1)
                end
                if war and war>=0 then row("WarEconomy/"..i,saved("C5UWE1_"..i)) end
                stage="units"
                if reserve then
                    local support=0
                    for j=0,13 do
                        if p:HasPolicy(GameInfoTypes["POLICY_C5U_RESERVE_"..j]) then support=support+2^j end
                    end
                    row("ReserveUpkeep/"..i,support,p:CalculateUnitCost())
                end
                for u in p:Units() do
                    if not u:IsDelayedDeath() then
                        local uid=u:GetID()
                        local born=u:GetGameTurnCreated()
                        if reserve and u:IsHasPromotion(reserve) then
                            row("Reserve/"..i.."/"..uid,saved("C5UR1_"..i.."_"..uid.."_"..born))
                        end
                        row("Unit/"..i.."/"..uid,u:GetUnitType(),u:GetOwner(),u:GetX(),u:GetY(),
                            u:GetCurrHitPoints(),u:GetMoves(),born,u:GetExperience(),u:GetLevel(),
                            saved("C5UFM3_"..i.."_"..uid.."_"..born))
                    end
                end
                stage="cities"
                for c in p:Cities() do
                    local n,worked=c:GetNumCityPlots(),0
                    for j=0,n-1 do
                        local q=c:GetCityIndexPlot(j)
                        if q and c:IsWorkingPlot(q) then worked=fold(worked,q:GetPlotIndex()) end
                    end
                    if c.IsOriginalCapital and flag(c:IsOriginalCapital())==1 then
                        row("Capital/"..i.."/"..c:GetID(),c:GetOriginalOwner(),c:GetRazingTurns())
                    end
                    if war and war>=0 then row("WarCity/"..i.."/"..c:GetID(),c:GetNumRealBuilding(war)) end
                    if abandon and c:GetOriginalOwner()==i then
                        local seq=table.concat({"C5UAC1",i,c:GetX(),c:GetY(),c:GetGameTurnFounded()},"_")
                        row("Abandon/"..i.."/"..c:GetID(),c:GetRazingTurns(),saved(seq))
                    end
                    row("City/"..i.."/"..c:GetID(),c:GetX(),c:GetY(),c:GetPopulation(),n,worked)
                    if territory then
                        local tk=table.concat({"C5UTE1",i,c:GetID(),c:GetX(),c:GetY(),c:GetGameTurnFounded()},"_")
                        row("Territory/"..i.."/"..c:GetID(),saved(tk))
                    end
                    if hasEmergency then
                        local index=Map.GetPlot(c:GetX(),c:GetY()):GetPlotIndex()
                        local suffix=index.."_"..c:GetGameTurnFounded()
                        local key="C5UEP2_City_"..suffix
                        if storage and not storage.GetValue(key) then key="C5UEP1_"..suffix end
                        row("Production/"..i.."/"..c:GetID(),c:GetProductionUnit(),c:GetProductionBuilding(),
                            c:GetProductionTimes100(),saved(key))
                    end
                end
            end
        end
    end
    stage="outposts"
    local post=GameInfoTypes.IMPROVEMENT_C5U_OUTPOST
    local owners,posts=0,0
    for n=0,Map.GetNumPlots()-1 do
        local p=Map.GetPlotByIndex(n)
        owners=fold(owners,p:GetOwner())
        if post and post>=0 and p:GetImprovementType()==post then
            posts=posts+1
            local _,empty,_,ring=(p:GetScriptData() or ""):match("%[C5UFB1:(%-?%d+):(%d+):(%-?%d+):([%d,]*)%]")
            local guard=-1
            for j=0,p:GetNumUnits()-1 do
                local u=p:GetUnit(j)
                if u and u:IsCombatUnit() and not u:IsDelayedDeath() and not u:IsEmbarked()
                    and not u:IsCargo() and u:GetDomainType()==DomainTypes.DOMAIN_LAND
                    and (not reserve or not u:IsHasPromotion(reserve)) and u:GetOwner()==p:GetOwner() then guard=u:GetOwner() end
            end
            local sides={}
            for d=0,5 do
                local q=Map.PlotDirection(p:GetX(),p:GetY(),d)
                sides[#sides+1]=q and q:GetOwner() or -2
            end
            row("Outpost/"..n,p:GetOwner(),tonumber(empty) or -1,guard,ring and hash(ring) or -1,unpack(sides))
        end
    end
    row("Map",owners,posts)
    emit("E "..t.." "..count.." "..sum)
end
GameEvents.PlayerDoTurn.Add(function(id)
    stage="player"
    local ok,err=pcall(checkpoint,id)
    if not ok then
        emit("X "..Game.GetGameTurn().." "..stage)
        print("[C5U sync detail] "..tostring(err))
    end
end)
emit("LOAD 1")
emit("PACK @PACK@")
