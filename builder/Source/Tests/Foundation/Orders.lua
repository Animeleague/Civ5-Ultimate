-- Standalone Lua 5.1. Supply the paths to the War Economy, Abandon City
-- and Emergency Powers scripts, including scripts extracted from a build.
local warfile,abfile,epfile=assert(arg[1]),assert(arg[2]),arg[3]
local function event()
    local f={}
    return setmetatable({Add=function(x) f[#f+1]=x end},{__call=function(_,...) for _,x in ipairs(f) do x(...) end end})
end
local function events()return setmetatable({},{__index=function(t,k)local e=event();t[k]=e;return e end})end
local function make(active,network)
 local w={turn=20,save={},teams={},ps={},plots={},errors={},messages={},ev=events(),ui=events(),lua=events(),localPlayer=active,online=network}
 for i=0,4 do
    local p={cities={},id=i,team=i}
    w.ps[i]=p
    function p:IsTurnActive()return not self.done end
    function p:IsAlive()return not self.dead end
    function p:IsHuman()return self.id<3 end
    function p:IsMinorCiv()return self.id==3 end
    function p:IsBarbarian()return self.id==4 end
    function p:GetTeam()return self.team end
    function p:GetCurrentEra()return 0 end
    function p:Cities()local j=0;return function()j=j+1;return self.cities[j]end end
    function p:GetNumCities()return #self.cities end
    w.teams[i]={IsAtWar=function(t,k)return t[k] or false end}
 end
 function w:add(owner,id)
    local c={pop=5,burn=0,id=id,owner=owner,born=owner,name="TXT_KEY_CITY_NAME_"..id,building=0,created=1}
    function c:GetOwner()return self.owner end
    function c:GetOriginalOwner()return self.born end
    function c:GetID()return self.id end
    function c:GetX()return self.id end
    function c:GetY()return 1 end
    function c:GetGameTurnFounded()return self.created end
    function c:GetPopulation()return self.pop end
    function c:GetName()return self.name end
    function c:GetNameKey()return self.name end
    function c:SetName(n)self.name=n end
    function c:GetNumRealBuilding(k)assert(k==174);return self.building end
    function c:SetNumRealBuilding(k,n)assert(k==174);if not self.fail then self.building=n end end
    function c:IsRazing()return self.burn>0 end
    function c:IsCapital()return self.cap end
    function c:IsOriginalCapital()return self.orig end
    function c:IsResistance()return self.resist end
    function c:IsPuppet()return self.puppet end
    function c:GetRazingTurns()return self.burn end
    function c:ChangeRazingTurns(n)self.burn=self.burn+n;assert(self.burn>=0)end
    function c:GetPlotIndex()return self.id end
    function c:GetPlotCity()return self end
    table.insert(self.ps[owner].cities,c)
    self.plots[id]=c
    return c
 end
 w.cap=w:add(0,1);w.cap.cap=true;w.cap.orig=true
 w.town=w:add(0,2);w.other=w:add(1,3);w.sel=w.town
 function w:context(file)
    local g={ui=setmetatable({},{__index=function(t,k)
        local c={hidden=true}
        function c:SetHide(x)self.hidden=x end
        function c:SetDisabled(x)self.disabled=x end
        function c:SetToolTipString(x)self.tip=x end
        function c:SetText(x)self.text=x end
        function c:RegisterCallback(key,f)self.click=f end
        t[k]=c;return c end})}
    local env={
     Controls=g.ui,GameInfoTypes={BUILDING_C5U_WAR_ECONOMY=174},GameInfo={Eras={ERA_MODERN={ID=5}}},
     Players=w.ps,Teams=w.teams,GameDefines={MAX_MAJOR_CIVS=3,MAX_CIV_PLAYERS=5},GameEvents=w.ev,Events=w.ui,LuaEvents=w.lua,
     Modding={OpenSaveData=function()return {GetValue=function(k)return w.save[k]end,SetValue=function(k,v)if not w.failSave then w.save[k]=v end end}end},
     Game={GetActivePlayer=function()return w.localPlayer end,GetGameTurn=function()return w.turn end,IsOption=function(s)assert(s=="GAMEOPTION_NO_CITY_RAZING");return w.noraze end,IsNetworkMultiPlayer=function()return w.online end},
     Network={SendRenameCity=function(id,raw)if w.failSend then return false end;w.messages[#w.messages+1]={id,raw} end},
     Map={GetPlot=function(x,y)return w.plots[x]end},UI={IsCityScreenUp=function()return not w.away end,IsCityScreenViewingMode=function()return w.view end, GetHeadSelectedCity=function()return w.sel end},
     Mouse={eLClick=1},KeyEvents={KeyDown=1},Keys={VK_ESCAPE=27},
     ContextPtr={SetUpdate=function(_,f)g.tick=f end,SetInputHandler=function(_,f)g.input=f end},
     print=function(msg)if msg:find("error")then w.errors[#w.errors+1]=msg end end}
    local f=assert(loadfile(file));setfenv(f,setmetatable(env,{__index=_G}));f()
    return g
 end
 function w:reload()
    self.ev,self.ui,self.lua=events(),events(),events()
    self.we=self:context(warfile);self.ab=self:context(abfile)
    if epfile then self.ep=self:context(epfile) end
 end
 function w:check()assert(#self.errors==0,table.concat(self.errors,', '))end
 function w:tick()self.we.tick(.3);self.ab.tick(.3);if self.ep then self.ep.tick(.3)end;self:check()end
 function w:click(g)
   self:tick()
   assert(not g.ui.Action.hidden and not g.ui.Action.disabled,g.ui.Action.tip)
   g.ui.Action.click()
   assert(not g.ui.Confirm.hidden)
   g.ui.Confirm.click()
 end
 function w:deliver(msg)
   self.plots[msg[1]].name=msg[2];self.ui.SerialEventCityInfoDirty();self:check()
 end
 w:reload();return w
end
local w=make(0,false)
w:tick();w.we.ui.Action.click();assert(w.ab.ui.Action.hidden and (not w.ep or w.ep.ui.Boost.hidden))
assert(w.we.input(1,27));assert(not w.save.C5UWE1_0)
w:tick();w.ab.ui.Action.click();w.sel=w.cap;w.ab.ui.Confirm.click();assert(w.town.burn==0 and w.cap.burn==0)
w.sel=w.town;w:tick();w.ab.ui.Action.click();w.town.pop=4;w.ab.ui.Confirm.click();assert(w.town.burn==0)
w.view=true;w:tick();assert(w.we.ui.Action.hidden and w.ab.ui.Action.hidden);w.view=false
w.away=true;w:tick();assert(w.we.ui.Action.hidden and w.ab.ui.Action.hidden);w.away=false
w.sel=w.other;w:tick();assert(w.we.ui.Action.hidden and w.ab.ui.Action.hidden)
w.sel=w.town;w.ps[0].done=true;w:tick();assert(w.we.ui.Action.hidden and w.ab.ui.Action.hidden)
print("PASS escape, panel exclusion, stale confirmation, changed city, non-owner, inactive turn and UI visibility")
w=make(0,false);w.teams[0][1]=true
w:click(w.we);w:check()
assert(w.cap.building==1 and w.town.building==1 and w.other.building==0 and w.save.C5UWE1_0=="1:30")
w.turn=29;w:reload();w:tick();assert(w.we.ui.Action.disabled)
local nc=w:add(0,7);w.ev.PlayerCityFounded(0,7,1);assert(nc.building==1)
nc.owner=1;table.remove(w.ps[0].cities);table.insert(w.ps[1].cities,nc)
w.ev.CityCaptureComplete(0,false,7,1,1);assert(nc.building==0)
nc.owner=0;table.remove(w.ps[1].cities);table.insert(w.ps[0].cities,nc)
w.ev.CityCaptureComplete(1,false,7,1,0);assert(nc.building==1)
w.turn=30;w.ev.PlayerDoTurn(0);w:click(w.we);w:check()
assert(w.cap.building==0 and w.town.building==0 and nc.building==0 and w.save.C5UWE1_0=="0:40")
w.turn=39;w:reload();w:tick();assert(w.we.ui.Action.disabled)
w.turn=40;w:click(w.we);w:check();assert(w.cap.building==1 and w.save.C5UWE1_0=="1:50")
print("PASS enact during war, 10-turn minimum and cooldown boundaries, no stacking, founded and captured cities, reload")
for _,x in ipairs({"building","save"})do
 w=make(0,false)
 if x=="building" then w.town.fail=true else w.failSave=true end
 w:click(w.we);assert(#w.errors==1 and w.cap.building==0 and w.town.building==0 and not w.save.C5UWE1_0)
end
print("PASS failed city update or failed save rolls back the empire")
w=make(0,false)
w.sel=w.cap;w:tick();assert(w.ab.ui.Action.disabled)
w.cap.cap=false;w:tick();assert(w.ab.ui.Action.disabled)
w.cap.orig=false;w.cap.cap=true;w:tick();assert(w.ab.ui.Action.disabled)
w.sel=w.town;w.cap.burn=1;w:tick();assert(w.ab.ui.Action.disabled);w.cap.burn=0
w.town.born=1;w:tick();assert(w.ab.ui.Action.hidden);w.town.born=0
for _,k in ipairs({"resist","puppet"}) do w.town[k]=true;w:tick();assert(w.ab.ui.Action.disabled);w.town[k]=false end
w.noraze=true;w:tick();assert(w.ab.ui.Action.disabled);w.noraze=false
w.teams[0][4]=true;w.ev.DeclareWar(4,0);w:click(w.ab);assert(w.town.burn==5)
w:click(w.ab);assert(w.town.burn==0)
print("PASS capitals, last viable city, foreign founders, resistance, puppets, no razing, barbarian exception and manual cancellation")
for _,s in ipairs({{0,1},{1,0},{3,0},{0,3},{2,1}})do
 w=make(0,false);w.ps[2].team=0;local a,b=s[1],s[2]
 local conquered=w:add(0,5);conquered.born=1;conquered.burn=8
 w.town.pop=1;w:click(w.ab);assert(w.town.burn==1)
 w:reload();w.teams[0][a==3 and 3 or b==3 and 3 or 1]=true
 w.ev.DeclareWar(a,b,true);assert(w.town.burn==0 and conquered.burn==8)
 w:tick();assert(w.ab.ui.Action.disabled)
 w.teams[0]={IsAtWar=function()return false end}
 w.ev.PlayerDoTurn(0);assert(w.town.burn==0)
end
w=make(0,false);w:click(w.ab);w:reload();w.teams[0][3]=true;w.ev.PlayerDoTurn(0);assert(w.town.burn==0)
w=make(0,false);w:click(w.ab);w.town.cap=true;w.ev.CityCaptureComplete(0,true,1,1,1);assert(w.town.burn==0)
print("PASS war from either side, team and city-state wars, last-turn rescue, no auto-restart, captured razing unaffected, turn guard and capital transfer")
local a,b=make(0,true),make(1,true)
a.town.name="São Paulo";b.town.name=a.town.name
a:click(a.we);assert(a.town.building==0 and #a.messages==1)
for _,g in ipairs({a,b})do g:deliver(a.messages[1]);g:deliver(a.messages[1]);assert(g.town.name=="São Paulo" and g.cap.building==1 and g.save.C5UWE1_0=="1:30")end
a:click(a.ab);local msg=a.messages[2]
for _,g in ipairs({a,b})do g.teams[0][1]=true;g:deliver(msg);assert(g.town.burn==0 and g.town.name=="São Paulo");g.teams[0][1]=false;g.turn=21;g:deliver(msg);assert(g.town.burn==0)end
a:click(a.ab)
for _,g in ipairs({a,b})do g:deliver(a.messages[3]);g:deliver(a.messages[3]);assert(g.town.burn==5 and g.town.name=="São Paulo")end
a:click(a.ab)
for _,g in ipairs({a,b})do g:deliver(a.messages[4]);assert(g.town.burn==0 and g.town.name=="São Paulo")end
for _,g in ipairs({a,b})do g:reload();g:deliver(a.messages[3]);assert(g.town.burn==0)end
print("PASS post-cancellation replay blocked after reload")
print("PASS independent multiplayer clients, name restoration, duplicate and stale orders, war during confirmation and network cancellation")
