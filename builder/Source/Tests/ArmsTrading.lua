local mockPanel=dofile((arg[0]:match("^(.*[/])") or "").."UnitPanelMock.lua")
local path=assert(arg[1])
local function evt()
 local e={}
 function e.Add(f)e.f=f end
 return e
end
local function client(active,old)
 local g={active=active,players={},teams={},all={},ui={},queue={},alerts={},logs={},turn=old and old.turn or 0,save=old and old.save or {},plot={owner=1}}
 local UI=g.ui
 for n in ("Sell Inbox Panel Heading Parties Unit Edit Price Cost Hint Confirm Reject"):gmatch("%w+")do
    local c={};UI[n]=c
    function c:SetHide(x)self.hide=x end
    function c:SetDisabled(x)self.disabled=x end
    function c:SetText(x)self.text=x end
    function c:GetText()return self.text end
    function c:SetToolTipString(x)self.tip=x end
    function c:RegisterCallback(_,f)self.click=f end
 end
 g.selectEvent=evt();g.dirty=evt()
 local hook,begin,swap=evt(),evt(),evt()
 local plot=g.plot
 function plot:GetOwner()return self.owner end
 function plot:GetNumUnits()return #g.all end
 function plot:GetUnit(i)return g.all[i+1] end
 local function make(owner,id)
    local u={owner=owner,id=id,x=4,y=5,hp=100,kind=2,born=0,moves=120}
    function u:GetOwner()return self.owner end
    function u:IsPromotionReady()return self.ready or false end
    function u:GetID()return self.id end
    function u:GetDomainType()return self.domain or 0 end
    function u:IsCombatUnit()return not self.civilian end
    function u:IsEmbarked()return self.embarked end
    function u:IsCargo()return self.cargo end
    function u:HasCargo()return self.loaded end
    function u:IsDelayedDeath()return self.dead end
    function u:IsBusy()return self.busy end
    function u:IsAttacking()return self.attacking end
    function u:IsInCombat()return self.fighting end
    function u:IsTrade()return self.trade end
    function u:GetUnitType()return self.kind end
    function u:GetGameTurnCreated()return self.born end
    function u:GetX()return self.x end
    function u:GetY()return self.y end
    function u:GetPlot()return plot end
    function u:GetCurrHitPoints()return self.hp end
    function u:SetMoves(n)self.moves=n end
    function u:CanGift(v,t)assert(v==0 and t==1);return not self.reject end
    function u:CanDoCommand(cmd,a,b,vis,busy)
       if g.missing then return false end
       return hook.f(self.owner,self.id,cmd,a,b,self.x,self.y,vis==1) and not self.veto
    end
    function u:DoCommand(cmd,a,b)
       assert(cmd==8 and a==-1 and b==-1)
       if not self:CanDoCommand(cmd,a,b,0,1) or g.failGift then return end
       local v=make(plot.owner,9001); v.hp=self.hp;v.kind=self.kind;v.promoted=self.promoted
       table.insert(g.all,v);self.dead=true;g.bought=v
       g.players[plot.owner].units[v.id]=v
    end
    return u
 end
 for i=0,2 do
    local p={gold=500,units={}}
    local team={}
    function team:IsHasMet(id)return not g.stranger end
    function team:IsAtWar(id)return g.war end
    g.teams[i]=team
    function p:IsAlive()return not self.dead end
    function p:IsHuman()return not self.ai end
    function p:IsMinorCiv()return self.minor end
    function p:IsBarbarian()return false end
    function p:IsTurnActive()return not self.ended end
    function p:GetGold()return self.gold end
    function p:ChangeGold(n)self.gold=self.gold+n end
    function p:GetTeam()return i end
    function p:GetCivilizationShortDescription()return "Player "..i end
    function p:GetCapitalCity()
       if not self.noCapital then return {GetUnitPurchaseCost=function(_,k) assert(k==2); return 180 end} end
    end
    function p:GetUnitByID(id)return self.units[id] end
    p.unit=make(i,10243);p.units[10243]=p.unit
    g.players[i]=p
 end
 g.u=g.players[0].unit
 g.u.promoted=true
 g.all={g.u}
 g.selected=g.players[active].unit
 g.hook=hook
 g.begin=begin
 g.swap=swap
 local env={
    GameDefines={MAX_MAJOR_CIVS=22},CommandTypes={COMMAND_WAKE=3,COMMAND_GIFT=8},GameMessageTypes={GAMEMESSAGE_DO_COMMAND=42},
    Players=g.players,Teams=g.teams,Controls=UI,DomainTypes={DOMAIN_LAND=0,DOMAIN_SEA=1},
    Mouse={eLClick=1},KeyEvents={KeyDown=2},Keys={VK_ESCAPE=27},
    GameInfo={Units={[2]={Description="Scout"}}},Locale={ConvertTextKey=function(x)return x end},
    Modding={OpenSaveData=function()return {SetValue=function(k,v)if not g.noWrite then g.save[k]=v end end,GetValue=function(k)return g.save[k] end} end},
    GameEvents={CanDoCommand=hook,PlayerDoTurn=begin},
    Events={UnitSelectionChanged=g.selectEvent,SerialEventUnitInfoDirty=g.dirty,GameplaySetActivePlayer=swap,GameplayAlertMessage=function(m)table.insert(g.alerts,m)end},
    UI={GetHeadSelectedUnit=function()return g.selected end,IsCityScreenUp=function()return g.city end},
    ContextPtr={SetInputHandler=function(_,f)g.key=f end,SetUpdate=function(_,f)g.tick=f end},
    Game={GetActivePlayer=function()return g.active end,GetGameTurn=function()return g.turn end,
      IsNetworkMultiPlayer=function()return not g.hot and not g.solo end,IsHotSeat=function()return g.hot end,
      SelectionListGameNetMessage=function(msg,cmd,a,b,f,alt,shift)
        assert(msg==42 and cmd==3 and f==0 and not alt and not shift)
        table.insert(g.queue,{g.active,g.selected.id,cmd,a,b,4,5,false})
      end},
    print=function(s)table.insert(g.logs,s);if s:find("error") and not g.noWrite then error(s)end end
 }
 mockPanel(env,g,{UI.Sell,UI.Inbox},"Secondary")
 setmetatable(env,{__index=_G});setfenv(assert(loadfile(path)),env)()
 function g:step()self.tick(0.4)end
 function g:echo(pkt)
   assert(self.hook.f(unpack(pkt))==false)
   self:step()
 end
 function g:order(n)
   self:step();assert(not UI.Sell.hide and not UI.Sell.disabled,UI.Sell.tip)
   UI.Sell.click();assert(not UI.Panel.hide)
   if not self.players[0].noCapital then assert(UI.Price.text=="180") end
   UI.Price:SetText(tostring(n));self:step();UI.Confirm.click()
   return self.queue[#self.queue]
 end
 function g:review()
   self:step();assert(not UI.Inbox.hide);UI.Inbox.click();assert(not UI.Panel.hide)
 end
 function g:unchanged()
    assert(not self.u.dead and not self.bought and self.players[0].gold==500 and self.players[1].gold==500)
 end
 function g:sold(n)
    assert(self.bought and self.bought.owner==1 and self.bought.promoted and self.bought.moves==0 and self.u.dead)
    assert(self.players[0].gold==500+n and self.players[1].gold==500-n and #self.all==2)
 end
 g:step()
 return g
end
local function pair(n)
 local a,b=client(0),client(1)
 local offer=a:order(n)
 assert(offer);a:unchanged();b:unchanged()
 a:echo(offer);b:echo(offer);b:review()
 return a,b,offer
end
do
 local g=client(0)
 assert(not g.ui.Sell.hide)
 g.selected.ready=true;g.selectEvent.f();assert(g.ui.Sell.hide)
 g.ui.Sell.click();assert(g.ui.Panel.hide and #g.queue==0)
 g:step();g:step();assert(g.ui.Sell.hide and g.ui.Inbox.hide)
 g.selected.ready=false;g.dirty.f();g:step();assert(not g.ui.Sell.hide)
 g.selected.ready=1;g.dirty.f();assert(g.ui.Sell.hide)
 g.selected=nil;g.selectEvent.f();g:step();assert(g.ui.Sell.hide)
 g.selected=g.u;g.u.ready=0;g:step();assert(not g.ui.Sell.hide)
 local seller,buyer=client(0),client(1)
 local pkt=seller:order(175);seller:echo(pkt);buyer:echo(pkt)
 for _,c in ipairs({seller,buyer})do
  c.selected.ready=true;c.dirty.f();c:step()
  assert(c.ui.Inbox.hide and c.ui.Sell.hide)
  c.ui.Sell.click();if c.ui.Inbox.click then c.ui.Inbox.click() end;assert(c.ui.Panel.hide)
  c.selected.ready=false;c:step()
 end
 assert(seller.ui.Sell.text=="View Offer" and not seller.ui.Sell.hide)
 assert(#buyer.queue==0);buyer:review();buyer.ui.Confirm.click()
 for _,c in ipairs({seller,buyer})do c:echo(buyer.queue[1]);c:sold(175) end
 print("PASS promotion priority over Sell, View and Review Offer, stale click, offer retained and settled once")
end
do
 local a=client(0)
 assert(a.ui.Sell.icon=="C5USell64.dds" and a.panel.h==218)
 a.ui.Sell.click();assert(not a.ui.Panel.hide)
 a.popup=true;a.popupOpened();assert(a.ui.Sell.hide and a.ui.Panel.hide)
 for j=1,6 do a:step();a.ui.Sell.click();assert(a.ui.Panel.hide and a.ui.Sell.hide) end
 a.popup=false;a:step();assert(not a.ui.Sell.hide and #a.panel.items==1)
 local buyer=client(1);local offer=a:order(200);buyer:echo(offer)
 assert(buyer.ui.Inbox.icon=="C5UOffer64.dds" and buyer.ui.Inbox.tip:find("200"))
 buyer.popup=true;buyer.popupOpened();buyer:step()
 assert(buyer.ui.Inbox.hide and buyer.ui.Sell.hide and buyer.panel.h==180)
 buyer.popup=false;buyer:review();assert(not buyer.ui.Panel.hide and buyer.panel.h==256)
 print("PASS active Scout and research popup, dismissed offer editor, two native trade icons and original offer restored")
end
for _,n in ipairs({1,100,180,500})do
 local a,b,offer=pair(n)
 assert(b.ui.Cost.text:find(tostring(n).." ",1,true)==1)
 b.ui.Confirm.click();a:unchanged();b:unchanged()
 local accept=assert(b.queue[1])
 for _,g in ipairs({a,b})do
    g:echo(accept);g:sold(n)
    g:echo(accept);g:echo(offer);g:sold(n)
    local r=client(0,g);r:echo(offer);r:echo(accept);r:unchanged()
 end
end
print("PASS independent peers, default price, premium, 1 gold, exact balance, replay, no local settlement on click")
local a,b,p=pair(200)
local r=client(1,b);r:review();r.ui.Confirm.click();r:echo(r.queue[1]);r:sold(200)
b.ui.Reject.click()
local cancel=b.queue[1];a:echo(cancel);b:echo(cancel);a:unchanged();b:unchanged()
local second=a:order(200);assert(second[5]~=p[5])
a:echo(second);a:echo(cancel);a:echo(r.queue[1]);a:unchanged();assert(a.ui.Sell.text=="View Offer")
a.ui.Sell.click();a.ui.Confirm.click();a:echo(a.queue[#a.queue]);a:unchanged();assert(a.ui.Sell.text~="View Offer")
print("PASS reload pending sale, decline, withdrawal, stale accept and identical re-offer with new ID")
for _,bad in ipairs({"x","hp","born","kind","dead","embarked","cargo","loaded","reject","busy","veto","attacking","fighting","civilian","war","stranger","owner","ai","funds","removed","failGift","expired","fake","fm","malformed","noWrite"})do
 local a,b=pair(100);b.ui.Confirm.click();local packet=b.queue[1]
 if bad=="owner" then a.plot.owner=2
 elseif bad=="ai" then a.players[1].ai=true
 elseif bad=="funds" then a.players[1].gold=99
 elseif bad=="removed" then a.players[0].units={}
 elseif bad=="fake" then packet[1]=2
 elseif bad=="malformed" then packet[5]=packet[5]+1
 elseif bad=="fm" then a.save.C5UFM3_0_10243_0="0:80"
 elseif bad=="expired" then a.turn=1;a.begin.f(0)
 elseif bad=="failGift" or bad=="war" or bad=="stranger" or bad=="noWrite" then a[bad]=true
 elseif type(a.u[bad])=="number" then a.u[bad]=a.u[bad]+1
 else a.u[bad]=true end
 a:echo(packet);assert(not a.bought and a.players[0].gold==500 and a.players[1].gold==(bad=="funds" and 99 or 500),bad)
end
print("PASS 26 rejection paths including changed tile/HP, failed gift, save write failure, expiry, spoofed buyer, Forced March and stale quote")
local a,b=pair(501);assert(b.ui.Confirm.disabled and not b.ui.Reject.disabled);b.ui.Confirm.click();assert(#b.queue==0)
b.selected=nil;b:step();assert(b.ui.Confirm.disabled and b.ui.Reject.disabled);assert(b.key(2,27) and b.ui.Panel.hide)
local c=client(0)
for _,bad in ipairs({'','0','-1','1.5','1e2','100000','500 '})do c:order(bad);assert(#c.queue==0);c.ui.Reject.click() end
c.u.domain=1;c.players[0].noCapital=true;c:order(99999);assert(c.queue[1])
c.tick(9);assert(c.alerts[1]:find("No confirmation"))
assert(c.hook.f(0,10243,3,-1,-1,4,5,false) and c.hook.f(0,10243,8,-1,-1,4,5,false))
local d=client(1);d.missing=true;d.active=0;d.selected=d.u;d:step();assert(d.ui.Sell.disabled and d.ui.Sell.tip:find('unavailable'))
d.solo=true;d:step();assert(d.ui.Sell.hide)
local h=client(0);h.hot=true;local o=h:order(100);h:echo(o);h.active=1;h.selected=h.players[1].unit;h.swap.f();h:review();h.ui.Confirm.click();h:echo(h.queue[2]);h:sold(100)
print("PASS invalid prices, unaffordable offers, naval sales, UI close, missing hook, timeout, ordinary gift/wake, hotseat handover")
do
 local h=client(0)
 local previousTypes=GameInfoTypes
 GameInfoTypes={PROMOTION_C5U_RESERVE=91}
 h.u.IsHasPromotion=function(_,k)return k==91 end
 h:step();assert(h.ui.Sell.disabled and h.ui.Sell.tip:find("Mobilise"))
 print("PASS reserve guard rejects Arms Trading")
 GameInfoTypes=previousTypes
end

do
 local a,b=client(0),client(1)
 a.folded=true;a:step();a.ui.Sell.click()
 assert(a.menu=="Secondary" and not a.panel:active(1) and a.ui.Panel.hide and #a.queue==0)
 a.folded=false;assert(a.panel:active(1))
 local packet=a:order(165);a:echo(packet)
 b.folded=true;b:echo(packet)
 assert(not b.panel:active(2) and b.ui.Inbox.icon=="C5UOffer64.dds")
 b.ui.Inbox.click();assert(b.ui.Panel.hide and #b.queue==0)
 b.folded=false;assert(b.panel:active(2));b:review();b.ui.Confirm.click()
 for _,c in ipairs({a,b})do c:echo(b.queue[1]);c:sold(165) end
 print("PASS coin, existing offer and inbox inside Additional Actions, pending offer preserved while folded")
end
