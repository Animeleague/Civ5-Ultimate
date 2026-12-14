-- Lua 5.1. Run against the full TradeLogic.lua. No game files needed.
local src=assert(loadfile(arg[1]))
local function noop()end
local function empty()return noop end
local function ctl()
 return setmetatable({RegisterCallback=function(self,_,cb) self.click=cb end,
 SetVoid1=function(self,x)self.action=x end,SetText=function(self,t)self.text=t end,
 SetHide=function(self,h)self.hidden=h end}, {__index=function()return noop end})
end
Controls=setmetatable({},{__index=function(t,k)local c=ctl();t[k]=c;return c end})
ContextPtr=ctl();ContextPtr.hidden=true
function ContextPtr:IsHidden()return self.hidden end
include=noop;Mouse={eLClick=1};GameOptionTypes={};GameDefines={MAX_CIV_PLAYERS=0,PEACE_TREATY_LENGTH=10}
Locale={ConvertTextKey=function(k)return k end}
GameInfo={Resources=empty,Technologies=empty}
InstanceManager={new=ctl}
local dirty=noop
Events={ClearDiplomacyTradeTable={Add=noop},SerialEventGameDataDirty={Add=function(cb)dirty=cb end}}
TradeableItems={TRADE_ITEM_TECHS=1,TRADE_ITEM_OPEN_BORDERS=2,TRADE_ITEM_GOLD=3,TRADE_ITEM_RESOURCES=4,TRADE_ITEM_DEFENSIVE_PACT=5,TRADE_ITEM_GOLD_PER_TURN=6}
local us,turn,war=0,275,false
Game={GetActivePlayer=function()return us end,GetGameTurn=function()return turn end,GetDealDuration=function()return 30 end,GetPeaceDuration=function()return 10 end,IsOption=function()return false end}
local pending,current,tech,borders,accepted,submitted,refused,claimed,emptyload
Players={};Teams={}
for i=0,2 do
 Players[i]={id=i,GetTeam=function(s)return s.id end}
 Teams[i]={id=i,IsAtWar=function()return war end,GetTeamTechs=function(s)return s end,
 HasTech=function(s,k)return tech[s.id]==k end,IsAllowsOpenBordersToTeam=function(s,k)return borders[s.id]==k end}
end
local deal={items={}}
function deal:ClearItems()self.items={} end
function deal:GetNumItems()return #self.items end
function deal:ResetIterator()self.pos=0 end
function deal:GetNextItem()self.pos=self.pos+1;if self.items[self.pos] then return unpack(self.items[self.pos]) end end
function deal:SetFromPlayer(i) self.from=i end
function deal:SetToPlayer(i)self.to=i end
function deal:GetOtherPlayer(id)return self.from==id and self.to or self.from end
function deal:GetStartTurn()return self.start end
function deal:AddPeaceTreaty(id,d)self.items[#self.items+1]={8,d,-1,0,0,0,false,id} end
local function key(a,b)return 10*a+b end
local function load(d)
 assert(d);deal.items=d.items;deal.from=d.from;deal.to=d.to;deal.start=d.start
end
local function offer(a,b,kind,item,duration)
 return {from=a,to=b,items={{kind,duration or 30,-1,item or 9,0,0,false,a}},start=turn}
end
local function send(d)pending[key(d.from,d.to)]=d end
UI={GetScratchDeal=function()return deal end,
 HasMadeProposal=function(id)
 if claimed then return claimed end
 for _,d in pairs(pending)do if d.from==id then return d.to end end
 return -1 end,
 ProposedDealExists=function(a,b)return pending[key(a,b)]~=nil end,
 LoadProposedDeal=function(a,b)if not emptyload then load(pending[key(a,b)]) end end,
 GetNumCurrentDeals=function(id)return #current end,LoadCurrentDeal=function(_,i)load(current[i+1])end,
 DoFinalizePlayerDeal=function(a,b,ok)
 local d=assert(pending[key(a,b)]);pending[key(a,b)]=nil
 if ok then accepted=accepted+1;current[#current+1]=d else refused=refused+1 end
 dirty()
 end,
 DoProposeDeal=function()
 submitted=submitted+1;send{from=deal.from,to=deal.to,items=deal.items};dirty()
 end}
src()
-- Leave all real button, navigation and deal callbacks in place. Stub rendering.
DoClearTable=noop;DisplayDeal=DoUpdateButtons
local propose,modify,cancel=Controls.ProposeButton,Controls.ModifyButton,Controls.CancelButton
local function reset()
 us=0;war=false;emptyload=false;claimed=nil;pending={};current={};tech={};borders={}
 accepted,submitted,refused=0,0,0;ContextPtr:SetHide(true)
end
local function open(id)OnOpenPlayerDealScreen(id);assert(not ContextPtr.hidden)end
local function blank()
 assert(deal:GetNumItems()==0 and modify.hidden and cancel.hidden and propose.action==1,"stale table")
end
if arg[2]=="reopen" then
 for _,kind in ipairs({1,2})do
  reset()
  local d=offer(1,0,kind)
  send(d);open(1);propose.click(3)
  assert(accepted==1)
  -- Simulate the engine returning the same entry when the panel opens again.
  send(d);open(1)
  print("REOPEN",kind,propose.text,deal:GetNumItems(),not modify.hidden)
  OnBack()
 end
 return
end
for kind=1,6 do
 reset();send(offer(1,0,kind));open(1);assert(propose.action==3 and not modify.hidden)
 propose.click(3);propose.click(3);assert(accepted==1 and #current==1)
 open(1);blank();assert(accepted==1 and refused==0);OnBack()
 us=1;open(0);blank();OnBack()
 reset();send(offer(0,1,kind));open(1);assert(propose.action==2 and modify.hidden)
 pending={};dirty();assert(ContextPtr.hidden);open(1);blank();OnBack()
 reset();send(offer(1,0,kind));open(1);pending={};propose.click(3)
 assert(ContextPtr.hidden and accepted==0);open(1);blank();OnBack()
 reset();send(offer(1,0,kind));open(1);OnModify();assert(propose.action==1)
 deal.items[1][4]=42;propose.click(1);assert(submitted==1 and pending[key(0,1)].items[1][4]==42)
end
for _,kind in ipairs({1,2,5})do
 for _,a in ipairs({0,1})do
  reset();local d=offer(a,1-a,kind);send(d);current={d};open(1)
  assert(deal:GetNumItems()==0 and propose.action==41 and modify.hidden and cancel.hidden)
  assert(accepted==0 and refused==0)
  OnBack();assert(refused==0);open(1);propose.click(41)
  assert(refused==1 and accepted==0 and #current==1 and next(pending)==nil)
  open(1);blank();OnBack()
 end
end
reset();send(offer(1,0,1));tech[0]=9;open(1);assert(propose.action==41)
send(offer(1,0,1,10));propose.click(41);assert(refused==0 and ContextPtr.hidden)
open(1);assert(propose.action==3);cancel.click(1);assert(refused==1)
reset();borders[1]=0;send(offer(1,0,2));open(1);assert(propose.action==41);OnBack()
reset();send(offer(0,1,2));current={offer(0,1,2)};send(offer(1,0,3));open(1)
assert(propose.action==3 and deal.items[1][1]==3);OnBack()
reset();local gift=offer(1,0,3);send(gift);current={gift};open(1)
assert(propose.action==3 and not modify.hidden);OnBack()
reset();send(offer(0,1,3));claimed=-1;open(1);assert(propose.action==2)
propose.click(2);assert(refused==1)
reset();send(offer(1,0,2));open(1);pending={};send(offer(1,0,1));propose.click(3)
assert(accepted==0 and ContextPtr.hidden)
reset();send(offer(1,0,1));emptyload=true;open(1);blank();OnBack()
reset();war=true;open(1);assert(propose.action==1 and deal:GetNumItems()==2);OnBack()
reset();open(1);deal.items=offer(0,1,3).items;dirty();assert(not ContextPtr.hidden and deal:GetNumItems()==1)
propose.click(1);propose.click(1);assert(submitted==1)
print("PASS reopening both ways, 6 item types, duplicate guards, new counteroffer, stale click, refusal, withdrawal, repeatable gift, draft, peace")
