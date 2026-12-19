-- Lua 5.1. Pass the full path to C5UEmergency.lua
local file=assert(arg[1])
local function evt()
 local t={}
 t.Add=function(f)t.fire=f end
 return t
end
local function make(active,world,speed)
 local g={active=active,ui={},log={},alerts={},orders={},dirty=evt(),era=evt(),begin=evt(),exit=evt(),swap=evt(),cityScreen=true}
 local w=world or {speed=speed or 2,turn=0,save={},plots={},ps={}}
 g.world=w
 if not world then
  for i=0,1 do
   local p={cash=500,towns={},owner=i}
   w.ps[i]=p
   function p:IsAlive()return not self.dead end
   function p:GetTeam()return self.team or self.owner end
   function p:GetCurrentEra()return self.era or 0 end
   function p:IsHuman()return not self.ai end
   function p:IsTurnActive()return not self.ended end
   function p:IsMinorCiv()return self.minor end
   function p:IsBarbarian()return self.barbarian end
   function p:GetGold()return self.cash end
   function p:ChangeGold(x)if not self.failGold then self.cash=self.cash+x end end
   function p:GetNumCities()return #self.towns end
   function p:GetCapitalCity()return self.towns[1] end
   function p:Cities()local j=0;return function()j=j+1;return self.towns[j]end end

   for id=1,2 do
    local n=i*10+id
    local c={owner=i,id=id,found=0,n=n,rate=500,stock=0,need=500,unit=3,building=-1,pop=8}
    function c:GetID()return self.id end
    function c:GetNameKey()return self.name or ("TXT_KEY_CITY_NAME_"..self.n) end
    function c:GetName()return self:GetNameKey() end
    function c:SetName(name,f)assert(f==false); if not self.failName then self.name=name end end
    function c:GetX()return n end
    function c:GetY()return 0 end
    function c:GetOwner()return self.owner end
    function c:GetGameTurnFounded()return self.found end
    function c:GetProductionUnit()return self.unit end
    function c:GetProductionBuilding()return self.building end
    function c:GetProductionNameKey()return "Item" end
    function c:GetCurrentProductionDifferenceTimes100(food,overflow)assert(food==false and overflow==false);return self.rate end
    function c:GetProductionTimes100()return self.stock end
    function c:GetProductionNeeded()return self.need end
    function c:ChangeProduction(x)if not self.failProd then self.stock=self.stock+x*100 end end
    function c:GetPopulation()return self.pop end
    function c:ChangePopulation(x,recalc)assert(recalc);if not self.failPop then self.pop=self.pop+x end end
    function c:IsRazing()return self.razing end
    function c:IsResistance()return self.resisting end
    function c:IsPuppet()return self.puppet end
    local plot={city=c}
    function plot:GetPlotIndex()return n end
    function plot:GetPlotCity()return self.city end
    w.plots[n]=plot
    p.towns[id]=c
   end
  end
 end
 for key in ("Boost Panel Town Queue Stock Draft Fund DraftInfo FundInfo Hint Confirm Close"):gmatch("%w+") do
  local c={hide=true}
  function c:SetHide(v) self.hide=v end
  function c:SetText(v) self.text=v end
  function c:SetDisabled(v) self.disabled=v end
  function c:SetToolTipString(v) self.tip=v end
  function c:RegisterCallback(_,f) self.click=f end
  g.ui[key]=c
 end
 local function plot(n)return w.plots[n]end
 local env={GameInfo={GameSpeeds={[0]={Type="GAMESPEED_MARATHON"},[1]={Type="GAMESPEED_EPIC"},[2]={Type="GAMESPEED_STANDARD"},[3]={Type="GAMESPEED_QUICK"}},Eras={ERA_MODERN={ID=5}}},GameEvents={TeamSetEra=g.era,PlayerDoTurn=g.begin},GameDefines={MAX_MAJOR_CIVS=22},Controls=g.ui,Players=w.ps,Map={GetPlotByIndex=plot,GetPlot=plot,GetNumPlots=function()return 20 end},
   Mouse={eLClick=1},KeyEvents={KeyDown=2},Keys={VK_ESCAPE=27},
   Events={SerialEventEnterCityScreen=evt(),SerialEventExitCityScreen=g.exit,SerialEventCityInfoDirty=g.dirty,SerialEventCityScreenDirty=evt(),GameplaySetActivePlayer=g.swap,GameplayAlertMessage=function(s)table.insert(g.alerts,s)end},
   ContextPtr={SetInputHandler=function(_,f)g.key=f end,SetUpdate=function(_,f)g.tick=f end},
   
   Modding={OpenSaveData=function()return {GetValue=function(k)return w.save[k]end,SetValue=function(k,v)if not g.badSave and g.reject~=k then w.save[k]=v end end} end},
   Locale={ConvertTextKey=function(s)return s end},print=function(s)table.insert(g.log,s)end,
   UI={IsCityScreenUp=function()return g.cityScreen end,IsCityScreenViewingMode=function()return g.viewing end,
       GetHeadSelectedCity=function()return g.selected end},
   Game={GetGameSpeedType=function() return w.speed end,GetGameTurn=function()return w.turn end,GetActivePlayer=function()return g.active end,IsNetworkMultiPlayer=function()return not g.localGame end},
   Network={SendRenameCity=function(id,raw)
      if g.sendFails then return false end
      table.insert(g.orders,{g.active,id,raw}) end}}
 setmetatable(env,{__index=_G});setfenv(assert(loadfile(file)),env)()
 function g:open(j)
   if not self.ui.Panel.hide then self.ui.Close.click() end
   self.selected=w.ps[self.active].towns[j or 1]
   self.tick(.4)
   assert(not self.ui.Boost.hide and not self.ui.Boost.disabled,self.log[#self.log])
   self.ui.Boost.click()
   assert(not self.ui.Panel.hide,self.log[#self.log])

 end
 function g:order(k,j)
   self:open(j)
   local old=#self.orders
   assert(not self.ui[k].disabled,self.ui[k.."Info"].text)
   self.ui[k].click()
   assert(not self.ui.Confirm.disabled,self.log[#self.log])
   self.ui.Confirm.click();self.ui.Confirm.click()
   assert(#self.orders==old+1,self.log[#self.log])
   return self.orders[#self.orders]
 end
 function g:echo(a)
   for _,c in ipairs(w.ps[a[1]].towns) do
      if c.id==a[2] and c.owner==a[1] then c.name=a[3] end
   end
   self.dirty.fire()
   self.tick(.4)
 end
 g.p=w.ps[active];g.c=g.p.towns[1]
 return g
end
local a,b=make(0),make(1)
a.c.pop=1;b.world.ps[0].towns[1].pop=1
a:open();assert(a.ui.Draft.disabled and not a.ui.Fund.disabled)
local x=a:order("Fund")
assert(a.c.stock==0 and a.p.cash==500)
b.cityScreen=false
for _,g in ipairs({a,b}) do
 g:echo(x);g:echo(x)
 local p=g.world.ps[0]
 assert(p.towns[1]:GetNameKey()=="TXT_KEY_CITY_NAME_1")
 assert(p.cash==250 and p.towns[1].stock==2500,g.log[#g.log])
 assert(p.towns[1].pop==1 and g.world.ps[1].cash==500)
end
assert(a.log[#a.log]==b.log[#b.log])
a:open();assert(a.ui.Draft.disabled and a.ui.Fund.disabled)
a=make(0,a.world);a:open();assert(a.ui.Fund.disabled)
a.world.turn=1;a:echo(x);assert(a.p.cash==250)
a:open();assert(a.ui.Fund.disabled and a.ui.FundInfo.text:find("500"))
a.world.turn=2;a:open();assert(a.ui.Fund.disabled and a.ui.FundInfo.text:find("500"))
a:open(2);assert(a.ui.Fund.disabled and a.ui.FundInfo.text:find("500"))
a.p.cash=500
a:echo(a:order("Fund",2));assert(a.p.cash==0 and a.p.towns[2].stock==2500)
a.c.pop=8
for j=1,3 do
 a.world.turn=a.world.turn+1
 a:echo(a:order("Draft"))
 assert(a.c.pop==8-j*(j+1)/2 and a.p.cash==0)
 a:open();assert(a.ui.Fund.disabled and a.ui.Draft.disabled)
 a=make(0,a.world)
end
a.world.turn=99;a:open();assert(a.ui.Draft.disabled and a.ui.DraftInfo.text:find("5 population") and a.ui.FundInfo.text:find("1000"))
print("PASS two clients, turn zero, replay, 500 starting gold, empire prices and city limits, 1/2/3 citizens, shared limit, reload")
local g=make(0);g.p.cash=4250
for i=0,3 do
 g.world.turn=i
 g:open();assert(g.ui.FundInfo.text:find(tostring(250*2^i)))
 g:echo(g:order("Fund"))
end
assert(g.p.cash==500)
g.world.turn=4
g.c.id=11;g.c.owner=1;g.world.ps[1].towns[1]=g.c;g.active=1;g.swap.fire()

g:open();assert(g.ui.FundInfo.text:find("250 "))
g.active=0;g.swap.fire();g:open(2);assert(g.ui.FundInfo.text:find("4000"))
g.active=1;g.swap.fire()
g.c.found=4;g:open();assert(g.ui.FundInfo.text:find("250 "))
print("PASS 250/500/1000/2000, changed owner and city ID, new settlement on same site")
for _,kind in ipairs({"Unit","Building","World wonder","National wonder"}) do
 local h=make(0)
 if kind~="Unit" then h.c.unit=-1;h.c.building=({Building=1,["World wonder"]=2,["National wonder"]=3})[kind] end
 h.c.rate=1234
 h:echo(h:order("Draft"));assert(h.c.stock==6100 and h.c.pop==7)
 h.world.turn=1;h.c.stock=49700;h:open();h.ui.Fund.click()
 assert(h.ui.Hint.text:find("Only 3 of 61 fits") and h.ui.Hint.text:find("500 gold"))
 h.ui.Confirm.click();h:echo(h.orders[2]);assert(h.c.stock==50000 and h.p.cash==250)
end
print("PASS units, buildings, world and national wonder queues, fractional yields, capped bonus, full price")
for _,case in ipairs({"cash","pop","queue","turn","rate","stock","owner","id","token","malformed","failName","newSite","end","razing","resisting","puppet","badSave","failProd","failGold","failPop"})do
 local h=make(0)
 local z=h:order((case=="pop" or case=="failPop") and "Draft" or "Fund")
 if case=="cash" then h.p.cash=249 elseif case=="pop" then h.c.pop=1
 elseif case=="queue" then h.c.unit=88 elseif case=="turn" then h.world.turn=1
 elseif case=="rate" then h.c.rate=701 elseif case=="stock" then h.c.stock=100
 elseif case=="owner" then h.c.owner=1 elseif case=="id" then z[2]=0 elseif case=="token" then z[3]=z[3].."1"
 elseif case=="malformed" then z[3]="C5EP11T100Nbob"
 elseif case=="failName" then h.c.failName=true
 elseif case=="newSite" then h.c.found=101
 elseif case=="end" then h.p.ended=true elseif case=="badSave" then h.badSave=true
 elseif case=="failGold" then h.p.failGold=true else h.c[case]=true end
 local old=h.p.cash.."/"..h.c.stock.."/"..h.c.pop
 h:echo(z)
 assert(old==h.p.cash.."/"..h.c.stock.."/"..h.c.pop,case)
 if (case:find("fail") and case~="failName") or case=="badSave" then h:open();assert(not h.ui.Fund.disabled and not h.ui.Draft.disabled)end
end
print("PASS 20 invalid orders and failure cases, including failed saves, rejected payments and recovery")
local h=make(0)
h.c.unit=-1;h:open();assert(h.ui.Draft.disabled and h.ui.Fund.disabled)
h.c.unit=3;h.c.rate=0;h:open();assert(h.ui.Draft.disabled and h.ui.Fund.disabled)
h.c.rate=200;h:open();h.ui.Draft.click();h.selected=h.p.towns[2];h.ui.Confirm.click()
assert(#h.orders==0 and h.ui.Panel.hide)
h:open();h.ui.Draft.click();h.c.stock=200;h.ui.Confirm.click();assert(#h.orders==0)
assert(h.key(2,27) and h.ui.Panel.hide)
h:order("Fund");h.tick(9);assert(h.alerts[1]:find("No confirmation"))
h.cityScreen=false;h.exit.fire();h.tick(1);assert(h.ui.Boost.hide and h.ui.Panel.hide)
h.cityScreen=true;h.viewing=true;h.tick(1);assert(h.ui.Boost.hide)
h.viewing=false;h.selected=h.world.ps[1].towns[1];h.tick(1);assert(h.ui.Boost.hide)
h.selected=nil;h.tick(1);assert(h.ui.Boost.hide)
local solo=make(0)
solo.localGame=true;solo:open();solo.ui.Fund.click();solo.ui.Confirm.click()
assert(solo.p.cash==250 and #solo.orders==0 and solo.c.stock==2500)
local sent=make(0)
sent.sendFails=true;sent:open();sent.ui.Fund.click();sent.ui.Confirm.click()
assert(sent.p.cash==500 and sent.c.stock==0 and #sent.orders==0)
print("PASS city only, no unit APIs, unsupported queues, screen exit and switch, foreign city, timeout, hotseat, send failure")
for _,name in ipairs({"TXT_KEY_CITY_NAME_PARIS","Québec","Nürnberg Z123","Osaka","C5EP1Custom","São Paulo"}) do
 local a,b=make(0),make(1)
 a.c.name=name;b.world.ps[0].towns[1].name=name
 local order=a:order("Fund")
 b:echo(order);a:echo(order)
 assert(a.c.name==name and b.world.ps[0].towns[1].name==name and b.world.ps[0].cash==250)
 assert(a.log[#a.log]==b.log[#b.log])
end
print("PASS localised and custom city name round trips on two simulated peers")

local d=make(0)
d.c.pop=16
for cost=1,5 do
 d.world.turn=cost*10
 d:open()
 assert(d.ui.DraftInfo.text:find('^'..cost..' citizen'))
 assert(d.ui.DraftInfo.text:find((6-cost)..'/5 remaining'))
 d.ui.Draft.click()
 if cost<5 then assert(d.ui.Hint.text:find('Next use costs '..(cost+1)..' citizens'))
 else assert(d.ui.Hint.text:find('Final use of Emergency Conscription')) end
 d.ui.Confirm.click()
 d:echo(d.orders[#d.orders])
 d=make(0,d.world)
end
assert(d.c.pop==1 and d.p.cash==500 and d.c.stock==12500)
d.world.turn=100;d.c.pop=99;d:open()
assert(d.ui.Draft.disabled and d.ui.DraftInfo.text:find('0/5 remaining'))
d:echo(d:order('Fund'));assert(d.p.cash==250)
d.world.turn=101;d:open(2)
assert(d.ui.Draft.disabled and d.ui.FundInfo.text:find('500') and d.ui.FundInfo.text:find('4/5 remaining'))
print("PASS 1/2/3/4/5, one survivor, five uses, reload, other city and independent funding")

local e=make(0)
e.p.cash=249;e:open();assert(e.ui.Fund.disabled and e.ui.FundInfo.text:find("250"))
e.p.cash=250;e:open();assert(not e.ui.Fund.disabled and e.ui.Fund.tip:find("250 gold"))
e:echo(e:order("Fund"));assert(e.p.cash==0)
e=make(0,e.world);e.world.turn=1;e.p.cash=499;e:open();assert(e.ui.Fund.disabled)
e.p.cash=500;e:echo(e:order("Fund"));assert(e.p.cash==0)
e.world.turn=2;e:open();assert(e.ui.FundInfo.text:find("1000"))
print("PASS State Funding boundaries 249/250 and 499/500 plus saved price and tooltip")

-- One capital, both types alternating. Each activation grants five turns.
local m=make(0)
m.p.cash=4250;m.c.pop=18;m.c.need=1000;m.c.rate=400
for j,key in ipairs({"Draft","Fund","Draft","Fund","Fund","Draft","Draft","Fund"}) do
 m.world.turn=j-1
 m:open()
 local turns=5
 assert(m.ui[key.."Info"].text:find("20 ") and m.ui.Hint.text:find("5 turns"))
 local before=m.c.stock
 m:echo(m:order(key))
 assert(m.c.stock-before==turns*400)
 m:open();assert(m.ui.Fund.disabled and m.ui.Draft.disabled)
 m=make(0,m.world)
 if j==6 then assert(m.c.stock==12000 and m.p.cash==2500 and m.c.pop==12) end
end
m.world.turn=8;m.p.cash=4000;m.p.towns[2].pop=17;m:open(2)
assert(m.ui.FundInfo.text:find("4000 gold") and m.ui.DraftInfo.text:find("5 citizens"))
print("PASS 30 turns from six boosts, independent costs after reload, fifth prices in another city")
local lim=make(0)
lim.p.cash=1750;lim.c.need=100;lim.c.rate=501
for j=0,1 do lim.world.turn=j;lim:echo(lim:order("Fund")) end
lim.world.turn=2;lim.c.stock=8175;lim:open()
lim.ui.Fund.click();assert(lim.ui.Hint.text:find("Only 18 of 25 fits"))
lim.ui.Confirm.click();lim:echo(lim.orders[3])
assert(lim.c.stock==9975 and lim.p.cash==0)
print("PASS third funding capped on fractional progress with no spill and full price")
local cutoff="C5UEP1_ModernTurn"
for _,ai in ipairs({false,true})do
 local h=make(0)
 h.world.turn=145
 local rival=h.world.ps[1]
 rival.ai=ai;rival.era=4;rival.team=8
 h.era.fire(8,4,true);h:open();h.ui.Draft.click()
 h.era.fire(12,5,true);assert(not h.ui.Panel.hide and not h.world.save[cutoff])
 -- TeamSetEra may arrive just before GetCurrentEra reflects the transition.
 h.era.fire(8,5,false)
 assert(h.ui.Boost.hide and h.ui.Panel.hide and h.world.save[cutoff]==145)
 h.ui.Confirm.click()
 assert(#h.orders==0 and h.p.cash==500 and h.c.pop==8 and h.c.stock==0)
 h.world.turn=146;h.era.fire(8,6,true)
 assert(h.world.save[cutoff]==145 and #h.alerts==1)
 rival.dead=true
 h=make(0,h.world);h.selected=h.c;h.tick(.5)
 assert(h.ui.Boost.hide and h.ui.Panel.hide)
end
print("PASS immediate human or AI cutoff, pre-transition signal, non-major teams, pending confirmation, no reset after elimination or reload")
for _,flag in ipairs({"dead","minor","barbarian"})do
 local h=make(0);local rival=h.world.ps[1];rival[flag]=true;rival.era=6
 h.era.fire(1,6,true);h.begin.fire(0);h:open()
 assert(not h.world.save[cutoff])
end
for _,era in ipairs({5,6,7})do
 local h=make(0)
 h.world.ps[0].era=era;h.selected=h.c;h.tick(.5)
 assert(h.ui.Boost.hide)
 h.begin.fire(0);assert(h.world.save[cutoff]==0)
 h=make(0,h.world);h.world.ps[0].era=1;h.selected=h.c;h.tick(.5);assert(h.ui.Boost.hide)
end
print("PASS Modern and later starts, turn zero save, minor and barbarian excluded")
for _,method in ipairs({"Draft","Fund"})do
 local a,b=make(0),make(1)
 local req=a:order(method)
 for _,h in ipairs({a,b}) do
  h.world.ps[1].era=5
  h:echo(req)
  local p=h.world.ps[0]
  assert(p.cash==500 and p.towns[1].pop==8 and p.towns[1].stock==0)
  assert(p.towns[1]:GetNameKey()=="TXT_KEY_CITY_NAME_1" and not h.world.save.C5UEP2_Empire_0 and not h.world.save.C5UEP2_City_1_0)
  h.begin.fire(0);assert(h.world.save[cutoff]==0)
 end
end
print("PASS in-flight orders rejected across two clients, restored city names, no costs or usage increment")
do
 local j=make(0,nil,3)
 j.world.turn=1
 j.p.cash=503
 j.c.name="Jakarta"
 j.c.stock=600
 j.c.need=46
 j.c.rate=600
 j.c.pop=1
 j:open()
 assert(j.ui.Draft.disabled and not j.ui.Fund.disabled)
 assert(j.ui.FundInfo.text:find("175 gold") and j.ui.FundInfo.text:find("30"))
 j.ui.Fund.click()
 for i=1,20 do
  j.tick(.25)
  assert(j.ui.Confirm.text=="Spend 175 gold" and not j.ui.Confirm.disabled,j.ui.Confirm.text)
 end
 assert(j.p.cash==503 and j.c.stock==600)
 j.ui.Confirm.click()
 j:echo(j.orders[1])
 assert(j.p.cash==328 and j.c.stock==3600 and j.c.name=="Jakarta")
 print("PASS Jakarta Worker 6/46 at +6, population 1, 503 gold, click, wait 5s, confirm, 36/46 and 328 gold on Quick")
end
do
 local a=make(0)
 a:open()
 assert(a.ui.Boost.hide and a.ui.Confirm.hide)
 assert(not a.ui.Fund.hide and not a.ui.Draft.hide and not a.ui.Close.hide)
 a.ui.Fund.click()
 assert(not a.ui.Confirm.hide and a.ui.Confirm.text=="Spend 250 gold")
 a.ui.Close.click()
 for _,k in ipairs({"Panel","Confirm","Draft","Fund","Close"})do assert(a.ui[k].hide,k)end
 assert(a.p.cash==500 and a.c.stock==0 and #a.orders==0)
 a.tick(.3)
 assert(not a.ui.Boost.hide)
 a:open();a.ui.Draft.click()
 assert(not a.ui.Confirm.hide and a.ui.Confirm.text=="Spend 1 citizen")
 a.ui.Fund.click()
 assert(not a.ui.Confirm.hide and a.ui.Confirm.text=="Spend 250 gold")
 a.c.rate=1000;a.tick(.3)
 assert(a.ui.Confirm.hide and a.ui.Confirm.disabled)
 a.ui.Confirm.click()
 assert(#a.orders==0)
 assert(a.key(2,27) and a.ui.Fund.hide and a.ui.Close.hide)
 print("PASS T7 launcher, payment visibility, switch, cancel, stale selection and Escape")
end
do
 local a,b=make(0),make(1)
 a.p.cash=3000;b.world.ps[0].cash=3000
 local function both(k,j)
  local o=a:order(k,j)
  a:echo(o);b:echo(o);b:echo(o)
  assert(a.p.cash==b.world.ps[0].cash)
  assert(a.world.save.C5UEP2_Empire_0==b.world.save.C5UEP2_Empire_0)
 end
 both("Fund",1)
 a:open(2);assert(a.ui.FundInfo.text:find("500 gold") and a.ui.DraftInfo.text:find("1 citizen"))
 both("Fund",2)
 assert(a.p.cash==2250 and a.world.save.C5UEP2_Empire_0=="0:2")
 a:open();assert(a.ui.Draft.disabled and a.ui.Fund.disabled)
 b:open();assert(b.ui.FundInfo.text:find("250 gold") and b.ui.DraftInfo.text:find("1 citizen"))
 a,b=make(0,a.world),make(1,b.world)
 a.world.turn=1;b.world.turn=1
 a:open(2);assert(a.ui.FundInfo.text:find("1000 gold") and a.ui.FundInfo.text:find("3/5 remaining"))
 both("Draft",2);both("Draft",1)
 assert(a.c.pop==6 and a.p.towns[2].pop==7 and a.world.save.C5UEP2_Empire_0=="2:2")
 a.world.turn=2;b.world.turn=2
 both("Fund",1);both("Draft",2)
 assert(a.p.cash==1250 and a.p.towns[2].pop==4 and a.world.save.C5UEP2_Empire_0=="3:3")
 for _,p in ipairs({a.p,b.world.ps[0]}) do
  assert(p.towns[1].stock==7500 and p.towns[2].stock==7500)
 end
 print("PASS two cities per turn on two peers, separate empires, flat five turns on both tracks, reload, 1750 gold and 6 citizens")
end
do
 local a=make(0)
 a.p.cash=3000
 local stale=a:order("Fund",2)
 a=make(0,a.world)
 a:echo(a:order("Fund",1))
 a:echo(stale)
 assert(a.p.cash==2750 and a.p.towns[2].stock==0)
 a:open(2);assert(a.ui.FundInfo.text:find("500 gold"))
 a.ui.Fund.click();assert(a.ui.Hint.text:find("1000 gold") and a.ui.Hint.text:find("empire%-wide"))
 a.ui.Confirm.click();a:echo(a.orders[#a.orders])
 assert(a.p.cash==2250)
 a.world.turn=1
 a.c.found=1
 a:open(1);assert(a.ui.FundInfo.text:find("1000 gold") and a.ui.FundInfo.text:find("3/5 remaining"))
 a:echo(a:order("Draft",1))
 a.c.owner=1;a.world.ps[1].towns[1]=a.c;a.active=1;a.swap.fire()
 a:open();assert(a.ui.Fund.disabled and a.ui.Draft.disabled)
 a.world.turn=2;a:open()
 assert(a.ui.FundInfo.text:find("250 gold") and a.ui.DraftInfo.text:find("1 citizen"))
 print("PASS stale cross-city price rejected, fresh settlement keeps price, conquest keeps turn lock and uses new owner's prices")
end
do
 for _,k in ipairs({"C5UEP2_Empire_0","C5UEP2_City_2_0"})do
  local a=make(0)
  a.p.cash=3000;a:echo(a:order("Fund"))
  a.reject=k;a:echo(a:order("Fund",2))
  assert(a.p.cash==2750 and a.p.towns[2].stock==0 and a.world.save.C5UEP2_Empire_0=="0:1")
  a.reject=nil
  a:echo(a:order("Fund",2));assert(a.p.cash==2250)
  a.world.turn=1;a.p.failGold=true;a:echo(a:order("Fund"))
  assert(a.p.cash==2250 and a.c.stock==2500 and a.world.save.C5UEP2_Empire_0=="0:2")
  a.p.failGold=false;a:echo(a:order("Fund"));assert(a.p.cash==1250)
 end
 print("PASS city and empire save failures, previous prices retained, payment rollback and successful retry")
end
do
 local a=make(0)
 a.p.cash=1750;a.c.rate=1000;a.c.need=200
 for j=0,1 do a.world.turn=j;a:echo(a:order("Fund")) end
 a.world.turn=2;a.c.stock=17000
 a:open();a.ui.Fund.click();assert(a.ui.Hint.text:find("Only 30 of 50 fits"))
 a.ui.Confirm.click();a:echo(a.orders[3])
 assert(a.c.stock==20000 and a.p.cash==0)
 a.c.unit=17;a.c.stock=0;a.world.turn=3
 a=make(0,a.world);a.tick(1);a:open()
 assert(a.c.stock==0 and a.ui.FundInfo.text:find("2000 gold"))
 print("PASS five-turn funding, 30 of 50 added, no emergency surplus after queue change and reload, full price paid")
end
for speed=0,3 do
 local a,b=make(0,nil,speed),make(1,nil,speed)
 local base=({[0]=500,[1]=350,[2]=250,[3]=175})[speed]
 for _,g in ipairs({a,b}) do
  g.world.ps[0].cash=base*31
  for _,c in ipairs(g.world.ps[0].towns) do c.pop=16;c.need=5000;c.rate=2000 end
 end
 local last
 for j=1,5 do
  a.world.turn=j-1;b.world.turn=j-1
  for slot,key in ipairs({"Fund","Draft"})do
   local cost=slot==1 and base*2^(j-1) or j
   local city=a.p.towns[slot]
   local initial=slot==1 and a.p.cash or city.pop
   if slot==1 then a.p.cash=cost-1 else city.pop=cost end
   a:open(slot);assert(a.ui[key].disabled)
   if slot==1 then a.p.cash=initial else city.pop=initial end
   a:open(slot)
   assert(a.ui[key.."Info"].text:find("^"..cost.." "))
   assert(a.ui[key.."Info"].text:find((6-j).."/5 remaining"))
   a.ui[key].click()
   if j==5 then assert(a.ui.Hint.text:find("Final use") and not a.ui.Hint.text:find("Next use"))end
   local o=a:order(key,slot)
   if j==5 and slot==1 then last=o end
   a:echo(o);b:echo(o);b:echo(o)
   for _,world in ipairs({a.world,b.world}) do
    local p=world.ps[0]
    assert(p.towns[slot].stock==j*10000 and p.cash==base*(32-2^j))
    assert(p.towns[2].pop==16-(j-2+slot)*(j-1+slot)/2)
   end
  end
  a,b=make(0,a.world),make(1,b.world)
 end
 assert(a.p.cash==0 and a.p.towns[2].pop==1)
 a.world.turn=10;a.p.cash=99999;a.c.pop=200
 a:echo(last);a:open()
 assert(a.ui.Fund.disabled and a.ui.Draft.disabled and a.ui.Hint.text:find("all ten"))
 assert(a.ui.FundInfo.text:find("0/5 remaining") and a.ui.DraftInfo.text:find("0/5 remaining"))
 a.ui.Fund.click();a.ui.Draft.click();a.ui.Confirm.click()
 assert(a.p.cash==99999 and a.c.pop==200 and #a.orders==0 and a.world.save.C5UEP2_Empire_0=="5:5")
 b:open();assert(b.ui.FundInfo.text:find("5/5 remaining") and b.ui.DraftInfo.text:find("5/5 remaining"))
 print("PASS speed "..speed..", both clients, 50 turns worth of production for "..(base*31).." gold and 15 citizens, both caps, reload, opponent and replay")
end
