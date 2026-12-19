-- Run texlua TestGold.lua from Source. Uses simulated game events.
local values, calls, host, save = {},0,true,""
local box={text=""}
function box:SetText(v) self.text=v; if self.cb then self.cb() end end
function box:GetText() return self.text end
function box:SetDisabled(b) self.disabled=b end
function box:RegisterCallback(cb) self.cb=cb end
Controls={C5UGoldEdit=box}
PreGame={GetGameOption=function(k) return values[k] or 0 end,SetGameOption=function(k,v) values[k]=v and 1 or 0 end,GetLoadFileName=function()return save end}
function SendGameOptionChanged() calls=calls+1 end
function CanEditGameOptions()return host end
local f=assert(io.open('GoldField.lua'))
local menu=f:read('*a'):gsub('@MULTI@','true')
local refresh=assert(load(menu..'\nreturn C5URefreshGold'))()
refresh();assert(box.text=='500' and not box.disabled)
local turn,startEra=0,0
GameInfoTypes={ERA_ANCIENT=0}
GameDefines={MAX_MAJOR_CIVS=22}
local function player(id)
 local p={gold=0,data='extra',n=1,lost=0,owner=id,t=turn}
 function p:IsAlive() return true end
 function p:IsBarbarian()return 0 end
 function p:IsMinorCiv()return self.minor or false end
 function p:GetNumCities()return self.n end
 function p:GetCitiesLost()return self.lost end
 function p:GetScriptData()return self.data end
 function p:SetScriptData(v)self.data=v end
 function p:GetGold()return self.gold end
 function p:ChangeGold(v)self.gold=self.gold+v end
 function p:GetCapitalCity()return self end
 function p:GetGameTurnFounded()return self.t end
 function p:GetOriginalOwner()return self.owner end
 return p
end
local function peer(opts,numeric,players)
 local found,nextTurn
 local env=setmetatable({GameEvents={PlayerCityFounded={Add=function(f)found=f end},PlayerDoTurn={Add=function(f)nextTurn=f end}},Players=players,
 Game={GetStartEra=function()return startEra end,GetGameTurn=function()return turn end,
 IsOption=function(k) if numeric then return opts[k] or 0 else return opts[k]==1 end end}
 },{__index=_G})
 assert(loadfile(arg[1] or '../Mods/Ultimate - Starting Gold (v 2)/UltimateStartingGold.lua','t',env))()
 return found,nextTurn
end
local function paired(n)
 local guest={}
 for k,v in pairs(values) do guest[k]=v end
 for _,opts in ipairs({guest,values})do
  turn=0
  local a,b=player(0),player(1)
  local roster={[0]=a,[1]=b}
  local found,step=peer(opts,opts==guest,roster)
  found(1,23,12);found(0,12,44);found(1)
  assert(b.gold==n and a.gold==n)
  assert(a.data:sub(1,5)=='extra')
  b.gold=0;turn=1
  found,step=peer(opts,opts==guest,roster)
  step(0);step(1);assert(a.gold==n and b.gold==0)
  turn=3;roster[3]=player(3);turn=4;step(3);step(3);assert(roster[3].gold==n)
 end
end
paired(500)
box:SetText('750');assert(calls==1)
host=false;refresh();box:SetText('10');assert(box.disabled and calls==1 and box.text=='750');paired(750)
host=true;save='saved';refresh();box:SetText('30');assert(box.disabled and calls==1 and box.text=='750')
save='';refresh()
for _,x in ipairs({'-1','1.1','100000','NaN'}) do box:SetText(x);assert(box.text=='750') end
for _,n in ipairs({0,1,1000,99999})do box:SetText(tostring(n));paired(n) end
box:SetText('');refresh();paired(500)
local p=player(0)
local found,step=peer(values,false,{[0]=p})
p.minor=true;found(0);p.minor=false;p.lost=1;found(0);p.lost=0;p.n=2;found(0)
p.n=1;p.owner=3;turn=p.t+1;step(0)
p.data='[C5U:starting-gold:paid]';found(0);assert(p.gold==0)
print('PASS host, guest, zero, default, 750, 99999, repeat founding, spend to zero, reload, fallback, exclusions')
for era=0,7 do
 startEra=era
 for _,n in ipairs({500,0,750,99999}) do
  if n==500 then box:SetText('');refresh() else box:SetText(tostring(n)) end
  for _,numeric in ipairs({false,true}) do
   turn=214
   local a,b,c=player(0),player(1),player(2)
   local slots={[0]=a,[1]=b,[2]=c}
   a.gold=134;b.gold=134;c.gold=134
   local grant,step=peer(values,numeric,slots)
   grant(0);grant(1);grant(1)
   assert(a.gold==134+n and b.gold==134+n,"incorrect total for start era "..era.." got "..a.gold)
   b.gold=0
   turn=215;grant,step=peer(values,numeric,slots)
   step(0);step(1);step(2);step(2)
   assert(a.gold==134+n and b.gold==0 and c.gold==134+n)
   turn=216;step(0);step(1);step(2)
   assert(a.gold==134+n and b.gold==0 and c.gold==134+n)
  end
 end
end
print('PASS era 0-7, 134 + 500 = 634, disabled and custom amounts, turn 214, host/guest, fallback, reload')
for i=0,99999 do
 box:SetText(tostring(i));refresh();assert(box.text==tostring(i))
 p.gold=0;p.data='';found(0,11,2);assert(p.gold==i,'Failed '..i)
end
print('PASS 100,000 menu values through grant')
