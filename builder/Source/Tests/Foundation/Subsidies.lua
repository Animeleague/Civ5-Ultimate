-- Test harness for the two live UI scripts, Lua 5.3 with isolated clients.
local function source(f)
 local fp=assert(io.open(arg[1].."/"..f,"r"))
 local s=fp:read("*a")
 fp:close()
 return s
end
local overview=source("VassalageOverview.lua").."\nS.pick=function(v) g_SelectedVassal=v end;return S"
local dialog=source("DiscussionDialog.lua").."\nreturn function(id,state) g_iAIPlayer=id;g_iAITeam=Players[id]:GetTeam();g_DiploUIState=state end"
local function events()
 return setmetatable({},{__index=function(t,k)
  local cb={}
  local f=setmetatable({Add=function(fn) table.insert(cb,fn) end},{__call=function(_,...) for _,fn in ipairs(cb) do return fn(...) end end})
  t[k]=f;return f
 end})
end
local function dummy()
 return setmetatable({SetText=function(self,v) self.text=v end,SetDisabled=function(self,v) self.disabled=v end,SetValue=function(self,v) self.value=v end,GetValue=function(self) return self.value end},{__index=function()return function()end end})
end
local function make(active,network,human)
 local e=setmetatable({turn=121,born=120,active=active,ledger={},tax=0,since=-1,count=4,linked=true,calls=0,leave=0,print=function()end,include=function()end,GameDefines={MAX_MAJOR_CIVS=3},Controls=setmetatable({},{__index=function(t,k)t[k]=dummy();return t[k] end}),Mouse={},InstanceManager={new=dummy},Locale={ConvertTextKey=function(s)return s end},ContextPtr=dummy(),GameInfoTypes={DIPLOMODIFIER_C5U_SUBSIDY=0},UIManager=dummy(),DiploUIStateTypes={DIPLO_UI_STATE_DISCUSS_AI_REVOKE_VASSALAGE=22,DIPLO_UI_STATE_DISCUSS_HUMAN_INVOKED=11},FromUIDiploEventTypes={},Players={},Teams={}}, {__index=_G})
 e.UI={RequestLeaveLeader=function()e.leave=e.leave+1 end}
 e.ContextPtr.IsHidden=function()return true end
 e.Modding={OpenSaveData=function()return {GetValue=function(k)return e.ledger[k] end,SetValue=function(k,x)e.ledger[k]=x end}end}
 e.Game={GetActivePlayer=function()return e.active end,GetActiveTeam=function()return e.Players[e.active].team end,GetGameTurn=function()return e.turn end,IsNetworkMultiPlayer=function()return network end,GetMinimumVassalTaxTurns=function()return 16 end,DoFromUIDiploEvent=function()e.calls=e.calls+1 end}
 e.Network={SendRenameCity=function(id,s) assert(id==30);e.order=s end}
 for k=1,5 do e.GameInfoTypes["BUILDING_C5U_SUBSIDY_"..k]=k end
 e.alerts={}
 e.Game.GetMinimumVassalTurns=function()return 33 end
 e.Game.GetMinimumVoluntaryVassalTurns=function()return 10 end
 e.NotificationTypes={NOTIFICATION_GENERIC=7}
 for k=1,5 do
  e.GameInfoTypes["BUILDING_C5U_PAID_"..k]=10+k
  e.GameInfoTypes["BUILDINGCLASS_C5U_PAID_"..k]=155+k
 end
 for i=0,2 do
  local c={marks={},GetNumRealBuilding=function(s,k)return s.marks[k] or 0 end,SetNumRealBuilding=function(s,k,n)s.marks[k]=n end,food=3,name="TXT_KEY_CITY_B1Z98",GetID=function() return 30 end,GetGameTurnFounded=function()return 2 end,GetX=function()return 14 end,GetY=function()return 21 end,GetOwner=function()return i end,GetNameKey=function(s)return s.name end,SetName=function(s,name)s.name=name end,GetFood=function(s)return s.food end,ChangeFood=function(s,n)if e.fail then error("failure") end;s.food=s.food+n end}
  e.Players[i]={Cities=function(p)local j=0;return function()j=j+1;if j==1 then return p.city elseif j==2 then return p.old end end end,gold=300,team=i+4,gross=45,city=c,GetTeam=function(p)return p.team end,IsAlive=function(p)return not p.dead end,IsHuman=function()return i==0 or human end,CalculateGrossGold=function(p)return p.gross end,GetGold=function(p)return p.gold end,ChangeGold=function(p,n)p.gold=p.gold+n end,GetCapitalCity=function(p)return p.city end,GetVassalTaxContribution=function()return 0 end,GetExpensePerTurnFromVassalTaxes=function()return 0 end}
  e.Teams[i+4]={GetName=function()return "Sweden" end,GetNumTurnsIsVassal=function()return e.turn-e.born end,GetNumCitiesWhenVassalMade=function()return 4 end,GetNumCities=function()return e.count end,IsVassal=function(_,mt)return i==1 and mt==4 and e.linked end,IsAtWar=function()return e.war end,GetVassalTax=function(_,v)assert(v==1);return e.tax end,GetNumTurnsSinceVassalTaxSet=function()return e.since<0 and -1 or e.turn-e.since end,CanSetVassalTax=function()return e.since<0 or e.turn-e.since>=16 end,DoApplyVassalTax=function(_,v,rate)assert(v==1 and rate>=0 and rate<=25);e.tax=rate;e.since=e.turn end,DoLiberateVassal=function()e.linked=false end}
  local p,t=e.Players[i],e.Teams[i+4]
  p.GetNumCities=function()return e.count end
  p.GetBuildingClassCount=function(self,id)return self.city.marks[id-145] or 0 end
  p.GetCivilizationShortDescription=function()return "Sweden" end
  p.AddNotification=function(_,kind,msg,title,x,y) table.insert(e.alerts,{i,msg,title,x,y}) end
  t.GetLeaderID=function()return i end
  t.GetMaster=function()return i==1 and e.linked and 4 or -1 end
  t.IsVoluntaryVassal=function()return e.voluntary or false end
  t.GetTotalPopulation=function()return i==1 and (e.pop or 12) or 30 end
  t.CanEndVassal=function(_,m)
   if not t:IsVassal(m) then return false end
   if e.voluntary then return e.turn-e.born>=10 end
   local rate=e.tax
   for k=1,5 do if (p.city.marks[k+10] or 0)==1 then rate=-k*5 end end
   return e.turn-e.born>=33 and (e.pop or 12)*100>=30*(40-rate)
  end
  t.DoEndVassal=function(_,m,peace,silent)
   assert(m==4 and t:IsVassal(m) and peace and silent)
   e.releases=(e.releases or 0)+1;e.linked=false
  end
 end
 function e.happy()
  local total=0
  for c in e.Players[1]:Cities() do for k,v in pairs(c.marks) do if k<=5 then total=total+k*v end end end
  return total
 end
 function e.reload()
  e.GameEvents=events();e.LuaEvents=events();e.Events=events()
  e.S=assert(load(overview,"overview","t",e))()
  e.talk=assert(load(dialog,"dialog","t",e))()
  e.OnClose=function()end
 end
 e.reload()
 function e.tick(n)e.turn=n;e.GameEvents.PlayerDoTurn(0) end
 function e.echo(raw)e.Players[0].city.name=raw;e.Events.SerialEventCityInfoDirty();assert(e.Players[0].city.name=="TXT_KEY_CITY_B1Z98")end
 return e
end
local a,b=make(0,true,true),make(1,true,true)
for j=-25,25,5 do assert(a.PercentToTaxValue(a.TaxValueToPercent(j))==j) end
assert(not a.S.send(1,0,-25) and not b.S.send(0,1,-25))
assert(a.S.send(0,1,-25) and not a.ledger.C5UVS1_1)
for _,e in ipairs({a,b}) do
 e.echo(a.order);e.echo(a.order)
 e.tick(121)
 assert(e.Players[0].gold==300)
 local rate,allowed,left=e.S.terms(0,1)
 assert(rate==-25 and not allowed and left==16)
 e.tick(122);e.tick(122)
 assert(e.Players[0].gold==289 and e.Players[1].gold==311 and e.Players[1].city.food==8)
 e.S.panel(0,1,e==b)
 assert((e==a and e.Controls.TaxesTurnSet or e.Controls.MasterTaxesTurnSet).text:match("11 .*5 "))
 for turn=123,130 do e.tick(turn) end
 assert(e.S.status(4,5).target=="65%")
 e.reload();e.tick(130);e.tick(131)
 assert(e.S.status(4,5).target=="65%" and e.GameEvents.GetDiploModifier(0,1,0)==-25)
 assert(e.happy()==5)
 assert(e.Players[0].gold==190 and e.Players[1].gold==410 and e.Players[1].city.food==53)
 e.echo(a.order);assert(e.S.status(4,5).target=="65%")
end
assert(a.ledger.C5UVS1_1==b.ledger.C5UVS1_1)
print("PASS two simulated clients, repeated and stale packets, slider, name restoration, +11 gold and +5 Food, reload and 10 consecutive payments")
b.OnYes(2,0);assert(b.calls==0)
b.talk(0,11);b.OnButton1();assert(b.leave==1 and b.calls==0)
b.count=3;b.OnYes(2,0);assert(b.calls==0)
b.pop=20;b.tick(153);b.OnYes(2,0);assert(b.calls==1)
a.Players[0].gold=10;a.tick(132)
assert(a.S.status(4,5).target=="40%" and a.GameEvents.GetDiploModifier(0,1,0)==0)
assert(a.happy()==0)
assert(a.Players[0].gold==10 and a.Players[1].gold==410 and a.Players[1].city.food==53)
a.Players[0].gold=300;a.tick(133);assert(a.S.status(4,5).target=="65%")
print("PASS human request after term, ordinary loss ignored, no ten-payment lock and neutral fallback")
local c=make(0,false,false)
assert(not c.S.send(0,1,-21) and not c.S.send(0,1,-30) and not c.S.send(0,2,-25))
assert(c.S.send(0,1,20) and c.tax==20 and not c.S.send(0,1,-25))
c.tick(137);assert(c.S.send(0,1,-25) and c.tax==0)
for i=138,147 do c.tick(i) end
c.talk(1,22);c.OnButton1();c.OnButton2();assert(c.calls==2)
c.count=3;c.OnButton1();assert(c.calls==3)
c.count=4;c.OnYes(0,5);c.tick(148);assert(c.happy()==0 and c.ledger.C5UVS1_1=="")
print("PASS positive tax, cooldown, conversion to subsidy, AI dialogue buttons, manual liberation and expired agreement")
for j=5,25,5 do
 local d=make(0,false,true)
 assert(d.S.send(0,1,-j))
 d.tick(122)
 assert(d.happy()==j/5 and d.Players[1].city.food==3+j/5 and d.GameEvents.GetDiploModifier(0,1,0)==-j)
 d.tick(137);assert(d.S.send(0,1,0));d.tick(138);assert(d.happy()==0 and not d.S.send(0,1,5));d.tick(153);assert(d.S.send(0,1,5) and d.tax==5)
end
local d=make(0,false,false)
d.Players[1].gross=6;assert(d.S.send(0,1,-25));d.tick(122);assert(d.happy()==1 and d.Players[1].gold==301 and d.Players[1].city.food==4)
assert(d.S.status(4,5).target=="65%");d.fail=true;d.tick(123);assert(d.Players[1].gold==301 and d.Players[0].gold==299)
assert(d.happy()==0)
d.fail=false;d.Players[1].gross=0;d.tick(124);assert(d.Players[1].city.food==4 and d.GameEvents.GetDiploModifier(0,1,0)==0)
d.born=124;d.tick(125);assert(d.ledger.C5UVS1_1=="")
print("PASS all subsidy rates, gold cap, zero gross, transfer rollback, zero and tax cooldown, new vassalage")

local f=make(0,false,true)
assert(f.S.send(0,1,-25));f.tick(122)
local v=f.Players[1]
v.old=v.city;v.city=setmetatable({marks={},GetID=function()return 33 end},{__index=v.old})
f.tick(123);assert(f.happy()==5 and v.old.marks[5]==0 and v.city.marks[5]==1)
f.linked=false;f.tick(124);assert(f.happy()==0)
print("PASS Happiness at 5 levels, no stacking, transfer cap, reload, missed payment, new capital and release")
local h=make(0,false,true)
h.tick(121);h.tick(122);h.reload();h.tick(123)
assert(#h.alerts==1 and h.alerts[1][3]:match("Growing"))
h.tick(152);assert(not h.S.status(4,5).possible)
h.tick(153);assert(#h.alerts==2 and h.alerts[2][3]:match("possible"))
h.tick(154);assert(#h.alerts==2)
h.pop=8;h.tick(155);assert(h.S.status(4,5).state==0)
h.pop=9;h.tick(156);assert(#h.alerts==3)
h.S.pick(1)
for j=-25,25,5 do
 h.Controls.TaxSlider:SetValue(h.TaxValueToPercent(j));h.TaxSliderUpdate(h.TaxValueToPercent(j))
 local status=h.S.status(4,5,j,1)
 assert(status.target==(40-j).."%" and status.possible==(j>=10))
 assert(h.Controls.VassalPercentMasterCities.text:find(status.target,1,true))
 assert(h.tax==0 and h.Players[0].gold==300)
end
h.voluntary=true;h.pop=1;h.tick(129);assert(not h.S.status(4,5).possible)
h.tick(130);assert(h.S.status(4,5).possible and h.S.status(4,5).target=="Term only")
print("PASS 11 live previews without payment, 10 point warning, deduplication, reload and voluntary term")
for _,human in ipairs({true,false}) do
 for _,voluntary in ipairs({true,false}) do
  for _,active in ipairs({0,1}) do
   local u=make(active,true,human)
   u.voluntary=voluntary
   local capture=u.GameEvents.CityCaptureComplete
   u.linked=false;capture(1,true,1,2,2,11,true);assert(not u.releases)
   u.linked=true
   assert(u.S.send(0,1,-25)==(active==0))
   u.echo(a.order);u.tick(122);assert(u.happy()==5)
   capture(1,false,1,2,2,11,true);capture(1,true,1,2,2,11,false)
   capture(1,true,1,2,0,11,true)
   u.count=0;capture(1,true,1,2,2,11,true)
   assert(u.linked and not u.releases)
   u.count=1
   capture(1,true,1,2,2,11,true);capture(1,true,1,2,2,11,true)
   assert(u.releases==1 and not u.linked and u.happy()==0)
   assert(u.ledger.C5UVS1_1=="" and u.alerts[#u.alerts][4]==1 and u.alerts[#u.alerts][5]==2)
   u.tick(123);assert(u.Players[0].gold==289)
  end
 end
end
print("PASS capital capture on both clients, humans and AI, voluntary and forced, duplicate, last city, pre-agreement, peaceful and ordinary losses")
