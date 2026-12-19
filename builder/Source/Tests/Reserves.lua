local mockPanel=dofile((arg[0]:match("^(.*[/])") or "").."UnitPanelMock.lua")
-- Lua 5.1 test. Run with the path to C5UReserves.lua as the first argument.
local script=assert(arg[1])
local function evt()
 local e={}
 e.Add=function(f)e.fire=f end
 return e
end
local function sim(active,world,speed,standardTip)
 local g={active=active,ui={},messages={},log={},alerts={},turn=evt(),die=evt(),cmd=evt(),swap=evt()}
 local w=world or {t=7,units={},labels={},cash=500,pol={},db={},price=390,home=0}
 g.w=w;g.selectEvent=evt();g.dirty=evt()
 g.start=evt();g.join=evt();g.delta=evt();g.finish=evt();g.fog=evt();g.visibility=evt();g.slots={}

 local p={}
 g.p=p
 function p:GetTeam()return active end
 function p:GetCityByID()return {GetDamage=function()return 10 end,GetMaxHitPoints=function()return 200 end} end
 function p:IsAlive() return true end
 function p:IsHuman() return not w.ai end
 function p:IsMinorCiv() return false end
 function p:IsBarbarian() return false end
 function p:IsTurnActive() return not w.ended end
 function p:GetGold() return w.cash end
 function p:ChangeGold(n) if not w.reject then w.cash=w.cash+n end end
 function p:GetCapitalCity()return {GetUnitPurchaseCost=function()return w.price end} end
 function p:GetUnitByID(n)return w.units[n]end
 function p:Units()local n=0;return function()n=n+1;return w.units[n]end end
 function p:HasPolicy(id)return w.pol[id]==true end
 function p:IsPolicyBlocked()return false end
 function p:GrantPolicy(id,free)assert(free and id>=10);if not w.badPolicy then w.pol[id]=true end end
 function p:RevokePolicy(id)assert(id>=10);if not w.badPolicy then w.pol[id]=false end end
 local types={PROMOTION_C5U_RESERVE=91,POLICY_OLIGARCHY=5}
 function g:exempt()
  local n=0
  for j=0,13 do if w.pol[10+j] then n=n+2^j end end
  return n
 end
 for j=0,13 do types["POLICY_C5U_RESERVE_"..j]=10+j end
 for i=1,7 do
  local u=w.units[i] or {id=i,m=120,t=1,x=i,xp=22,name="Veteran",born=2}
  w.units[i]=u
  function u:IsPromotionReady()return self.ready or false end
  function u:GetID()return self.id end
  function u:GetOwner()return 0 end
  function u:GetUnitType()return self.t end
  function u:GetGameTurnCreated()return self.born end
  function u:GetX()return self.x end
  function u:GetY()return 1 end
  function u:GetCurrHitPoints()return self.hp or 100 end
  function u:ChangeDamage(n)self.hp=self:GetCurrHitPoints()-n end
  function u:IsInvisible()return self.invis or false end
  function u:GetPlot()return {IsVisible=function(_,t)assert(t==active);return not g.hidden end,IsCity=function()return self.cityTile or self.garrison end,GetPlotIndex=function()return self.x end,GetOwner=function()return w.home end}end
  function u:IsHasPromotion(k)assert(k==91);return self.lock==true end
  function u:SetHasPromotion(k,b)assert(k==91);if not w.badMark then self.lock=b end end
  function u:IsGarrisoned()return self.garrison end
  function u:GetMoves()return self.m end
  function u:MaxMoves()return 120 end
  function u:SetMoves(n)self.m=n end
  function u:GetName()return self.name end
  function u:HasMoved()return self.m<120 end
  function u:IsCombatUnit()return not self.civil end
  function u:GetDomainType()return self.domain or 1 end
  function u:IsOutOfAttacks()return self.attack or self.lock end
  function u:IsDelayedDeath()return self.dead end
  function u:IsBusy()return self.busy end
  function u:IsInCombat()return false end
  function u:IsAttacking()return false end
  function u:IsEmbarked()return self.embarked end
  function u:IsCargo()return self.cargo end
  function u:HasCargo()return self.loaded end
  function u:IsAutomated()return self.auto end
  function u:CanDoCommand(cmd,a,b,visible)return g.cmd.fire(0,self.id,cmd,a,b,0,0,visible)end
 end
 for k in ("Reserve Panel Name Status Details Hint Standard Rush Cancel"):gmatch("%w+") do
  local c={};g.ui[k]=c
  function c:SetHide(x)self.hide=x end
  function c:SetOffsetVal(x,y) self.x=x;self.y=y end
  function c:SetDisabled(x)self.disabled=x end
  function c:SetText(x)self.text=x end
  function c:SetToolTipString(x)self.tip=x end
  function c:RegisterCallback(_,f)self.click=f end
 end
 local function ctrl()
  return {SetHide=function(self,b)self.hidden=b end,SetOffsetVal=function(self,x,y)self.x=x;self.y=y end,SetWorldPositionVal=function(self,x,y,z)self.pos=x end}
 end
 local function build(_,name,s,parent)
  assert(name=="C5UReserveBadge")
  for _,v in ipairs({"Grey","Amber","MapAnchor","Badge"}) do s[v]=ctrl() end
  s.Recall=ctrl();function s.Recall:RegisterCallback(_,fn)self.click=fn end
  table.insert(g.slots,s)
 end
 local env={GridToWorld=function(x,y)return x,y,0 end,InStrategicView=function()return g.strategic end,GameInfoTypes=types,GameInfo={GameSpeeds={[0]={Type="GAMESPEED_"..(speed or "QUICK")}},Units={{NoMaintenance=false},{NoMaintenance=true}}},GameDefines={MAX_MAJOR_CIVS=3},DomainTypes={DOMAIN_LAND=1,DOMAIN_SEA=2},Players={[0]=p,[1]={IsAlive=function()return false end,GetTeam=function()return 1 end}},Mouse={eLClick=1},Controls=g.ui,CommandTypes={COMMAND_WAKE=4,COMMAND_UPGRADE=5,COMMAND_GIFT=6,COMMAND_AUTOMATE=7},GameMessageTypes={GAMEMESSAGE_DO_COMMAND=11},GameEvents={BattleStarted=g.start,BattleJoined=g.join,BattleDamageDelta=g.delta,BattleFinished=g.finish,PlayerDoTurn=g.turn,UnitPrekill=g.die,CanDoCommand=g.cmd},Events={UnitSelectionChanged=g.selectEvent,SerialEventUnitInfoDirty=g.dirty,HexFOWStateChanged=g.fog,UnitVisibilityChanged=g.visibility,GameplaySetActivePlayer=g.swap,GameplayAlertMessage=function(x)table.insert(g.alerts,x)end},Modding={OpenSaveData=function()return {GetValue=function(k)return w.db[k]end,SetValue=function(k,v)if not w.badSave then w.db[k]=v end end}end},UI={IsCityScreenUp=function()return g.city end,GetHeadSelectedUnit=function()return g.sel end},Game={GetGameSpeedType=function()return 0 end,GetGameTurn=function()return w.t end,GetActivePlayer=function()return g.active end,SelectionListGameNetMessage=function(msg,cmd,a,b)assert(msg==11);table.insert(g.messages,{0,g.sel.id,cmd,a,b,1,1,false})end},print=function(x)table.insert(g.log,x)end,ContextPtr={BuildInstanceForControl=build,SetUpdate=function(_,f)g.tick=f end,SetInputHandler=function(_,f)g.input=f end},KeyEvents={KeyDown=3},Keys={VK_ESCAPE=27}}
 g.standardTip=standardTip
 mockPanel(env,g,{g.ui.Reserve},"Secondary")
 setmetatable(env,{__index=_G});setfenv(assert(loadfile(script)),env)()
 function g:open(id)
  self.sel=w.units[id or 1]; self.tick(.5)
  if self.ui.Panel.hide==false then assert(self.sel.lock and self.ui.Name.text==self.sel.name);return end
  assert(not self.ui.Reserve.hide and not self.ui.Reserve.disabled,self.ui.Reserve.tip)
  self.ui.Reserve.click()
  assert(not self.ui.Panel.hide,self.log[#self.log])
 end
 function g:queue(action,id)
  self:open(id)
  local c=self.ui[action or 'Standard']
  assert(not c.disabled and not c.hide,self.ui.Hint.text)
  local n=#self.messages
  c.click()
  assert(#self.messages==n+1,self.log[#self.log])
  return self.messages[n+1]
 end
 function g:echo(m) assert(self.cmd.fire(unpack(m))==false)end
 function g:doit(action,id) self:echo(self:queue(action,id))end
 function g:next()
  w.t=w.t+1
  for _,u in ipairs(w.units)do u.m=120 end
  self.turn.fire(0)
 end
 return g
end
local function relief(n,t)return math.floor((n*13+(t*13+8)%20)/20)end
local a,b=sim(0),sim(1)
local function both(m)
 for _,c in ipairs({a,b}) do
  c:echo(m);c:echo(m)
  assert(c.w.units[1].xp==22 and c.w.units[1].name=="Veteran")
 end
end
local m=a:queue()
assert(not a.w.units[1].lock)
both(m)
for _,c in ipairs({a,b})do
 assert(c.w.units[1].m==0 and c:exempt()==relief(1,c.w.t) and c.w.cash==500)
 for k=5,7 do assert(not c.cmd.fire(0,1,k,1,1)) end
 assert(c.cmd.fire(0,1,4,1460000000,123))
end
both(a:queue())
for _,c in ipairs({a,b})do assert(c:exempt()==0,"Mobilisation kept a reserve exemption") end
for t=1,8 do
 for _,c in ipairs({a,b})do
  c:next()
  assert(c.w.cash==500 and c:exempt()==0 and c.w.units[1].m==(t<8 and 0 or 120))
 end
 if t==2 then a=sim(0,a.w);b=sim(1,b.w) end
end
a.sel=a.w.units[1];a.tick(.5);assert(a.ui.Reserve.disabled)
print("PASS two peers, replay, free turn 7 to 15, reload, XP/name, movement, command separation")
a:next();b:next();both(a:queue());both(a:queue());a:next();b:next()
a.w.price=900;b.w.price=900
local rush=a:queue('Rush')
both(rush)
for _,c in ipairs({a,b})do assert(c.w.cash==363 and c.w.units[1].m==120 and c:exempt()==0) end
print("PASS rush in countdown, original quote of 390 rounded to 137, single payment, both peers")
for _,k in ipairs({'embarked','busy','civil','cargo','loaded','attack','auto','dead','air','move','foreign','march'})do
 local h=sim(0);local u=h.w.units[1]
 u[k]=true
 if k=='air' then u.domain=3 elseif k=='move' then u.m=60 elseif k=='foreign' then h.w.home=2 elseif k=='march' then h.w.db.C5UFM3_0_1_2='7:80' end
 h.sel=u;h.tick(.5);assert(h.ui.Reserve.hide or h.ui.Reserve.disabled,k)
end
print("PASS territory, cargo, civilian, air, automation, Forced March and prior order exclusions")
for _,k in ipairs({'badPolicy','badMark','badSave','stale','id','born','price','position','ended'})do
 local h=sim(0);local u=h.w.units[1];local z=h:queue()
 if k=='stale' then h.w.t=9 elseif k=='id' then z[2]=2 elseif k=='price' then h.w.price=250 elseif k=='born' then u.born=4 elseif k=='position' then u.x=7 else h.w[k]=true end
 h:echo(z);assert(h:exempt()==0 and not u.lock and u.m==120 and h.w.cash==500,k)
end
print("PASS stale quote, changed unit/slot, turn, save, price, promotion and policy failures")
local h=sim(0);h.w.units[1].domain=2;h:doit()
h.w.cash=136;h:open();assert(h.ui.Rush.disabled);h.ui.Cancel.click()
h.w.cash=137;h.w.reject=true;h:doit('Rush')
assert(h:exempt()==relief(1,h.w.t) and h.w.units[1].lock and h.w.cash==137 and h.w.units[1].m==0)
h.w.reject=false;h:doit('Rush')
assert(h.w.cash==0 and h:exempt()==0 and not h.w.units[1].lock and h.w.units[1].m==120)
print('PASS naval reserve, insufficient gold, rejected debit rollback and exact payment')
h=sim(0)
for j=1,7 do h:doit('Standard',j);assert(h:exempt()==relief(j,h.w.t)) end
h.w.units[5].garrison=true;h.w.pol[5]=true
h:next();assert(h:exempt()==relief(6,h.w.t))
h.die.fire(0,2);h.w.units[2].dead=true;assert(h:exempt()==relief(5,h.w.t))
h.w.home=-1;h:next();assert(h:exempt()==0);for n=1,8 do h:next() end
assert(h:exempt()==0 and h.w.units[3].m==120)
h=sim(0);h.w.units[1].t=2;h.w.price=-1;h:doit();assert(h:exempt()==0);h:open();assert(h.ui.Rush.disabled and not h.ui.Standard.disabled)
print('PASS multiple exemptions, Oligarchy, death, lost territory, zero-maintenance units and no gold price')
for speed,d in pairs({QUICK=8,STANDARD=12,EPIC=18,MARATHON=36}) do
 local a,b=sim(0,nil,speed),sim(1,nil,speed)
 local m=a:queue();a:echo(m);b:echo(m)
 for _,c in ipairs({a,b}) do
    c.tick(.5)
    assert(#c.slots==1,c.log[#c.log])
    local v=c.slots[1]
    assert(not v.MapAnchor.hidden and not v.Grey.hidden and v.Amber.hidden)
    c.fog.fire(nil,1);assert(v.MapAnchor.hidden)
    c.hidden=true;c.tick(.5);assert(v.MapAnchor.hidden)
    c.hidden=false;c.tick(.5);assert(not v.MapAnchor.hidden)
    c.visibility.fire(0,1,false);assert(v.MapAnchor.hidden)
    c.w.units[1].invis=true;c.tick(.5);assert(v.MapAnchor.hidden)
    c.w.units[1].invis=false;c.tick(.5);assert(not v.MapAnchor.hidden)
    c.city=true;c.tick(.5);assert(v.MapAnchor.hidden)
    c.city=false;c.strategic=true;c.tick(.5);assert(v.MapAnchor.hidden)
    c.strategic=false;c.tick(.5);c.swap.fire();assert(v.MapAnchor.hidden)
 end
 a:open();assert(a.ui.Standard.text:find(d.." turns"));a.ui.Cancel.click()
 m=a:queue();a:echo(m);b:echo(m)
 for _,c in ipairs({a,b}) do
   c.sel=c.w.units[1];c.tick(.5);local v=c.slots[1]
   assert(v.Grey.hidden and not v.Amber.hidden and not v.MapAnchor.hidden)
   if c.active==1 then assert(c.ui.Reserve.hide and c.ui.Standard.text==nil)
   else assert(c.ui.Reserve.text=="Mobilising ("..d..")") end
   for t=1,d do
     c:next()
     if t==3 then c=sim(c.active,c.w,speed) end
     c.tick(.5)
     assert(c.w.units[1].lock==(t<d) and c:exempt()==0)
     assert(c.slots[1].MapAnchor.hidden==(t==d))
   end
 end
 print("PASS "..speed.." "..d.." turns, two views, badges, city, invisibility, fog, swap, reload, private count")
end
for n=1,7 do
 local c=sim(0);local total=0
 for j=1,n do c:doit("Standard",j) end
 for i=1,20 do total=total+c:exempt();c:next() end
 assert(total==13*n)
end
print("PASS 65% of eligible unit-turns exempt for 1-7 reserves, over 20 turns")
for _,kind in ipairs({0,1,2})do
 for _,hp in ipairs({100,40,8}) do
  local c=sim(0);c:doit();c:doit()
  local u=c.w.units[1];c.w.units[2].hp=hp
  c.start.fire(kind);c.join.fire(0,2,0,false);c.join.fire(0,1,1,false)
  assert(c.delta.fire(1,29)==0 and c.delta.fire(2,11)==0)
  local x=c.delta.fire(0,25);assert(x==c.delta.fire(0,25) and u.hp==nil)
  u:ChangeDamage(25+x);c.finish.fire();c.finish.fire()
  assert(u.hp==50 and c.delta.fire(0,25)==0)
  c.start.fire(kind);c.join.fire(0,2,0,true);c.join.fire(0,1,1,false)
  assert(c.delta.fire(0,17)==17);c.finish.fire()
  c.start.fire(kind);c.join.fire(0,2,0,false);c.join.fire(0,1,1,true)
  assert(c.delta.fire(0,20)==0);c.finish.fire()
  c:doit("Rush");c.start.fire(kind);c.join.fire(0,2,0,false);c.join.fire(0,1,1,false)
  assert(c.delta.fire(0,27)==0);c.finish.fire()
 end
end
print("PASS 2x direct damage, repeated callbacks, damaged attackers, city fire, normal units and retaliation")
local a=sim(0);a.w.price=400;a:doit();a:doit("Rush");assert(a.w.cash==360)
print("PASS 400 quote costs 140 immediately")

do
 local c=sim(0);c.tick(.5);c.sel=c.w.units[1];c.tick(.5)
 assert(not c.ui.Reserve.hide)
 c.sel.ready=true;c.dirty.fire();assert(c.ui.Reserve.hide)
 c.ui.Reserve.click();c.tick(.5)
 assert(c.ui.Reserve.hide and c.ui.Panel.hide and #c.messages==0)
 c.sel=c.w.units[2];c.selectEvent.fire();c.tick(.5);assert(not c.ui.Reserve.hide)
 c.sel=c.w.units[1];c.selectEvent.fire();assert(c.ui.Reserve.hide)
 c.sel.ready=false;c.dirty.fire();c:doit();assert(c.sel.lock and #c.messages==1)
 print("PASS promotion priority over reserves, switching units, stale click and stand down after promotion")
end

do
 local h=sim(0,nil,nil,true)
 local r=h.ui.Reserve
 h.sel=h.w.units[1];h.small=true;h.unloaded=true;h.tick(.5)
 assert(#h.panel.items==0)
 h.unloaded=false;h.tick(.5);assert(r.icon=='C5UStandDown45.dds' and h.panel.h==218)
 r.hover();assert(h.tt.UnitActionText.value:find("Military Reserves") and h.tt.UnitActionHotKey.value=="")
 assert(h.tt.UnitActionHelp.value:find("137") and #h.messages==0)
 h.sel=h.w.units[2];r.click();assert(h.ui.Panel.hide~=false)
 h.sel=h.w.units[1];h.tick(.5);r.click()
 assert(h.ui.Standard.x==0 and h.ui.Standard.y==79 and h.ui.Rush.hide and not h.ui.Panel.hide)
 h.popup=true;h.popupOpened();assert(h.ui.Panel.hide and r.hide)
 for i=1,10 do h.tick(.5);r.click();assert(r.hide and h.ui.Panel.hide and h.panel.h==180) end
 h.popup=false;h.panelHidden=true;h.tick(.5);assert(r.hide)
 h.panelHidden=false;h.tick(.5);assert(not r.hide)
 for j=1,20 do h.popup=true;h.tick(.5);h.popup=false;h.tick(.5) end
 assert(h.panel.h==218 and #h.panel.items==1 and #h.messages==0)
 h:doit();h.tick(.5);assert(r.icon=='C5UCallUp45.dds')
 r.hover();assert(h.tt.UnitActionText.value:find('Mobilise'))
 h:open();assert(h.ui.Standard.x==-123 and not h.ui.Rush.hide)
 h.cityOpened();assert(h.ui.Panel.hide)
 print("PASS native reserve icon and recall, small UI, disabled selection, popup with Scout selected, 20 reopen cycles, tooltip and centred confirmation")
end

do
 local h=sim(0)
 h.folded=true;h.sel=h.w.units[1];h.tick(.5)
 local b=h.ui.Reserve
 assert(h.menu=="Secondary" and not h.panel:active(1))
 for i=1,12 do
  b.click();assert(h.ui.Panel.hide~=false and #h.messages==0)
  h.folded=false;h.tick(.5);assert(h.panel:active(1) and h.panel.h==218)
  h.folded=true;h.tick(.5);assert(not h.panel:active(1) and #h.panel.items==1)
 end
 h.folded=false;h:doit();h.tick(.5);assert(b.icon=="C5UCallUp64.dds")
 h.folded=true;b.click();assert(h.ui.Panel.hide and #h.messages==1)
 h.folded=false;h:open();assert(not h.ui.Rush.hide and h.ui.Standard.x==-123)
 print("PASS reserve and mobilisation inside Additional Actions, folded clicks ignored, height stable across 12 toggles")
end

-- Warrior on a later turn: the engine has removed the entire action area.
-- Start with an unmounted panel to ensure even a reload has a way back.
do
 local a,b=sim(0),sim(1)
 local pack=a:queue()
 for _,h in ipairs({a,b}) do h:echo(pack);h:next() end
 a,b=sim(0,a.w),sim(1,b.w)
 for _,h in ipairs({a,b}) do
  h.unloaded=true;h.panelHidden=true;h.folded=true;h.sel=h.w.units[1]
  h.tick(.3)
  assert(h.sel.m==0 and h.sel.lock and #h.panel.items==0 and #h.messages==0 and h.w.cash==500)
 end
 local ui=a.ui
 assert(not ui.Panel.hide and ui.Status.text=="In reserve" and not ui.Rush.disabled and not ui.Standard.disabled)
 assert(b.ui.Panel.hide and b.slots[1].Recall.hidden)
 b.slots[1].Recall.click();assert(b.ui.Panel.hide and #b.messages==0)
 ui.Cancel.click()
 for j=1,10 do a.dirty.fire();a.tick(.3);assert(ui.Panel.hide and #a.messages==0) end
 assert(not a.slots[1].Recall.hidden)
 a.slots[1].Recall.click();assert(not ui.Panel.hide)
 assert(a.input(3,27));a.tick(.3);assert(ui.Panel.hide and #a.messages==0)
 a.sel=nil;a.tick(.3);a.sel=a.w.units[1];a.tick(.3)
 assert(not ui.Panel.hide and a.w.cash==500)
 ui.Standard.click();ui.Standard.click();assert(#a.messages==1)
 for _,h in ipairs({a,b}) do h:echo(a.messages[1]);h:next();h.tick(.3)
  assert(h.ui.Panel.hide and h.sel.m==0 and h.w.cash==500 and not h.slots[1].Amber.hidden)
 end
 a.slots[1].Recall.click();assert(not ui.Panel.hide and ui.Standard.disabled and not ui.Rush.disabled)
 assert(ui.Standard.text=="Ready on turn 16" and ui.Rush.text:find('137'))
 ui.Rush.click();ui.Rush.click();assert(#a.messages==2)
 for _,h in ipairs({a,b}) do h:echo(a.messages[2]);h:echo(a.messages[2]);h.tick(.3)
  assert(h.w.cash==363 and h.sel.m==120 and not h.sel.lock and h.ui.Panel.hide and h.slots[1].MapAnchor.hidden)
 end
 print("PASS zero moves with no UnitPanel after reload, owner selection, Cancel, Esc, R/M reopen, countdown, single rush payment, two peers")
end
do
 local h=sim(0)
 h:doit();h.folded=true;h.panelHidden=true;h.tick(.3)
 assert(h.ui.Panel.hide and #h.messages==1)
 local badge=h.slots[1].Recall
 h.sel=h.w.units[2];h.sel.m=0;badge.click();h.tick(.3)
 assert(h.ui.Panel.hide and badge.hidden)
 for _,k in ipairs({'popup','city','strategic','promotion','inactive'}) do
  h.sel=nil;h.tick(.3)
  h.sel=h.w.units[1];h[k]=true;h.sel.ready=k=='promotion';h.w.ended=k=='inactive'
  h.tick(.3);badge.click();assert(h.ui.Panel.hide and badge.hidden and #h.messages==1,k)
  h[k]=false;h.sel.ready=false;h.w.ended=false;h.tick(.3)
  assert(h.ui.Panel.hide)
 end
 badge.click();assert(not h.ui.Panel.hide)
 h.sel=h.w.units[2];h.ui.Rush.click();assert(h.ui.Panel.hide and #h.messages==1)
 h.tick(.3);h.sel=h.w.units[1];h.tick(.3)
 assert(not h.ui.Panel.hide);h.ui.Standard.click();h:echo(h.messages[2])
 for j=1,8 do h:next();h.tick(.3);assert(h.ui.Panel.hide and #h.messages==2 and h.w.cash==500) end
 assert(h.sel.m==120 and not h.sel.lock)
 print("PASS zero-move active unit, stale selection, covered screens, promotion, turn guards, free recall with hidden actions")
end

do
 -- Cycle the same unit over every phase of the 20-turn rounding schedule.
 for start=1,20 do
  local c=sim(0);c.w.t=start
  for cycle=1,3 do
   c:doit();assert(c:exempt()==relief(1,c.w.t))
   c:open();assert(c.ui.Details.text:find('35%%') and c.ui.Details.text:find('Full upkeep'))
   c.ui.Cancel.click();assert(c:exempt()==relief(1,c.w.t))
   c:doit();assert(c:exempt()==0)
   c:open();assert(c.ui.Details.text:find('Full upkeep') and not c.ui.Details.text:find('35%%'))
   c.ui.Cancel.click()
   for j=1,8 do
    c:next()
    assert(c:exempt()==0 and c.w.cash==500 and c.w.units[1].lock==(j<8))
   end
   c.sel=c.w.units[1];c.tick(.5);assert(c.ui.Reserve.disabled)
   c:next()
  end
 end
 print("PASS full upkeep on all 60 mobilisation cycles, no extra fee or wake-turn re-entry")
end
do
 local c=sim(0)
 for j=1,7 do c:doit('Standard',j) end
 for j=1,4 do
  c:doit('Standard',j)
  assert(c:exempt()==relief(7-j,c.w.t))
 end
 c.w.reject=true;c:doit('Rush',2);assert(c.w.cash==500 and c:exempt()==relief(3,c.w.t))
 c.w.reject=false;c:doit('Rush',2);assert(c.w.cash==363 and c:exempt()==relief(3,c.w.t))
 c=sim(0,c.w)
 for t=1,20 do c:next();assert(c:exempt()==relief(3,c.w.t)) end
 print("PASS full upkeep for mixed reserve and mobilising units, denied rush, paid rush, reload and completion")
end
do
 local c=sim(0)
 c:doit();assert(c:exempt()==1)
 c.w.badPolicy=true;c:doit();assert(c:exempt()==1 and c.w.cash==500)
 c.w.badPolicy=false;c:open();assert(c.ui.Status.text=='In reserve' and not c.ui.Standard.disabled)
 c.ui.Cancel.click();c:doit();assert(c:exempt()==0)
 print("PASS full upkeep change rolls back on failed exemption removal and can be retried")
end

do
 -- A ship in port and a city garrison must both leave the city first.
 for domain=1,2 do
  local c=sim(0)
  local u=c.w.units[1];c.sel=u;u.domain=domain
  u.cityTile=true;u.garrison=domain==1
  c.tick(.3)
  local b=c.ui.Reserve
  assert(not b.hide and b.disabled and b.tip:find("outside the city"),"missing city restriction")
  b.click();assert(#c.messages==0 and c.ui.Panel.hide~=false and not u.lock)
  u.cityTile=false;u.garrison=false;u.x=u.x+1;u.m=60
  c.tick(.3);assert(b.disabled and b.tip:find("before moving"))
  c:next();c:doit()
  assert(u.lock and u.m==0 and #c.messages==1)
 end
 print("PASS city guard for garrisons and ships in port, tooltip, adjacent tile and full movement")
end
do
 -- A city can be founded on the original tile after the local quote.
 local c=sim(0);c:open();c.sel.cityTile=true;c.ui.Standard.click()
 assert(#c.messages==0 and c.ui.Panel.hide and not c.sel.lock)
 local a,b=sim(0),sim(1)
 local m=a:queue()
 for _,h in ipairs({a,b})do
  local u=h.w.units[1];u.cityTile=true
  h:echo(m)
  assert(not u.lock and u.m==120 and h.w.cash==500 and h:exempt()==0 and next(h.w.db)==nil)
 end
 print("PASS city guard rechecked at confirmation and by both peers before applying orders")
end
do
 for _,action in ipairs({'Standard','Rush'}) do
  local c=sim(0);c:doit()
  local u=c.w.units[1];u.cityTile=true;u.garrison=true
  c=sim(0,c.w);c:next()
  assert(u.lock and u.m==0 and c:exempt()==relief(1,c.w.t))
  c:doit(action)
  if action=='Standard' then
   c=sim(0,c.w)
   for j=1,8 do c:next();assert(u.lock==(j<8) and c:exempt()==0) end
  end
  assert(not u.lock and u.m==120 and c.w.cash==(action=='Rush' and 363 or 500))
  c:next();c.sel=u;c.tick(.3);assert(c.ui.Reserve.disabled)
 end
 print("PASS city guard preserves existing city reserves, delayed and paid recall, prevents new city stand-down")
end
