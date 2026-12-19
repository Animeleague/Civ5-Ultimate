-- Run with Lua 5.1 and pass C5UForcedMarch.lua as the first argument.
local path=assert(arg[1])
local function event()
  local e={}
  e.Add=function(f) e.f=f end
  return setmetatable(e,{__call=function(t,...) if t.f then return t.f(...) end end})
end
local function newUnit(owner)
 local u={hp=100,base=120,moves=120,turn=2,script="other:data",owner=owner,uid=10243,name="",domain=0}
 function u:GetID() return self.uid end
 function u:GetOwner() return self.owner end
 function u:GetDomainType() return self.domain end
 function u:IsCombatUnit() return not self.civilian end
 function u:IsEmbarked() return self.embarked end
 function u:IsCargo() return self.cargo end
 function u:IsDelayedDeath() return self.dying end
 function u:GetScriptData() return self.script end
 function u:SetScriptData(s) if not self.rejectScript then self.script=s end end
 function u:GetCurrHitPoints() return self.hp end
 function u:GetDamage() return 100-self.hp end
 function u:ChangeDamage(n,p) assert(p==-1) self.hp=self.hp-n end
 function u:SetDamage(n,p) assert(p==-1) self.hp=100-n end
 function u:GetMoves() return self.moves end
 function u:MaxMoves() return self.base end
 function u:SetMoves(n) self.moves=self.capped and math.min(n,self.base) or n end
 function u:HasMoved() return self.moves<self.base end
 function u:IsOutOfAttacks() return self.attacked end
 function u:IsInCombat() return self.combat end
 function u:IsAttacking() return self.attacking end
 function u:GetGameTurnCreated() return self.turn end
 function u:GetNameNoDesc() return self.name end
 function u:HasName() return self.name~="" end
 function u:SetName(s) self.name=s end
 return u
end
local function client(active,mp,missing,saved,rich,store)
 local c={turn=12,active=active,mp=mp,units=saved or {[0]=newUnit(0),[1]=newUnit(1)},alerts={},sent={},log={}}
 local button,stack,frame={},{},{h=440}
 function button:SetDisabled(b) self.disabled=b end
 function button:SetHide(b) self.hidden=b end
 function button:SetAlpha(n) self.alpha=n end
 function button:RegisterCallback(k,f) self.click=f end
 function button:SetToolTipString(s) self.tip=s end
 function stack:GetSize() return {y=self.h or 92} end
 function stack:CalculateSize() self.h=button.hidden and 92 or 138 end
 function stack:ReprocessAnchoring() end
 function frame:GetSize() return {x=50,y=self.h} end
 function frame:SetSizeVal(x,y) self.h=y end
 c.button=button
 local ctx={}
 function ctx:LookUpControl(p)
  if missing then return nil end
  if p=="/InGame/WorldView/UnitPanel" then return ctx end
  if p=="/InGame/WorldView/UnitPanel/PrimaryStack" then return stack end
  if p=="/InGame/WorldView/UnitPanel/PrimaryStretchy" then return frame end
 end
 function ctx:BuildInstanceForControl(s,i,p) assert(s=="UnitAction" and p==stack) i.UnitActionButton=button;i.UnitActionIcon={} end
 function ctx:SetInputHandler(f) c.key=f end
 function ctx:SetUpdate(f) c.tick=f end
 local players={}
 for i=0,1 do
  local p={}
  function p:IsAlive() return true end
  function p:IsHuman() return true end
  function p:IsTurnActive() return not c.ended and (i==c.active or c.mp) end
  function p:Units() local done=false;return function() if not done then done=true;return c.units[i] end end end
  players[i]=p
 end
 local ev={SerialEventUnitInfoDirty=event(),UnitSelectionChanged=event(),GameplaySetActivePlayer=event(),LoadScreenClose=event(),
  GameplayAlertMessage=function(s) table.insert(c.alerts,s) end}
 c.dirty=ev.SerialEventUnitInfoDirty
 c.u=c.units[active];c.selected=c.u
 c.beginTurn=event()
 local env={GameEvents={PlayerDoTurn=c.beginTurn}, Game={IsNetworkMultiPlayer=function()return mp end,GetActivePlayer=function()return c.active end,GetGameTurn=function()return c.turn end},
 UI={GetHeadSelectedUnit=function()return c.selected end,IsCityScreenUp=function()return c.city end,IsTouchScreenEnabled=function()return false end},
 Players=players,GameDefines={MAX_MAJOR_CIVS=22},DomainTypes={DOMAIN_LAND=0},Events=ev,ContextPtr=ctx,
 UIManager={GetShift=function()return not c.shiftOff end,GetControl=function()return true end},Keys={M=77},Mouse={eLClick=1},KeyEvents={KeyDown=2},
 Network={SendRenameUnit=function(i,s) assert(i==c.u.uid);if c.drop then return false end; table.insert(c.sent,s) end},
 OptionsManager={GetSmallUIAssets=function()return false end},GameInfo={UnitPromotions={PROMOTION_MOBILITY={PortraitIndex=33,IconAtlas="Atlas"}}},
 IconHookup=function(i,size,atlas,icon) assert(i==33 and size==64 and atlas=="Atlas" and icon) c.icon=true end,include=function()end,
 print=function(s)table.insert(c.log,s)end}
 c.store=store or {}
 env.Modding={OpenSaveData=function()
  return {GetValue=function(k) if c.readFail then error('offline') end return c.store[k] end,
          SetValue=function(k,v) if not c.rejectSave then c.store[k]=v end end}
 end}
 if rich then
  local function label(text) return {value=text,SetText=function(self,v)self.value=v end} end
  c.tip={UnitActionText=label("Attack"),UnitActionHotKey=label("(Ctrl-A)"),UnitActionHelp=label("No valid adjacent enemy target."),
   UnitActionMouseover={DoAutoSize=function(self)self.autosized=true end,GetSize=function()return {x=300,y=105}end,
    SetSizeVal=function(self,x,y)self.w=x;self.h=y end}}
  env.TTManager={GetTypeControlTable=function(self,n,t)assert(n=="TypeUnitAction");for k,v in pairs(c.tip) do t[k]=v end end}
  function button:SetToolTipCallback(f) self.hover=f end
 end
 setmetatable(env,{__index=_G});setfenv(assert(loadfile(path)),env)()
 ev.LoadScreenClose()
 if not missing then assert(c.icon and button.click and (button.hover or button.tip:find("Forced March"))) end
 return c
end
for _,base in ipairs({60,120,180,240,300,360,480,600}) do
 for hp=1,100 do
  local c=client(0,false); local u=c.u
  u.hp=hp;u.base=base;u.moves=base;c.dirty()
  assert(c.button.disabled==(hp<=20))
  c.button.click()
  if hp<=20 then assert(u.hp==hp and u.moves==base)
  else
   assert(u.hp==hp-20 and u.moves==2*base and not u.attacked and #c.sent==0)
   assert(u.script=="other:data" and c.store.C5UFM3_0_10243_2=="12:"..(hp-20))
   u.moves=base;c.dirty();c.button.click();assert(u.moves==base and u.hp==hp-20)
  end
 end
end
print('PASS 800 HP/movement combinations, one cost, no attack spent and half-budget repeat blocked')
for k,v in pairs({moves=60,domain=1,attacking=true,attacked=true,combat=true,dying=true,civilian=true,embarked=true,cargo=true,capped=true}) do
 local c=client(0,false);c.u[k]=v;c.dirty();local m=c.u.moves;c.button.click();c.key(2,77)
 assert(c.u.hp==100 and c.u.moves==m and c.u.script=='other:data',k)
end
local c=client(1,false)
c.ended=true;c.button.click();c.ended=false;c.selected=c.units[0];c.button.click();c.key(2,77)
assert(c.u.hp==100 and c.selected.hp==100)
c.selected=c.u;c.dirty();c.button.click();c.u.moves=c.u.base
local reload=client(1,false,false,c.units,false,c.store)
reload.button.click();assert(reload.u.hp==80 and reload.u.moves==120)
reload.turn=13;reload.beginTurn(1);reload.dirty();reload.button.click()
assert(reload.u.hp==60 and reload.u.moves==240 and reload.u.script=="other:data" and reload.store.C5UFM3_1_10243_2=="13:60")
print('PASS disallowed units, moved, attacked, low HP, foreign, turn inactive, movement cap rollback, reload, next turn')
local h=client(1,false,true)
h.city=true;assert(not h.key(2,77));h.city=false;h.shiftOff=true;assert(not h.key(2,77));h.shiftOff=false
assert(h.key(2,77) and h.u.hp==80 and h.u.moves==240)
print("PASS panel unavailable, keyboard shortcut and UI guards")
for owner=0,1 do
 for _,name in ipairs({'','Eagle Guard','Ångström','Red 2','C5FM is a normal name'}) do
  local a,b=client(owner,true),client(1-owner,true)
  local u,v=a.u,b.units[owner];u.name=name;v.name=name
  a.button.click();a.button.click()
  assert(#a.sent==1 and u.hp==100 and v.hp==100)
  local packet=a.sent[1]
  v.name=packet;b.tick(0.55)
  assert(v.hp==80 and v.name==name and u.hp==100)
  u.name=packet;a.dirty()
  assert(u.moves==240 and v.moves==240 and u.hp==v.hp and u.name==name and u.script==v.script)
  u.moves=120;v.moves=120;v.name=packet;u.name=packet;b.dirty();a.dirty()
  assert(u.hp==80 and v.hp==80 and u.moves==120 and v.moves==120)
  b.turn=13;v.name=packet;b.dirty()
  assert(v.hp==80 and v.name==name and v.moves==120)
  b.u.name=packet;b.dirty();assert(b.u.hp==100 and b.u.name==packet)
 end
end
local a=client(0,true)
a.drop=true;a.button.click();assert(a.u.hp==100 and #a.sent==0)
a.drop=false;a.button.click();a.tick(7);assert(a.u.hp==100 and #a.sent==1 and not a.button.disabled)
a.u.name=a.sent[1]..'broken';a.dirty();assert(a.u.hp==100)
print("PASS simulated two-peer order, either owner, independent selection, name restoration, duplicate and stale rejection, failed send, timeout and malformed request")
local p=client(0,0)
p.u.GetNumAttacksMade=function() return 1 end
p.button.click();assert(p.u.hp==100)
p.u.GetNumAttacksMade=nil;p.button.click();assert(p.u.hp==80 and #p.sent==0)
local q=client(1,1);q.button.click();assert(q.u.hp==100 and #q.sent==1)
local r=client(0,true)
r.u.name="Test A";r.button.click();r.u.moves=60;r.u.name=r.sent[1];r.dirty()
assert(r.u.hp==100 and r.u.moves==60 and r.u.name=="Test A")
print("PASS optional attack counter, numeric multiplayer flag, moved before receipt")
-- Reproduce the stock movement test, end-of-turn heal and reset, then
-- dispatch the next PlayerDoTurn. Reload fresh instances after activation.
local function endTurn(c,pid,rate)
 local u=c.units[pid]
 if not u:HasMoved() or u.alwaysHeal then u.hp=math.min(100,u.hp+rate) end
 u.moves=u.base
 c.turn=c.turn+1
 c.beginTurn(pid)
end
local checks=0
for _,start in ipairs({21,55,90,100}) do
 for _,rate in ipairs({10,20,25,35}) do
  for _,left in ipairs({240,180,120,60,0}) do
   local a=client(0,false)
   a.u.hp=start;a.button.click();a.u.moves=left
   assert(a.u.hp==start-20)
   local b=client(0,false,false,nil,false,a.store)
   for _,k in ipairs({'script','moves','hp'}) do b.u[k]=a.u[k] end
   b.beginTurn(0);b.dirty();b.button.click()
   assert(b.u.moves==left and b.u.hp==start-20)
   endTurn(b,0,rate)
   assert(b.u.hp==start-20 and b.u.moves==120 and b.u.script=="other:data")
   b.beginTurn(0);assert(b.u.hp==start-20)
   endTurn(b,0,rate)
   assert(b.u.hp==math.min(start-20+rate,100))
   checks=checks+1
  end
 end
end
print('PASS '..checks..' healing cases including no movement, partial march, exactly half, full march, reload, later rest')
local a=client(0,false)
a.button.click();a.u.hp=44;a.u.moves=0;endTurn(a,0,20)
assert(a.u.hp==44)
a=client(0,false,false,nil,false,{C5UFM3_0_10243_2='11:10'});a.turn=13;a.u.hp=75;a.beginTurn(0)
assert(a.u.hp==75 and a.u.script=='other:data')
local b=client(0,false)
b.u.hp=20;b.button.click();assert(b.u.hp==20 and b.u.moves==120 and b.button.tip:find('21 HP'))
b.u.hp=21;b.button.click();assert(b.u.hp==1 and b.u.moves==240)
print('PASS combat damage retained, stale expiry and 20/21 HP boundary')
for owner=0,1 do
 local a,b=client(owner,true),client(1-owner,true)
 a.button.click()
 for _,peer in ipairs({a,b}) do
  local u=peer.units[owner];u.name=a.sent[1];peer.dirty()
  assert(u.hp==80 and u.moves==240)
  u.moves=120;u.hp=100;u.moves=u.base
  peer.turn=13;peer.beginTurn(1-owner);assert(u.hp==100)
  peer.beginTurn(owner);assert(u.hp==80)
  u.hp=93;peer.beginTurn(owner);assert(u.hp==93)
 end
end
print('PASS both simulated clients settle the right owner exactly once')
local t=client(0,false,false,nil,true)
local z=t.tip
assert(t.button.hover and not t.button.tip)
for i=1,3 do
 z.UnitActionText.value='Attack';z.UnitActionHotKey.value='(Ctrl-A)';z.UnitActionHelp.value='No valid adjacent enemy target.'
 t.dirty();assert(z.UnitActionText.value=='Attack')
 t.button.hover(t.button)
 assert(z.UnitActionText.value:find('Forced March') and z.UnitActionHotKey.value=='(Ctrl+Shift+M)')
 assert(z.UnitActionHelp.value:find("20 HP") and not z.UnitActionHelp.value:find("enemy"))
 assert(z.UnitActionMouseover.autosized and z.UnitActionMouseover.w==350)
end
assert(t.u.hp==100 and t.u.moves==120 and next(t.store)==nil)
t.u.hp=20;t.dirty();t.button.hover();assert(z.UnitActionHelp.value:find("21 HP"))
t.u.hp=100;t.dirty();t.button.click();t.button.hover();assert(z.UnitActionHelp.value:find("Already used this turn"))
assert(t.u.hp==80 and t.u.moves==240)
print("PASS Attack to Forced March tooltip, shortcut, disabled cases, hover without firing")
for i=0,1 do
 local c=client(i,true,false,nil,true)
 c.u.GetScriptData=function()error('broken unit data')end
 c.u.SetScriptData=function()error('broken unit data')end
 c.button.click();c.button.hover();assert(c.tip.UnitActionHelp.value:find("Waiting"))
 c.u.name=c.sent[1];c.dirty()
 assert(c.u.hp==80 and c.u.moves==240 and #c.alerts==0)
 c.u.moves=120
 local re=client(i,true,false,c.units,true,c.store)
 re.key(2,77);assert(re.u.hp==80 and #re.sent==0)
 re.u.hp=100;re.turn=13;re.beginTurn(i);assert(re.u.hp==80)
end
local a=client(0,false)
a.rejectSave=true;a.button.click();assert(a.u.hp==100 and a.u.moves==120 and #a.alerts==1)
a.rejectSave=false;a.button.click();assert(a.u.hp==80 and a.u.moves==240)
local b=client(0,false)
b.u.turn=4;b.readFail=true;b.button.click();assert(b.u.hp==100 and b.u.moves==120)
b.readFail=false;b.button.click();assert(b.u.hp==80)
local c=client(0,false)
c.button.click();local u=c.u
c.selected=c.units[1];c.active=1;c.dirty();c.button.click();assert(c.selected.hp==80)
c.selected=newUnit(1);c.selected.turn=7;c.dirty();c.button.click();assert(c.selected.hp==80)
assert(c.store.C5UFM3_0_10243_2 and c.store.C5UFM3_1_10243_2 and c.store.C5UFM3_1_10243_7)
print("PASS broken unit script data, reload after MP, failed save read/write, independent owners and creation turns")
do
 local h=client(0,false)
 GameInfoTypes={PROMOTION_C5U_RESERVE=91}
 h.u.IsHasPromotion=function(_,k)return k==91 end
 h.dirty();assert(h.button.disabled);h.button.click();h.key(2,77)
 assert(h.u.hp==100 and #h.sent==0)
 print("PASS reserve guard rejects Forced March button and hotkey")
end
