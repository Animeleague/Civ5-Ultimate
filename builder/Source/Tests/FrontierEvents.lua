-- Lua 5.1 event harness. Coordinates are axial for this mock map.
local src=...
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
local function fixture(reset)
 local p=init()
 assert(not can(p,2) and ev.PlayerCanBuild(2,4,1,1,12))
 local a,b,c,d,e,f=around(p,0),around(p,1),around(p,2),around(p,3),around(p,4),around(p,5)
 a.o,a.c=0,12;b.o,b.c=1,13;c.imp=7;d.imp=2;e.imp=1;f.water=true
 build(p,1);assert(a.o==0 and b.o==1 and c.o==1 and d.o==-1 and e.o==-1 and f.o==1)
 enter(p,1,false);enter(p,1,true)
 for i=1,6 do step(1);assert(p.o==1) end
 p.units={}
 enter(p,0,true);assert(p.o==1);p.units={}
 Teams[0].war[1]=true
 for _,bad in ipairs({{boat=true},{cargo=true},{dead=true},{domain=1}}) do enter(p,0,true,bad);assert(p.o==1) end
 enter(p,0,false);assert(p.o==1);p.units={}
 if reset then reload()end
 enter(p,0,true);assert(p.o==0 and c.o==0 and f.o==0 and c.imp==7 and b.o==1 and a.c==12)
 p.units={};enter(p,0,false)
 for i=1,4 do step(0);assert(p.o==0);if reset then reload() end end
 assert(Players[0].last:find("Last chance"))
 enter(p,0,true);step(0);p.units={}
 for i=1,4 do step(0);assert(p.o==0)end
 if reset then reload() end
 step(0);assert(p.o==-1 and p.imp==IM and c.o==-1 and c.imp==7 and b.o==1 and a.c==12)
 enter(p,3,true);assert(p.o==-1)
 if reset then reload()end
 enter(p,1,true);assert(p.o==1 and c.o==1)
 assert(p.data:sub(1,6)=="other|")
 return table.concat(log,";")
end
assert(fixture(false)==fixture(true),"reload broke replay")
local p=init()
city(2,5,7);assert(not can(p,0))
p=init();city(2,4,7);build(p,0);assert(around(p,3).o==-1)
local b=around(p,0);b.o,b.c=0,88
local n=around(p,1);n.o,n.c=2,33
Teams[1].war[0]=true;enter(p,1,true)
assert(b.o==0 and b.c==88 and n.o==2)
city(1,10,7);assert(p.imp==-1 and p.o==-1 and b.o==0 and p.data=="other|")
p=init();build(p,1);city(1,12,7);assert(around(p,0).o==-1 and p.o==1)
p=init();build(p,0);p.imp=-1;step(0);assert(around(p,2).o==-1 and p.data=="other|")
p=init();p=Map.GetPlot(0,0);build(p,1);assert(#log==3)
Players[1].alive=false;step(0);assert(p.o==-1)
p=init();local q=Map.GetPlot(10,7);build(p,0);build(q,1);assert(around(q,3).o==0)
for i=1,5 do step(1) end
assert(q.o==-1 and around(q,3).o==0)
p=init();p.o=1;assert(not can(p,0) and not can(p,1));p.o=-1;p.water=true;assert(not can(p,0))
p=init();build(p,1);for i=1,8 do step(0)end;assert(p.o==1)
p=init();build(p,1);p.o,p.c=2,33;step(1);assert(p.o==2 and p.c==33 and around(p,2).o==-1)
p=init();build(p,1);for i=1,4 do step(1) end
enter(p,1,true);p.units={};step(1);assert(p.o==-1,"drive-by garrison exploit")
-- Rival settlement restrictions are centred on the post, including
-- gaps in an otherwise claimed ring. City placement itself is engine code.
local function allowed(id,q)return ev.PlayerCanFoundCity(id,q.x,q.y) end
for _,owner in ipairs({0,1})do
 for _,id in ipairs({1-owner,2})do
  for _,d in ipairs(delta)do
   for distance=2,5 do
    local center=init();build(center,owner);enter(center,owner,true)
    local function assertHeld()
     assert(center.o==owner and center.imp==IM)
     for i=0,5 do assert(around(center,i).o==owner)end
    end
    local target=Map.GetPlot(center.x+d[1]*distance,center.y+d[2]*distance)
    reload()
    assert(not allowed(id,center))
    for i=0,5 do assert(not allowed(id,around(center,i)))end
    assert(allowed(id,target))
    local writes=#log
    city(id,target.x,target.y)
    assertHeld();assert(#log==writes)
    step(owner);reload();step(owner);assertHeld()
    assert(target.o==id and target.c==833)
   end
  end
 end
end
p=init();around(p,0).imp=2;build(p,0)
assert(around(p,0).o==-1 and not allowed(1,around(p,0)))
assert(allowed(0,around(p,0)))
city(1,10,7);step(0);step(0);assert(p.o==0)
reload();step(0);step(0);assert(p.o==0 and not allowed(1,around(p,0)))
step(0);assert(p.o==-1 and allowed(1,around(p,0)))
local ring=around(p,2);ring.o,ring.c=1,65
reload();enter(p,0,true)
assert(p.o==0 and ring.o==1 and ring.c==65 and around(p,1).o==0 and around(p,0).o==-1)
p.units={};Teams[1].war[0]=true
enter(p,1,true);assert(p.o==1 and ring.c==65 and around(p,1).o==1)
assert(not allowed(0,around(p,0)) and allowed(1,around(p,0)))
-- One city can be near a friendly and rival post simultaneously.
p=init();q=Map.GetPlot(12,7);build(p,0);build(q,1)
assert(allowed(1,Map.GetPlot(10,7)));city(1,10,7)
assert(q.imp==-1 and p.imp==IM and p.o==0 and around(p,0).o==0)
p=init();p=Map.GetPlot(0,0);build(p,0);assert(not allowed(1,around(p,0)))
assert(allowed(1,Map.GetPlot(2,0)))
p=init();build(p,0);enter(p,0,true,{IsHasPromotion=function(_,id)return id==91 end})
GameInfoTypes.PROMOTION_C5U_RESERVE=91
for j=1,5 do step(0) end
assert(p.o==-1,"reserve garrison retained a frontier outpost")
print("PASS reserve garrison causes abandonment after five turns")
return "PASS 96 rival city placements, both player roles, AI, gap, centre, own cities, mixed posts, reload, capture, abandonment, reclaim, map edges and baseline tests"
