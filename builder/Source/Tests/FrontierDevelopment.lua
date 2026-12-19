local mockPanel=dofile((arg[0]:match("^(.*[/])") or "").."UnitPanelMock.lua")
-- Run with Lua 5.1 and paths to C5UFrontier.lua and C5UDevelop.lua, in that order.
local function read(path) local f=assert(io.open(path,"rb"));local s=f:read("*a");f:close();return s end
local src,develop=read(arg[1]),read(arg[2])
local W,H=18,15
local plots,turn,log,ev
local IM,BU=29,35
GameInfoTypes={IMPROVEMENT_C5U_OUTPOST=IM,BUILD_C5U_OUTPOST=BU,IMPROVEMENT_BARBARIAN_CAMP=1,IMPROVEMENT_GOODY_HUT=2}
GameDefines={MAX_CIV_PLAYERS=4}
NotificationTypes={NOTIFICATION_GENERIC=1}
DomainTypes={DOMAIN_LAND=2}
Game={GetGameTurn=function()return turn end,GetActivePlayer=function()error("local data")end}
local delta={{1,0},{0,1},{-1,1},{-1,0},{0,-1},{1,-1}}
Map={}
function Map.GetPlot(x,y)if x>=0 and x<W and y>=0 and y<H then return plots[y*W+x] end end
function Map.GetPlotByIndex(i)return plots[i]end
function Map.GetNumPlots()return W*H end
function Map.PlotDistance(x,y,a,b)return math.max(math.abs(x-a),math.abs(y-b),math.abs(x+y-a-b))end
function Map.PlotDirection(x,y,i)local d=delta[i+1];return Map.GetPlot(x+d[1],y+d[2])end
local P={}
function P:GetPlotIndex()return self.k end
function P:GetX()return self.x end
function P:GetY()return self.y end
function P:GetOwner()return self.o,self.c end
function P:GetCityPurchaseID()return self.c end
function P:GetImprovementType()return self.imp end
function P:SetImprovementType(i)self.imp=i end
function P:IsCity()return self.city end
function P:IsWater()return self.water end
function P:GetNumUnits()return #self.units end
function P:GetUnit(i)return self.units[i+1]end
function P:GetScriptData()return self.data end
function P:SetScriptData(data)self.data=data end
function P:SetOwner(o,c,check,update)
 assert(not self.city and c==-1 and update and not check)
 assert(self.o==-1 or self.c==-1,"stole city plot")
 self.o,self.c=o,c
 log[#log+1]=turn..":"..self.k..":"..o
end
local Player={}
function Player:IsAlive()return self.alive end
function Player:IsBarbarian()return self.id==3 end
function Player:IsHuman()return self.id<2 end
function Player:GetTeam()return self.id end
function Player:IsAtWar(team)return self.war[team]==true end
function Player:GetUnitByID(i)return self.units[i]end
function Player:AddNotification(typ,msg,title,x,y)assert(typ and title and x and y);self.last=msg end
function Player:Cities() local i=0;return function()i=i+1;return self.cities[i] end end
local U={}
function U:IsCombatUnit()return self.mil end
function U:GetDomainType()return self.domain or 2 end
function U:IsCargo()return self.cargo end
function U:IsEmbarked()return self.boat end
function U:IsDelayedDeath()return self.dead end
function U:GetX()return self.p.x end
function U:GetY()return self.p.y end
function U:GetOwner()return self.id end
local function reload()
 GameEvents={};ev={}
 for _,name in ipairs({"PlayerCanBuild","PlayerCanFoundCity","PlayerCityFounded","BuildFinished","UnitSetXY","PlayerDoTurn"})do
  local key=name
  GameEvents[key]={Add=function(f)assert(not ev[key]);ev[key]=f end}
 end
 assert(loadstring(src))()
end
local function init()
 plots,turn,log,Players,Teams={},10,{},{},{}
 for i=0,W*H-1 do plots[i]=setmetatable({k=i,x=i%W,y=math.floor(i/W),o=-1,c=-1,imp=-1,data="other|",units={}}, {__index=P}) end
 for i=0,3 do
  Players[i]=setmetatable({id=i,cities={},units={},war={},alive=true},{__index=Player})
  Teams[i]=Players[i]
 end
 reload()
 return Map.GetPlot(8,7)
end
local function city(id,x,y)
 local q=Map.GetPlot(x,y)
 q.city,q.c,q.o=true,833,id
 table.insert(Players[id].cities,q)
 ev.PlayerCityFounded(id,x,y)
end
local function can(p,id)return ev.PlayerCanBuild(id,4,p.x,p.y,BU)end
local function build(p,id)
 assert(can(p,id));p.imp=IM;ev.BuildFinished(id,p.x,p.y,IM)
 assert(p.o==id)
 local n=#log;ev.BuildFinished(id,p.x,p.y,IM);assert(n==#log)
end
local function enter(p,id,mil,extra)
 local u=setmetatable(extra or {},{__index=U});u.id,u.mil,u.p=id,mil,p
 local n=#Players[id].units+1;Players[id].units[n]=u;p.units[#p.units+1]=u
 ev.UnitSetXY(id,n,p.x,p.y)
 return u
end
local function step(id)
 turn=turn+1
 ev.PlayerDoTurn(id)
 ev.PlayerDoTurn(id)
 ev.PlayerDoTurn(2)
end
local function around(p,i)return Map.PlotDirection(p.x,p.y,i)end
local active,selected,screen,occ,hook,order,click,update,B,alert
GameDefines.MAX_MAJOR_CIVS=2
GameOptionTypes={GAMEOPTION_ONE_CITY_CHALLENGE=42}
Game.IsOption=function(n)assert(n==42);return occ end
Game.GetActivePlayer=function()return active end
CommandTypes={COMMAND_WAKE=7}
GameMessageTypes={GAMEMESSAGE_DO_COMMAND=9}
Mouse={eLClick=3}
local onSelection,onDirty
Events={UnitSelectionChanged={Add=function(f)onSelection=f end},SerialEventUnitInfoDirty={Add=function(f)onDirty=f end},GameplayAlertMessage=function(s)alert=s end}
UI={GetHeadSelectedUnit=function()return selected end,IsCityScreenUp=function()return screen end}
ContextPtr={SetUpdate=function(_,fn)update=fn end}
function P:GetPlotCity()return self.city and self end
function P:GetID()return self.c end
function P:IsImprovementPillaged()return self.pillaged or false end
function U:IsPromotionReady()return self.ready or false end
function U:GetID()for n,v in pairs(Players[self.id].units) do if v==self then return n end end end
function U:GetUnitType()return self.kind or 12 end
function U:GetGameTurnCreated()return self.born or 4 end
function U:GetPlot()return self.p end
function U:CanDoCommand(c,a,b,v,unused)
 if not hook then return true end
 return ev.CanDoCommand(self.id,self:GetID(),c,a,b,self.p.x,self.p.y,v)
end
function Player:GetGold()return self.gold end
function Player:ChangeGold(n)if self.failGold then error("treasury")end self.gold=self.gold+n end
function Player:IsTurnActive()return not self.finished end
function Player:IsEmpireVeryUnhappy()return self.unhappy end
function Player:GetNumCities()return #self.cities end
function Player:CanFound(x,y,visible)
 assert(visible==false)
 for _,pl in pairs(Players)do for c in pl:Cities() do if Map.PlotDistance(c.x,c.y,x,y)<=3 then return false end end end
 return not self.block and ev.PlayerCanFoundCity(self.id,x,y)
end
function Player:Found(x,y,religion)
 assert(religion==-1)
 if self.refuse or not self:CanFound(x,y,false) then return end
 if self.crash then error("before creation") end
 local q=Map.GetPlot(x,y)
 if self.nested then self.nested() end
 q.imp=-1
 for j=0,5 do
  local r=around(q,j)
  if r.o==-1 or r.o==self.id then r.o,r.c=self.id,833 end
 end
 city(self.id,x,y)
 if self.late then error("after creation") end
end
Game.SelectionListGameNetMessage=function(msg,cmd,a,b,unused,alt,shift)
 assert(msg==9 and cmd==7 and unused==0 and not alt and not shift)
 assert(not order,"duplicate order")
 order={selected.id,selected:GetID(),cmd,a,b,selected.p.x,selected.p.y,false}
end
local function mount()
 B={SetHide=function(self,b)self.hide=b end,SetDisabled=function(self,b)self.disabled=b end,
 SetToolTipString=function(self,s)self.tip=s end,RegisterCallback=function(_,btn,fn)assert(btn==3);click=fn end}
 Controls={}
 mockPanel(_G,{}, {B},"Primary")
 GameEvents.CanDoCommand={Add=function(f)ev.CanDoCommand=f end}
 assert(loadstring(develop))()
end
local function fixture(capture,remote)
 local q=init()
 local i=capture and 1 or 0
 active=remote and 1-i or i
 screen,occ,hook,order,alert=false,false,true,nil,nil
 for _,p in pairs(Players) do p.gold=500 end
 build(q,0)
 if capture then Teams[1].war[0]=true end
 local u=enter(q,i,true)
 selected=u
 assert(q.o==i)
 mount();update(.2)
 return q,Players[i],u
end
local function issue()
 update(.2);assert(not B.hide and not B.disabled,B.tip)
 click();click();assert(order and B.disabled)
 return order
end
local function deliver(o)assert(ev.CanDoCommand(unpack(o))==false)end
local function success(q,p,u)
 assert(q.city and q.o==p.id and q.imp==-1 and p.gold==0 and #p.cities==1)
 assert(q.data=="other|" and p.last:find("secured") and u.p==q and p:GetUnitByID(u:GetID())==u)
 for i=0,5 do assert(around(q,i).c==833 and around(q,i).o==p.id) end
 update(.2);assert(B.hide)
end
for _,capture in ipairs({false,true}) do
 local q,p,u=fixture(capture)
 local o=issue()
 assert(p.gold==500 and not q.city)
 assert(ev.CanDoCommand(p.id,1,7,0,0,q.x,q.y,false))
 assert(ev.CanDoCommand(p.id,1,6,o[4],o[5],q.x,q.y,false))
 assert(not ev.CanDoCommand(p.id,1,7,o[4],o[5],q.x,q.y,true))
 assert(not q.city and p.gold==500)
 p.nested=function()deliver(o)end
 deliver(o);deliver(o);success(q,p,u)
 q.units={};reload();mount()
 for _=1,7 do step(p.id)end
 assert(q.city and q.o==p.id and around(q,0).c==833 and q.data=="other|")
 q,p,u=fixture(capture,true)
 assert(B.hide)
 selected=nil;deliver(o);success(q,p,u);assert(not alert)
end
print("PASS both player slots, remote delivery, immediate capture, retained garrison, six claims, reload and seven turns, visible probe, replay and re-entry")
for _,change in ipairs({
 function(q,p)p.gold=499 end,function(q,p)p.finished=true end,function(q,p)p.unhappy=true end,
 function(q,p)p.block=true end,function(q,p)p.alive=false end,function(q)q.imp=-1 end,
 function(q)q.pillaged=true end,function(q)q.data="other|" end,function(q)q.o=1 end,
 function(q)q.c=34 end,function(q,p,u)u.mil=false end,function(q,p,u)u.dead=true end,
 function(q,p,u)u.boat=true end,function(q,p,u)u.cargo=true end,function(q,p,u)u.domain=3 end,
 function(q,p,u)u.p=around(q,1) end,function(q,p,u)u.born=88 end,function(q,p,u)u.kind=14 end,
 function(q,p)p.units={} end,function()turn=turn+1 end,function()city(1,10,7)end,
 function(q,p)p.failGold=true end,function(q,p)p.crash=true end,function(q,p)p.refuse=true end,
 function()occ=true;city(0,0,1)end,function(q,p,u,o)o[5]=o[5]-1 end,function(q,p,u,o)o[6]=1 end
}) do
 local q,p,u=fixture();local o=issue();change(q,p,u,o)
 local gold,imp,raw,count=p.gold,q.imp,q.data,#p.cities
 deliver(o)
 assert(p.gold==gold and not q.city and q.data==raw and q.imp==imp and #p.cities==count)
end
print("PASS 27 rejected orders including stale, 499 gold, civilian, blocked settlement, one-city rule, treasury and engine failure")
local q,p,u=fixture()
p.gold=499;update(.2);assert(B.disabled and B.tip:find("499"))
p.gold=500;screen=true;update(.2);assert(B.hide)
screen=false;hook=false;update(.2);click();assert(not order and alert:find("unavailable"))
hook=true;local o=issue();update(11);assert(not B.disabled and alert:find("appeared"))
p.late=true;deliver(o);success(q,p,u)
q,p,u=fixture()
local r=around(q,2);r.o,r.c=1,45
p.gold=1000;deliver(issue());assert(p.gold==500 and r.o==1 and r.c==45)
local b=Map.GetPlot(14,7);build(b,0);selected=enter(b,0,true);order=nil
deliver(issue());assert(p.gold==0 and #p.cities==2 and b.city)
print("PASS UI, hook failure, delayed response, post-creation exception, foreign land and two cities at 500 each")

do
 local site,owner,guard=fixture()
 assert(not B.hide)
 guard.ready=true;onSelection();assert(B.hide)
 click();assert(not order and owner.gold==500)
 update(.2);assert(B.hide)
 guard.ready=false;onDirty();update(.2);assert(not B.hide)
 guard.ready=true;onDirty();assert(B.hide)
 guard.ready=false;update(.2);deliver(issue());success(site,owner,guard)
 print("PASS promotion priority over Establish City, no accidental order, returns after promotion")
end
