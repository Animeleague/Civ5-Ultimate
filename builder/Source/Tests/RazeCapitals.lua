-- Run using Lua 5.1. First argument is the packaged C5URaze.lua.
local path=assert(arg[1])
local function world()
 local w={cities={},slots={},team={[0]=0,1,2,3,4},victories=0,turn=10,db={},log={},won=-1,vic=-1}
 function w:city(x,origin,owner,isOriginal,age)
   local c={x=x,origin=origin,owner=owner,original=isOriginal~=false,born=age or 1}
   function c:GetX()return self.x end
   function c:GetY()return 1 end
   function c:GetID()return self.x end
   function c:GetGameTurnFounded()return self.born end
   function c:GetOwner()return self.owner end
   function c:GetOriginalOwner()return self.origin end
   function c:IsOriginalCapital()return self.original end
   function c:IsRazing()return self.fire or false end
   self.cities[x]=c
   return c
 end
 for index=0,4 do
   local p={id=index}
   w.slots[index]=p
   function p:IsMinorCiv()return self.id==4 and not self.nonMinor end
   function p:IsAlive()return not self.dead end
   function p:GetTeam()return w.team[self.id]end
   function p:GetCityByID(id)
     local c=w.cities[id];if c and c.owner==self.id then return c end
   end
   function p:Cities()
     local j=0
     return function()while j<12 do j=j+1;local c=self:GetCityByID(j);if c then return c end end end
   end
 end
 function w:load(viewer)
   local ev={}
   local g={GameInfoTypes={VICTORY_DOMINATION=2},GameDefines={MAX_MAJOR_CIVS=4,MAX_CIV_PLAYERS=5},Players=self.slots,
    GameplayGameStateTypes={GAMESTATE_ON=1},GameEvents={},Map={GetPlot=function(x,y)assert(y==1);return {GetPlotCity=function()return w.cities[x]end}end},
    Game={GetActivePlayer=function()error("active-player dependency "..viewer)end,
      IsOption=function(s)assert(s=="GAMEOPTION_NO_CITY_RAZING");return w.noRaze or false end,IsVictoryValid=function(v)assert(v==2);return not w.noDom end,
      GetWinner=function()return w.won end,GetVictory=function()return w.vic end,GetGameState=function()return w.extended and 2 or 1 end,
      GetGameTurn=function()return w.turn end,SetWinner=function(t,v)assert(w.won==-1 and v==2);w.won=t;w.vic=v;w.victories=w.victories+1 end},
    Modding={OpenSaveData=function()return {GetValue=function(k)return w.db[k]end,SetValue=function(k,v)if not w.failed then w.db[k]=v end end}end},
    print=function(s)table.insert(w.log,s)end}
   for _,key in ipairs({'PlayerCanRaze','PlayerDoTurn','GameCoreTestVictory'})do
     local k=key;g.GameEvents[k]={Add=function(fn)assert(not ev[k]);ev[k]=fn end}
   end
   setmetatable(g,{__index=_G});setfenv(assert(loadfile(path)),g)()
   self.can=ev.PlayerCanRaze;self.before=ev.PlayerDoTurn;self.check=ev.GameCoreTestVictory
 end
 w:load(0)
 return w
end
local w=world()
w:city(1,0,0);w.check();assert(w.won==-1 and not next(w.db))
w:city(2,1,0);w:city(3,2,2);w:city(4,4,0);w:city(5,1,0,false)
assert(not w.can(0,1) and w.can(0,2) and w.can(0,4) and not w.can(0,5))
assert(not w.can(1,2) and not w.can(0,7) and not w.can(4,2))
w.slots[1].dead=true;assert(w.can(0,2))
w.noRaze=true;assert(not w.can(0,2));w.noRaze=false
assert(not next(w.db))
print("PASS first settlement, read-only permission, captured capital of eliminated founder, city-state, non-capital, own, foreign, missing and No City Razing")
for _,v in ipairs({0,1,2})do
 local z=world();z:load(v);z:city(1,0,0);z:city(2,1,2);z:city(3,2,0)
 z.cities[2].fire=true
 z.before(2);z.check();assert(z.won==-1)
 z:load(v);z.cities[2].owner=1;z.cities[2].fire=false;z.check();assert(z.won==-1 and z.db.C5URC1_1=="")
 z.cities[2].owner=2;z.cities[2].fire=true;z.before(2);z.cities[2].fire=false;z.check();assert(z.db.C5URC1_1=="")
 z.cities[2].fire=true;z.before(2);z:load(v);z.cities[2]=nil;z:load(v);z.check();z.check()
 assert(z.won==0 and z.victories==1 and z.db.C5URC1_1=="gone")
 assert(not table.concat(z.log):find('Order error'))
end
print("PASS three independent clients, interrupted raze, recapture, save/reload, another team wins only on destruction, no duplicate awards")
w=world();w:city(1,0,0);w:city(2,1,0);w:city(3,2,2);w:city(4,3,1)
w.cities[2].fire=true;w.before(0);w.cities[2]=nil;w.check();assert(w.won==-1)
w:city(2,1,1,true,44);w:load(1);w.check();assert(w.won==-1)
w.cities[4].owner=4;w.team[2]=0;w.check();assert(w.won==-1)
w.cities[4].owner=2;w.check();assert(w.won==0)
print("PASS split holdings, team pooling, capital held by minor blocks victory, refounded site remains retired")
for _,k in ipairs({'noDom','noRaze','extended','won','vic','failed','zero'})do
 w=world();w:city(1,0,1);w:city(2,1,0)
 w.cities[2].fire=true
 if k=='failed' then w.failed=true end
 w.before(0);w.cities[2]=nil
 if k=='won' or k=='vic' then w[k]=2 elseif k=='zero' then w.cities[1]=nil else w[k]=true end
 w.check();assert(w.victories==0,k)
end
print("PASS disabled Domination, no razing, extended game, existing result, failed save and zero targets")
w=world();w:city(1,0,1);w:city(2,1,0)
assert(w.can(1,1) and w.can(0,2))
w.cities[1].fire=true;assert(not w.can(0,2))
w.noDom=true;assert(w.can(0,2))
w.before(1);w.check();assert(not next(w.db) and w.victories==0)
print("PASS simultaneous orders protect final objective only with Domination on")

-- The engine owns capture, city destruction and liberation. Simulate those
-- transitions here and verify our permission and victory hooks in isolation.
for _,viewer in ipairs({0,1,2}) do
 local z=world();z:load(viewer)
 local capital=z:city(1,1,0)
 local minor=z:city(2,4,4)
 assert(not z.can(4,2) and not z.can(0,2))
 minor.owner=0;z.slots[4].dead=true
 assert(z.can(0,2) and not z.can(0,1)) -- last major stays protected
 z.noRaze=true;assert(not z.can(0,2));z.noRaze=false
 z.noDom=true;assert(z.can(0,2));z.noDom=false
 assert(not next(z.db) and z.victories==0)
 minor.fire=true;z.before(0);z.check();z:load(viewer)
 assert(not next(z.db) and z.victories==0)
 minor.fire=false;minor.owner=4;z.slots[4].dead=false -- liberated
 z.before(0);z.check();assert(not z.can(0,2) and not z.can(4,2))
 minor.owner=2;z.slots[4].dead=true
 assert(z.can(2,2) and not z.can(0,2))
 minor.fire=true;z.before(2);z.cities[2]=nil;z:load(viewer);z.check()
 assert(not next(z.db) and z.victories==0 and not z.can(2,2))
 z:city(2,2,2,false,21);assert(not z.can(2,2))
 assert(not table.concat(z.log):find('Order error'))
end
print('PASS three viewers, eliminated city-state founder, recapture, liberation, reload, destruction, resettlement and no changes to the Domination ledger')
do
 local z=world()
 local cs=z:city(4,4,0)
 z.slots[4].dead=true
 assert(z.can(0,4))
 cs.original=false;assert(not z.can(0,4));cs.original=true
 z.slots[4].nonMinor=true;assert(not z.can(0,4));z.slots[4].nonMinor=false
 for _,invalid in ipairs({-1,5,63}) do cs.origin=invalid;assert(not z.can(0,4)) end
 cs.origin=4;z.slots[4]=nil;assert(not z.can(0,4))
 assert(not next(z.db) and not table.concat(z.log):find('Order error'))
end
print('PASS permission restricted to original city-state capitals, invalid founders fail closed')
do
 local z=world()
 z:city(1,0,0);z:city(2,1,0);z:city(3,2,2);z:city(4,4,0)
 z.cities[2].fire=true;z.cities[4].fire=true;z.before(0)
 assert(z.db.C5URC1_1 and not z.db.C5URC1_4)
 z.cities[2]=nil;z.cities[4]=nil;z.check();assert(z.victories==0)
 z.cities[3].owner=0;z.check();z.check();assert(z.victories==1 and z.won==0)
end
print('PASS simultaneous major and city-state razing only retires the major objective')
