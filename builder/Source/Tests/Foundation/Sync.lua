local slot,delta=tonumber(arg[1]),arg[2]
local turn=0
Game={GetGameTurn=function()return turn end, GetStartTurn=function()return 0 end,GetActivePlayer=function()return slot end,IsNetworkMultiPlayer=function()return true end,IsOption=function()return false end}
GameInfoTypes={BUILDING_C5U_WAR_ECONOMY=174,IMPROVEMENT_C5U_OUTPOST=4,PROMOTION_C5U_RESERVE=91,POLICY_C5U_RESERVE_0=10};GameDefines={MAX_MAJOR_CIVS=22}
DomainTypes={DOMAIN_LAND=0}
local function ret(x)return function()return x end end
local cb
GameEvents={PlayerDoTurn={Add=function(fn)cb=fn end}}
Modding={OpenSaveData=ret({GetValue=function(k) if k=="C5UTE1_0_0_1_1_0" then return delta=="choice" and "4:2:1" or "2:2:1" end;if k=="C5UWE1_0" then return delta=="history" and "1:31" or "1:30" end;if k=="C5URC1_3" then return delta=="record" and "gone" or "4:4:2" end; if k:find('C5UR1') then return delta=='changed' and '2:8:50:3:9' or '1:0:50:2:9' end;if k:find('C5UFM3') and turn==2 then return "2:80" end end})}
local function iter(x) local done=false;return function()if done then return end;done=true;return x end end
local plots={}
Players={};Teams={}
for i=0,1 do
 local u={IsHasPromotion=ret(i==0),GetOwner=ret(i),GetUnitType=ret(9),GetID=ret(1024),GetGameTurnCreated=ret(0),GetX=ret(10),GetY=ret(0),GetCurrHitPoints=function()return (delta=="hp" and turn==3 and i==1) and 60 or 80 end,GetMoves=ret(120),GetExperience=ret(5),GetLevel=ret(1),IsDelayedDeath=ret(false),IsEmbarked=ret(false),IsCargo=ret(false),GetDomainType=ret(0),IsCombatUnit=ret(true)}
 local c={GetNumRealBuilding=ret(delta=='marker' and 0 or 1),IsOriginalCapital=ret(true),GetOriginalOwner=ret(i==1 and 22 or i),GetRazingTurns=ret(i==0 and delta=='razing' and 2 or 0),GetGameTurnFounded=ret(0),GetProductionUnit=ret(-1),GetProductionBuilding=ret(3),GetProductionTimes100=ret(2400),GetCityIndexPlot=function(_,j)return plots[j] end,GetNumCityPlots=ret(61),IsWorkingPlot=ret(true),GetID=ret(i),GetX=ret(1),GetY=ret(1),GetPopulation=ret(12)}
 Players[i]={HasPolicy=function(_,k)return i==0 and k==10 end,CalculateUnitCost=ret(i),GetTeam=ret(i),IsAlive=ret(true),IsHuman=ret(true),GetCivilizationType=ret(i+8),GetGold=function()return (turn==3 and delta=="gold") and 200 or 500 end,GetImprovementGoldMaintenance=ret(5),GetScriptData=ret("[a6fa3cab:capital:paid]"),GetNumCities=ret(1),GetNumUnits=ret(1),Units=function()return iter(u) end,Cities=function()return iter(c)end}
 Teams[i]={IsAtWar=ret(false),GetMaster=ret(-1)}
 plots[i]={GetPlotIndex=ret(i),GetOwner=ret(i),GetNumUnits=ret(1),GetUnit=ret(u),GetX=ret(i),GetY=ret(i),GetPlotType=ret(0),GetTerrainType=ret(2),GetImprovementType=ret(i==1 and 4 or -1),GetScriptData=ret('[C5UFB1:1:0:1:0]')}
end
Map={GetPlot=function(x,y)return plots[x] end,GetGridSize=function()return 1,2 end,GetNumPlots=ret(2),GetPlotByIndex=function(i)return plots[i]end,PlotDirection=function(x,y,d)return plots[d]end}
local function load()
 if delta=="base" then
    GameInfoTypes={};Modding=nil
    for i=0,1 do Teams[i].GetMaster=nil;Players[i].GetImprovementGoldMaintenance=nil end
 end
 local f=assert(io.open("C5USync.lua","rb"))
 local s=f:read("*a"):gsub("@TERRITORY@","true"):gsub("@ABANDON@","true"):gsub("@GOLD@",delta=="base" and "false" or "true"):gsub("@PACK@",string.rep("a",64))
 f:close()
 assert(loadstring(s))()
end
load()
for i=0,5 do
 turn=i
 cb(0);cb(1);cb(0)
 print('private chat test')
 if i==0 then print('[C5UFB] turn=0 plot=1 owner=1 ring=1') end
 if i==1 then print('[C5UFM3] Applied 1/1024 turn 1 HP 80 movement 120 -> 240') end
 if i==2 and delta~="miss" then print('[C5UArms1] Sold 765 unit 123 from 0 to 1 new unit 232 price 200') end
 if i==3 then load() end
end
