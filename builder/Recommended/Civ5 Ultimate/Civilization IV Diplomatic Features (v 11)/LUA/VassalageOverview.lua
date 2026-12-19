-------------------------------------------------
-- Vassalage
-------------------------------------------------
include( "IconSupport" );
include( "InstanceManager" );
include( "TechHelpInclude" );

local m_PopupInfo = nil;

print("This is the VassalageOverview.lua for C4DF - CP");

local g_VassalButtonIM = InstanceManager:new( "VassalButtonInstance", "VassalButton", Controls.VassalStack );

local g_iPlayer = Game.GetActivePlayer();
local g_pPlayer = Players[ g_iPlayer ];
local g_iTeam = g_pPlayer:GetTeam();
local g_pTeam = Teams[ g_iTeam ];

local g_IdeologyBackgrounds = {
	[0] = "loading_20.dds",
	POLICY_BRANCH_AUTOCRACY = "loading_13.dds",
	POLICY_BRANCH_FREEDOM = "loadingbasegame_19.dds",
	POLICY_BRANCH_ORDER = "loadingbasegame_7.dds",
}

local g_SelectedVassal = nil;
local g_SelectedMaster = nil;

-----------------------------------------------------------------
-- Add Vassal Overview to Dropdown (if enabled)
-----------------------------------------------------------------
LuaEvents.AdditionalInformationDropdownGatherEntries.Add( function(entries)
	if(not Game.IsOption(GameOptionTypes.GAMEOPTION_NO_VASSALAGE)) then
		table.insert(entries, {
			text = Locale.Lookup("TXT_KEY_VO"),
			call = function()
				Events.SerialEventGameMessagePopup {
					Type = ButtonPopupTypes.BUTTONPOPUP_MODDER_11,
				};
			end,
		});
		
	end
end);

-- C5U subsidy. Only native 0..25 taxes ever reach the DLL.
local S={}
do
 local MAX=GameDefines.MAX_MAJOR_CIVS
 local function now() return Game.GetGameTurn() end
 local function online() local n=Game.IsNetworkMultiPlayer();return n==true or n==1 end
 local store
 local function db() store=store or Modding.OpenSaveData();return store end
 local function key(v) return "C5UVS1_"..v end
 local function read(v) return tostring(db().GetValue(key(v)) or "") end
 local function save(v,s)
  db().SetValue(key(v),s)
  assert(read(v)==s,"Subsidy ledger write failed")
 end
 local function valid(m,v)
  local p,q=Players[m],Players[v]
  if not p or not q or not p:IsAlive() or not q:IsAlive() then return false end
  local mt,vt=p:GetTeam(),q:GetTeam()
  return mt~=vt and Teams[vt]:IsVassal(mt) and not Teams[vt]:IsAtWar(mt)
 end
 local function epoch(v) return now()-Teams[Players[v]:GetTeam()]:GetNumTurnsIsVassal() end
 local function pack(r)
  return table.concat({r.m,r.vt,r.start,r.rate,r.changed,r.last,r.run,r.gold,r.food},":")
 end
 local function record(v,raw)
  if not v or v<0 or v>=MAX then return end
  local s=raw or read(v)
  if s=="" then return end
  local a={}
  for n in s:gmatch("[^:]+") do a[#a+1]=tonumber(n) end
  if #a~=9 then return end
  local r={m=a[1],vt=a[2],start=a[3],rate=a[4],changed=a[5],last=a[6],run=a[7],gold=a[8],food=a[9]}
  if pack(r)==s and r.m>=0 and r.m<MAX and valid(r.m,v) and Players[v]:GetTeam()==r.vt
   and math.abs(epoch(v)-r.start)<=1 and r.changed<=now() and r.last<=now()
   and r.rate>=-25 and r.rate<=0 and r.rate%5==0 and r.run>=0
   and Teams[Players[r.m]:GetTeam()]:GetVassalTax(v)<=0 then return r end
 end
 local function current(r)
  return r and r.run>0 and r.gold>0 and r.last>=now()-1
 end

 -- A negative opinion weight is favourable. No paid turn means no modifier.
 if GameEvents.GetDiploModifier then
  GameEvents.GetDiploModifier.Add(function(id,from,to)
   if id~=GameInfoTypes.DIPLOMODIFIER_C5U_SUBSIDY or id==nil then return 0 end
   local r=record(from)
   if current(r) and r.m==to then return r.rate end
   r=record(to)
   if current(r) and r.m==from then return r.rate end
   return 0
  end)
 end
 function S.quote(v,rate)
  if rate>=0 then return 0,0 end
  local g=math.floor(math.max(0,Players[v]:CalculateGrossGold())*(-rate)/100)
  return g,math.min(g,math.floor(-rate/5))
 end
 function S.terms(m,v)
  local t=Teams[Players[m]:GetTeam()]
  local r=record(v)
  local since=t:GetNumTurnsSinceVassalTaxSet(v)
  local wait=Game.GetMinimumVassalTaxTurns()
  local left=math.max(0,since>=0 and wait-since or 0,r and r.changed+wait-now() or 0)
  local allowed=left==0 and (not r or m==r.m or r.rate==0) and t:CanSetVassalTax(v)
  return r and r.rate or math.max(0,t:GetVassalTax(v)),allowed,left,r
 end
 -- One hidden capital building supplies the exact nationwide bonus.
 -- NeverCapture prevents a conqueror inheriting the subsidy.
 local function happiness(v,n,steps)
  local p=Players[v]
  if not p or not p:IsAlive() then return end
  local capital=p:GetCapitalCity()
  local id=capital and capital:GetID()
  for c in p:Cities() do
   for k=1,5 do
    local paid=assert(GameInfoTypes["BUILDING_C5U_PAID_"..k],"Missing funded rate")
    local active=(k==steps and id==c:GetID()) and 1 or 0
    if c:GetNumRealBuilding(paid)~=active then
     c:SetNumRealBuilding(paid,active)
     assert(c:GetNumRealBuilding(paid)==active,"Rate marker rejected")
    end
    local marker=assert(GameInfoTypes["BUILDING_C5U_SUBSIDY_"..k],"Missing subsidy marker")
    local want=(k==n and id==c:GetID()) and 1 or 0
    if c:GetNumRealBuilding(marker)~=want then
     c:SetNumRealBuilding(marker,want)
     assert(c:GetNumRealBuilding(marker)==want,"City rejected subsidy")
    end
   end
  end
 end
-- The game core reads the same paid marker for AI and human requests.
local function p1Rate(mt,v)
 local rate=Teams[mt]:GetVassalTax(v)
 if rate>0 then return math.min(25,rate) end
 for step=5,1,-1 do
  local id=GameInfoTypes["BUILDINGCLASS_C5U_PAID_"..step]
  if id and Players[v]:GetBuildingClassCount(id)>0 then return -5*step end
 end
 return 0
end
function S.status(mt,vt,preview,selected)
 local m,t=Teams[mt],Teams[vt]
 local lead=t:GetLeaderID()
 local vpop,mpop=t:GetTotalPopulation(),m:GetTotalPopulation()
 local voluntary=t:IsVoluntaryVassal(mt)
 local min=voluntary and Game.GetMinimumVoluntaryVassalTurns() or Game.GetMinimumVassalTurns()
 local left=math.max(0,min-t:GetNumTurnsIsVassal())
 local rate=p1Rate(mt,lead)
 if preview~=nil and selected==lead then rate=preview end
 local need=40-rate
 local pct=math.floor(vpop*100/math.max(1,mpop))
 local eligible=left==0 and (voluntary or (mpop>0 and vpop*100>=mpop*need))
 if preview==nil then eligible=t:CanEndVassal(mt) end
 local warn=not voluntary and pct>=need-10
 local state=eligible and 2 or (warn and 1 or 0)
 local target=voluntary and "Term only" or (need.."%")
 local info="Citizens  "..vpop.." / "..mpop.."  ("..pct.."%)"
 local tip=info.."[NEWLINE]Independence threshold  "..target.."[NEWLINE]Minimum term remaining  "..left.." turns"
 if not voluntary then
  tip=tip.."[NEWLINE]The vassal needs "..math.ceil(mpop*need/100).." citizens at this rate. Only paid subsidies count. On teams the vassal leader's rate applies."
 end
 tip=tip.."[NEWLINE]An enemy taking the current capital frees a surviving vassal immediately."
 return {ratio=pct,target=target,term=left,tip=tip,state=state,possible=eligible,leader=lead,voluntary=voluntary,v=vpop,m=mpop}
end
function S.draw(v,preview)
 local r=S.status(g_iTeam,Players[v]:GetTeam(),preview,v)
 local C=Controls
 local color=r.state==2 and "[COLOR_NEGATIVE_TEXT]" or (r.state==1 and "[COLOR_YELLOW]" or "[COLOR_POSITIVE_TEXT]")
 local value=r.possible and "Eligible" or (r.term>0 and "Locked" or (r.state==1 and "Close" or "Stable"))
 local tip=(preview and "Preview if funded[NEWLINE]" or "")..r.tip
 local function set(el,txt) el:SetText(txt);el:SetToolTipString(tip) end
 set(C.VassalInfoIndependence,color..value.."[ENDCOLOR]")
 set(C.VassalInfoCityPercent,r.v.." / "..r.m)
 set(C.VassalInfoPopPercent,r.ratio.."%")
 set(C.VassalPercentMasterCities,(preview and "Est. " or "")..r.target)
 set(C.VassalPercentMasterPop,r.term.." turns")
 local tab=preview and C.TaxesTurnSet or C.TaxesCurrentGPT
 tab:SetToolTipString(tip)
 if preview then
  local txt=r.voluntary and "Term only" or (r.ratio.."% of sponsor  /  "..r.target.." needed")
  tab:SetText(color..txt.."[ENDCOLOR]")
 end
 return r
end
local function notice(id,headline,text,x,y)
 local p=Players[id]
 if not p or not p:IsAlive() or not p:IsHuman() then return end
 if p.AddNotification and NotificationTypes and NotificationTypes.NOTIFICATION_GENERIC then
  local ok=pcall(function() p:AddNotification(NotificationTypes.NOTIFICATION_GENERIC,text,headline,x or -1,y or -1) end)
  if ok then return end
 end
 if id==Game.GetActivePlayer() then Events.GameplayAlertMessage(text) end
end
local function warnSponsor(m)
 local p=Players[m]
 if not p or not p:IsAlive() or not p:IsHuman() then return end
 local mt=p:GetTeam()
 for v=0,MAX-1 do
  local q=Players[v]
  if q and q:IsAlive() and q:GetTeam()~=mt then
   local vt=q:GetTeam()
   local t=Teams[vt]
   local k="C5U6E_W_"..m.."_"..v
   local prev=db().GetValue(k)
   if t:IsVassal(mt) and t:GetLeaderID()==v then
    local r=S.status(mt,vt)
    local token=tostring(vt).."/"..r.state
    if prev~=token then
     db().SetValue(k,token)
     local c=q:GetCapitalCity()
     local x,y=c and c:GetX(),c and c:GetY()
     local name=q:GetCivilizationShortDescription()
     if r.state==2 then
      notice(m,"[COLOR_NEGATIVE_TEXT]Independence possible[ENDCOLOR]",name.." can now demand independence.[NEWLINE]"..r.tip,x,y)
     elseif r.state==1 then
      notice(m,"[COLOR_YELLOW]Growing independence[ENDCOLOR]",name.." is close to independence. Consider lowering taxes or paying a subsidy.[NEWLINE]"..r.tip,x,y)
     end
    end
   elseif prev and prev~="" then db().SetValue(k,"") end
  end
 end
end
-- CityCaptureComplete passes the old city's IsCapital() result, before
-- relocation. The original capital may have changed hands long ago.
local function onCapture(old,wasCapital,x,y,new,pop,conquest)
 if not (wasCapital==true or wasCapital==1) or not (conquest==true or conquest==1) then return end
 if old==new or old<0 or old>=MAX then return end
 local p,q=Players[old],Players[new]
 if not p or not q or not p:IsAlive() or p:GetNumCities()<1 then return end
 local vt=p:GetTeam()
 local t=Teams[vt]
 local mt=t:GetMaster()
 if mt==nil or mt<0 or mt==vt or q:GetTeam()==mt or q:GetTeam()==vt or not t:IsVassal(mt) then return end
 local name=p:GetCivilizationShortDescription()
 -- Peaceful separation, suppress vanilla duplicate notices. The DLL sets
 -- the former sponsor cooldown regardless of the minimum term.
 t:DoEndVassal(mt,true,true)
 if t:IsVassal(mt) then print("[C5VS1] capital release failed",old,mt);return end
 for id=0,MAX-1 do
  local member=Players[id]
  if member and member:GetTeam()==vt then
   if read(id)~="" then save(id,"") end
   happiness(id,0)
  end
 end
 for id=0,MAX-1 do
  local member=Players[id]
  if member and member:GetTeam()==mt then
   notice(id,"[COLOR_NEGATIVE_TEXT]Vassalage lost[ENDCOLOR]",name.."'s capital has fallen. Having lost confidence in your protection, "..name.." has declared independence.",x,y)
  elseif member and member:GetTeam()==vt then
   notice(id,"Independence","Your capital fell to enemy forces. Your vassal agreement has ended.",x,y)
  end
 end
 print("[C5VS1] capital released",now(),old,new,mt,x,y)
end
GameEvents.CityCaptureComplete.Add(onCapture)

 local function apply(m,v,rate,turn)
  if turn~=now() or v<0 or v>=MAX or not valid(m,v) or not Players[m]:IsHuman()
   or rate%5~=0 or rate< -25 or rate>25 then return false end
  local old,allowed=S.terms(m,v)
  if not allowed or old==rate then return false end
  local t=Teams[Players[m]:GetTeam()]
  if rate>0 or old>0 then
   t:DoApplyVassalTax(v,math.max(0,rate))
   if t:GetVassalTax(v)~=math.max(0,rate) then return false end
  end
  if old<0 then happiness(v,0) end
  if rate<=0 then
   save(v,pack({m=m,vt=Players[v]:GetTeam(),start=epoch(v),rate=rate,changed=turn,last=turn,run=0,gold=0,food=0}))
  elseif read(v)~="" then save(v,"") end
  print("[C5VS1] terms",turn,m,v,rate)
  return true
 end
 local function settle(m,v,r,raw)
  local n=now()
  if r.last>=n or r.rate>=0 then return end
  local p,q=Players[m],Players[v]
  local city=q:GetCapitalCity()
  local gold,food=S.quote(v,r.rate)
  local before,after=p:GetGold(),q:GetGold()
  local funded=gold>0 and before>=gold and city and city:GetOwner()==v
  local prevFood=funded and city:GetFood() or 0
  r.run=funded and ((r.last==n-1 and r.run or 0)+1) or 0
  r.last=n
  r.gold=funded and gold or 0
  r.food=funded and food or 0
  local ok,err=pcall(function()
   save(v,pack(r))
   happiness(v,r.food,funded and -r.rate/5 or 0)
   if not funded then return end
   p:ChangeGold(-gold)
   q:ChangeGold(gold)
   city:ChangeFood(food)
   assert(p:GetGold()==before-gold and q:GetGold()==after+gold and city:GetFood()==prevFood+food,"Subsidy mismatch")
  end)
  if not ok then
   if funded then
    if city:GetFood()~=prevFood then city:ChangeFood(prevFood-city:GetFood()) end
    if p:GetGold()~=before then p:ChangeGold(before-p:GetGold()) end
    if q:GetGold()~=after then q:ChangeGold(after-q:GetGold()) end
   end
   local prior=record(v,raw)
   if prior then prior.run=0;prior.last=n;prior.gold=0;prior.food=0;save(v,pack(prior)) end
   happiness(v,0)
   error(err)
  end
  print("[C5VS1] transfer",n,m,v,r.gold,r.food,r.run)
 end
 -- As with War Economy, only an echoed capital order can set terms online.
 local busy=false
 local function packet(c,m,v,rate,n,name)
  local s="C5VS1"..v.."R"..(rate+25).."T"..n.."N"..name
  local h=c:GetX()*177+c:GetY()+m*101+c:GetGameTurnFounded()
  for i=1,#s do h=(h*131+s:byte(i))%65521 end
  return s.."Z"..h
 end
 local function receive(m,c)
  local raw=c:GetNameKey() or ""
  local v,k,n,name=raw:match("^C5VS1(%d%d?)R(%d%d?)T(%d+)N(.+)Z%d+$")
  if not name or #name>64 or #n>9 or name:match("^C5%u%u1") then return end
  v,k,n=tonumber(v),tonumber(k)-25,tonumber(n)
  if packet(c,m,v,k,n,name)~=raw then return end
  c:SetName(name,false)
  assert(c:GetNameKey()==name,"Capital name restoration failed")
  local accepted=apply(m,v,k,n)
  if m==Game.GetActivePlayer() then
   if not accepted then Events.GameplayAlertMessage("Terms unchanged. Check Vassal Overview.") end
   if g_SelectedVassal==v and valid(m,v) and not ContextPtr:IsHidden() then VassalSelected(v) end
  end
 end
 local function poll()
  if busy or not online() then return end
  busy=true
  local ok,err=pcall(function()
   for m=0,MAX-1 do
    local p=Players[m]
    if p and p:IsAlive() and p:IsHuman() then
     local c=p:GetCapitalCity()
     if c and c:GetOwner()==m then receive(m,c) end
    end
   end
  end)
  busy=false
  if not ok then print("[C5VS1] order error",err) end
 end
 function S.send(m,v,rate)
  if m~=Game.GetActivePlayer() or not valid(m,v) then return false end
  if not online() then return apply(m,v,rate,now()) end
  local c=Players[m]:GetCapitalCity()
  local name=c and c:GetNameKey()
  if not name or #name==0 or #name>64 or name:match("^C5%u%u1") or not Network.SendRenameCity then return false end
  local ok,sent=pcall(Network.SendRenameCity,c:GetID(),packet(c,m,v,rate,now(),name))
  poll()
  return ok and sent~=false
 end
 Events.SerialEventCityInfoDirty.Add(poll)
 Events.SerialEventCityScreenDirty.Add(poll)
 Events.SerialEventGameDataDirty.Add(poll)
 GameEvents.PlayerDoTurn.Add(function(m)
  if m<0 or m>=MAX then return end
  poll()
  for v=0,MAX-1 do
   local raw=read(v)
   if raw~="" then
    local ok,err=pcall(function()
     local r=record(v,raw)
     if not r then happiness(v,0);save(v,"")
     elseif r.m==m then settle(m,v,r,raw) end
    end)
    if not ok then print("[C5VS1] settlement error",err) end
   end
  end
  warnSponsor(m)
 end)
end
-- C5U end ledger

function ResetVassalDescription()
	Controls.VassalDescBox:SetHide(true);
	Controls.MasterDescBox:SetHide(true);
end

function Update()
 g_iPlayer=Game.GetActivePlayer()
 g_pPlayer=Players[g_iPlayer]
 g_iTeam=g_pPlayer:GetTeam()
 g_pTeam=Teams[g_iTeam]
	function TestVassalageStarted()
		return (g_pTeam:GetCurrentEra() >= Game.GetVassalageEnabledEra()) or g_pTeam:IsVassalOfSomeone();
	end

	local bVassalStarted = TestVassalageStarted();

	Controls.LabelNoVassals:SetHide( g_pTeam:GetNumVassals() ~= 0 or g_pTeam:IsVassalOfSomeone() );
	Controls.LabelVassalNotStartedYet:SetHide(bVassalStarted);
	Controls.OverviewPanel:SetHide(not bVassalStarted);
	Controls.NumVassals:SetHide(not bVassalStarted);
	Controls.NumVassalsWorld:SetHide(not bVassalStarted);

	SetBackground();

	if(bVassalStarted) then
		local iTotalVassals = 0;

		-- figure out how many vassals in the world
		for iTeamLoop = 0, GameDefines.MAX_CIV_TEAMS - 1 do
			local pTeam = Teams[iTeamLoop];
			if pTeam:GetMaster() ~= -1 then
				iTotalVassals = iTotalVassals + 1;
			end
		end

		Controls.NumVassals:LocalizeAndSetText( "TXT_KEY_VO_NUM_OUR_VASSALS", g_pTeam:GetNumVassals() );
		Controls.NumVassalsWorld:LocalizeAndSetText( "TXT_KEY_VO_NUM_WORLD_VASSALS", iTotalVassals );

		-- Show Master Information
		if( g_pTeam:IsVassalOfSomeone() ) then
			UpdateMasterList();
			g_SelectedMaster = nil;
		-- Show Vassal Information
		else
			UpdateVassalList();
			g_SelectedVassal = nil;
		end
	end
end

function SetBackground()
	-- background based on ideology
	local iIdeology = g_pPlayer:GetLateGamePolicyTree();
	local strBackgroundImage;
	if(iIdeology ~= -1) then
		local ideology = GameInfo.PolicyBranchTypes[iIdeology];
		strBackgroundImage = g_IdeologyBackgrounds[ideology.Type];
	else
		strBackgroundImage = g_IdeologyBackgrounds[0];
	end
	Controls.VassalBackgroundImage:SetTextureAndResize(strBackgroundImage);
	-- Can't find a method to fit texture to size, so this a hack way of doing it
	Controls.VassalBackgroundImage:SetSizeX(926);
	Controls.VassalBackgroundImage:SetSizeY(500);
end

-- Update list on the side if we have masters
function UpdateMasterList()
	if (ContextPtr:IsHidden()) then
		return;
	end
	
	if (IsGameCoreBusy()) then
		return;
	end

	-- Update label
	Controls.LabelVassalList:SetText( Locale.ConvertTextKey( "TXT_KEY_VO_YOUR_MASTERS" ) );
	Controls.LabelVassalDetails:SetText( Locale.ConvertTextKey( "TXT_KEY_VO_MASTER_DETAILS" ) );

	-- Clear buttons
	g_VassalButtonIM:ResetInstances();

	-- Add masters to stack
	for iPlayerLoop = 0, GameDefines.MAX_MAJOR_CIVS-1, 1 do
	
		local pOtherPlayer = Players[iPlayerLoop];
		if pOtherPlayer:IsEverAlive() then
			local iOtherTeam = pOtherPlayer:GetTeam();
			local pOtherTeam = Teams[ iOtherTeam ];

			if (iPlayerLoop ~= g_iPlayer and pOtherPlayer:IsAlive()) then
				-- Are we their vassal?
				if (g_pTeam:IsVassal(iOtherTeam)) then
					local controlTable = g_VassalButtonIM:GetInstance();

					if(pOtherPlayer:GetNickName() ~= "" and Game.IsGameMultiPlayer() and pOtherPlayer:IsHuman()) then
						TruncateString(controlTable.LeaderName, textBoxSize, pOtherPlayer:GetNickName()); 
					else
						controlTable.LeaderName:SetText( pOtherPlayer:GetName() );
					end

					local civType = pOtherPlayer:GetCivilizationType();
					local civInfo = GameInfo.Civilizations[civType];
					local strCiv = Locale.ConvertTextKey(civInfo.ShortDescription);

					local otherLeaderType = pOtherPlayer:GetLeaderType();
					local otherLeaderInfo = GameInfo.Leaders[otherLeaderType];

					controlTable.CivName:SetText(strCiv);
					IconHookup( otherLeaderInfo.PortraitIndex, 64, otherLeaderInfo.IconAtlas, controlTable.LeaderPortrait );

					-- team indicator
            		if( pOtherTeam:GetNumMembers() > 1 ) then
            			controlTable.TeamID:LocalizeAndSetText( "TXT_KEY_MULTIPLAYER_DEFAULT_TEAM_NAME", pOtherTeam:GetID() + 1 );
            			controlTable.TeamID:SetHide( false );
					else
            			controlTable.TeamID:SetHide( true );
            		end

					controlTable.VassalButton:SetVoid1( iPlayerLoop ); -- indicates type
					controlTable.VassalButton:RegisterCallback( Mouse.eLClick, MasterSelected );
				end
			end
		end
	end
	Controls.VassalStack:CalculateSize();

	Controls.ScrollPanel:CalculateInternalSize();
	Controls.ScrollPanel:ReprocessAnchoring();
end

-- Update list on the side if we have vassals
function UpdateVassalList()
	if (ContextPtr:IsHidden()) then
		return;
	end
	
	if (IsGameCoreBusy()) then
		return;
	end

	-- Update label
	Controls.LabelVassalList:SetText( Locale.ConvertTextKey( "TXT_KEY_VO_YOUR_VASSALS" ) );
	Controls.LabelVassalDetails:SetText( Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_DETAILS" ) );

	-- Clear buttons
	g_VassalButtonIM:ResetInstances();

	-- Add vassals to stack
	for iPlayerLoop = 0, GameDefines.MAX_MAJOR_CIVS-1, 1 do
	
		local pOtherPlayer = Players[iPlayerLoop];
		if pOtherPlayer:IsEverAlive() then
			local iOtherTeam = pOtherPlayer:GetTeam();
			local pOtherTeam = Teams[ iOtherTeam ];

			if (iPlayerLoop ~= g_iPlayer and pOtherPlayer:IsAlive()) then
				-- Our vassal?
				if (pOtherTeam:IsVassal(g_iTeam)) then
					local controlTable = g_VassalButtonIM:GetInstance();

					if(pOtherPlayer:GetNickName() ~= "" and Game.IsGameMultiPlayer() and pOtherPlayer:IsHuman()) then
						TruncateString(controlTable.LeaderName, textBoxSize, pOtherPlayer:GetNickName()); 
					else
						controlTable.LeaderName:SetText( pOtherPlayer:GetName() );
					end

					local civType = pOtherPlayer:GetCivilizationType();
					local civInfo = GameInfo.Civilizations[civType];
					local strCiv = Locale.ConvertTextKey(civInfo.ShortDescription);

					local otherLeaderType = pOtherPlayer:GetLeaderType();
					local otherLeaderInfo = GameInfo.Leaders[otherLeaderType];

					controlTable.CivName:SetText(strCiv);
					IconHookup( otherLeaderInfo.PortraitIndex, 64, otherLeaderInfo.IconAtlas, controlTable.LeaderPortrait );

					-- team indicator
            		if( pOtherTeam:GetNumMembers() > 1 ) then
            			controlTable.TeamID:LocalizeAndSetText( "TXT_KEY_MULTIPLAYER_DEFAULT_TEAM_NAME", pOtherTeam:GetID() + 1 );
            			controlTable.TeamID:SetHide( false );
					else
            			controlTable.TeamID:SetHide( true );
            		end

					controlTable.VassalButton:SetVoid1( iPlayerLoop ); -- indicates type
					controlTable.VassalButton:RegisterCallback( Mouse.eLClick, VassalSelected );
				end
			end
		end
	end
	Controls.VassalStack:CalculateSize();

	Controls.ScrollPanel:CalculateInternalSize();
	Controls.ScrollPanel:ReprocessAnchoring();
end

-------------------------------------------------
-- On Leader Selected
-------------------------------------------------
function MasterSelected( ePlayer )
	if not Players[Game.GetActivePlayer()]:IsTurnActive() or Game.IsProcessingMessages() then
		return;
	end

	if( Controls.MasterDescBox:IsHidden() ) then
		Controls.MasterDescBox:SetHide(false);
	end

	local pMasterPlayer = Players[ePlayer];
	local iMasterTeam = pMasterPlayer:GetTeam();
	local pMasterTeam = Teams[iMasterTeam];

	g_SelectedMaster = iMasterTeam;
	
	local civType = pMasterPlayer:GetCivilizationType();
	local civInfo = GameInfo.Civilizations[civType];
	local strCiv = Locale.ConvertTextKey(civInfo.ShortDescription);
	
	if(pMasterPlayer:GetNickName() ~= "" and Game.IsGameMultiPlayer() and pMasterPlayer:IsHuman()) then
		TruncateString(Controls.MasterInfoLeaderName, textBoxSize, pMasterPlayer:GetNickName()); 
	else
		Controls.MasterInfoLeaderName:SetText( pMasterPlayer:GetName() );
	end
	
	Controls.MasterInfoCivName:SetText( strCiv );

	-- Leader Portrait
	local pLeader = GameInfo.Leaders[pMasterPlayer:GetLeaderType()];
	IconHookup( pLeader.PortraitIndex, 128, pLeader.IconAtlas, Controls.MasterIcon );
	CivIconHookup( ePlayer, 45, Controls.MasterSubIcon, Controls.MasterSubIconBG, Controls.MasterSubIconShadow, true, true, Controls.MasterSubIconHighlight );

	Controls.MasterTurnsYouAreVassal:LocalizeAndSetText( "TXT_KEY_VO_TURNS", g_pTeam:GetNumTurnsIsVassal(), Game.GetGameTurn() - g_pTeam:GetNumTurnsIsVassal() );
	
	local strIndependencePossible = "";
	local r=S.status(iMasterTeam,g_iTeam)
 local bCanRequestIndependence=r.possible
 strIndependencePossible=r.possible and "[COLOR_POSITIVE_TEXT]Yes[ENDCOLOR]" or "[COLOR_NEGATIVE_TEXT]No[ENDCOLOR]"
 Controls.MasterDeclareIndependence:LocalizeAndSetText("TXT_KEY_VO_INDEPENDENCE_POSSIBLE_MASTER",strIndependencePossible)
 Controls.MasterDeclareIndependence:SetToolTipString(r.tip)
 local strTooltip=r.tip.."[NEWLINE]If the sponsor refuses your demand, war begins."
 
Controls.RequestIndependence:SetDisabled( not bCanRequestIndependence );
	Controls.RequestIndependence:SetToolTipString( strTooltip );
	Controls.RequestIndependence:SetVoid1( pMasterTeam:GetLeaderID() );
	Controls.RequestIndependence:RegisterCallback( Mouse.eLClick, OnRequestIndependenceClicked );

	UpdateMasterStatistics( ePlayer );
	UpdateMasterTaxes( ePlayer );

	local strType, strTypeTooltip;
	if( g_pTeam:IsVoluntaryVassal( iMasterTeam ) ) then
		strType = Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_TYPE_VOLUNTARY" );
		strTypeTooltip = Locale.ConvertTextKey( "TXT_KEY_VO_MASTER_TYPE_VOLUNTARY_TT" );
	else
		strType = Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_TYPE_CAPITULATED" );
		strTypeTooltip = Locale.ConvertTextKey( "TXT_KEY_VO_MASTER_TYPE_CAPITULATED_TT" );
	end

	Controls.MasterVassalType:SetText(strType);
	Controls.MasterVassalType:SetToolTipString(strTypeTooltip);
end

function VassalSelected( ePlayer )

	if not Players[Game.GetActivePlayer()]:IsTurnActive() or Game.IsProcessingMessages() then
		return;
	end

	if( Controls.VassalDescBox:IsHidden() ) then
		Controls.VassalDescBox:SetHide(false);
	end

	local pVassalPlayer = Players[ePlayer];
	local iVassalTeam = pVassalPlayer:GetTeam();
	local pVassalTeam = Teams[iVassalTeam];

	g_SelectedVassal = ePlayer;
	
	local civType = pVassalPlayer:GetCivilizationType();
	local civInfo = GameInfo.Civilizations[civType];
	local strCiv = Locale.ConvertTextKey(civInfo.ShortDescription);
	
	if(pVassalPlayer:GetNickName() ~= "" and Game.IsGameMultiPlayer() and pVassalPlayer:IsHuman()) then
		TruncateString(Controls.VassalInfoLeaderName, textBoxSize, pVassalPlayer:GetNickName()); 
	else
		Controls.VassalInfoLeaderName:SetText( pVassalPlayer:GetName() );
	end

	Controls.VassalInfoCivName:SetText( strCiv );
	Controls.VassalInfoStarted:LocalizeAndSetText("TXT_KEY_VO_TURNS", pVassalTeam:GetNumTurnsIsVassal(), Game.GetGameTurn() - pVassalTeam:GetNumTurnsIsVassal() );

	-- Leader Portrait
	local pLeader = GameInfo.Leaders[pVassalPlayer:GetLeaderType()];
	IconHookup( pLeader.PortraitIndex, 128, pLeader.IconAtlas, Controls.VassalIcon );
	CivIconHookup( ePlayer, 45, Controls.VassalSubIcon, Controls.VassalSubIconBG, Controls.VassalSubIconShadow, true, true, Controls.VassalSubIconHighlight );

	
local strType, strTypeTooltip;
	if( pVassalTeam:IsVoluntaryVassal( g_iTeam ) ) then
		strType = Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_TYPE_VOLUNTARY" );
		strTypeTooltip = Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_TYPE_VOLUNTARY_TT" );
	else
		strType = Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_TYPE_CAPITULATED" );
		strTypeTooltip = Locale.ConvertTextKey( "TXT_KEY_VO_VASSAL_TYPE_CAPITULATED_TT" );
	end

	Controls.VassalInfoType:LocalizeAndSetText(strType);
	Controls.VassalInfoType:LocalizeAndSetToolTip(strTypeTooltip);

	S.panel(g_iPlayer,ePlayer,false)
 S.draw(ePlayer)
DoVassalStatistics( ePlayer );
	UpdateVassalTreatment( ePlayer );

	Controls.ApplyChanges:SetDisabled( true );
	Controls.ApplyChanges:SetVoid1( ePlayer );
	Controls.ApplyChanges:RegisterCallback( Mouse.eLClick, OnApplyChangesClicked );
	Controls.ApplyChanges:LocalizeAndSetToolTip( "TXT_KEY_APPLY_CHANGES_TT" );

	-- Liberate Vassal button
	local tooltipStr = Locale.ConvertTextKey("TXT_KEY_VO_LIBERATE_VASSAL_TT", pVassalTeam:GetName());
	if( not g_pTeam:CanLiberateVassal( iVassalTeam ) ) then
		Controls.LiberateCiv:SetDisabled( true );
		tooltipStr = tooltipStr .. "[NEWLINE][NEWLINE]" .. Locale.ConvertTextKey("TXT_KEY_VO_LIBERATE_VASSAL_TOO_SOON", Game.GetMinimumVassalLiberateTurns(), Game.GetMinimumVassalLiberateTurns() - pVassalTeam:GetNumTurnsIsVassal( g_iTeam ));
	else
		Controls.LiberateCiv:SetDisabled( false );
	end

	Controls.LiberateCiv:SetToolTipString( tooltipStr );
	Controls.LiberateCiv:SetVoid1( iVassalTeam );
	Controls.LiberateCiv:RegisterCallback( Mouse.eLClick, OnLiberateCivClicked );

	Controls.StatsScrollPanel:CalculateInternalSize();
	Controls.StatsScrollPanel:ReprocessAnchoring();

	Controls.ManagementScrollPanel:CalculateInternalSize();
	Controls.ManagementScrollPanel:ReprocessAnchoring();
end

-------------------------------------------------
-- Liberate Civ button clicked
-------------------------------------------------
function OnLiberateCivClicked( iVassalTeam )
	print( "Clicked on Liberate Civ: " .. iVassalTeam );

	Controls.ConfirmLabel:LocalizeAndSetText( "TXT_KEY_VO_CONFIRM_LIBERATE", Teams[ iVassalTeam ]:GetName() );
	Controls.Confirm:SetHide( false );
	Controls.BGBlock:SetHide( true );
	
	Controls.Yes:SetVoid1( 0 );
	Controls.Yes:SetVoid2( iVassalTeam );
	Controls.Yes:RegisterCallback( Mouse.eLClick, OnYes );
end

function OnApplyChangesClicked( iVassalPlayer )
	local iTaxValue = PercentToTaxValue( Controls.TaxSlider:GetValue() );

	S.pending={m=g_iPlayer,v=iVassalPlayer,rate=iTaxValue,turn=Game.GetGameTurn()}
 local label=S.label(iTaxValue).." for "..Teams[Players[iVassalPlayer]:GetTeam()]:GetName().."?"
 if iTaxValue<0 then label=label.."[NEWLINE]Est. "..S.preview(iVassalPlayer,iTaxValue).." per turn" end
 local row=S.status(g_iTeam,Players[iVassalPlayer]:GetTeam(),iTaxValue,iVassalPlayer)
 if not row.voluntary then label=label.."[NEWLINE]Population target  "..row.target..(iTaxValue<0 and " if paid" or "") end
 Controls.ConfirmLabel:SetText(label.."[NEWLINE]Fixed for "..Game.GetMinimumVassalTaxTurns().." turns.")
Controls.Confirm:SetHide( false );
	Controls.BGBlock:SetHide( true );
	
	Controls.Yes:SetVoid1( 1 );
	Controls.Yes:SetVoid2( iVassalPlayer );
	Controls.Yes:RegisterCallback( Mouse.eLClick, OnYes );
end

function OnRequestIndependenceClicked( iVassalPlayer )
	Controls.ConfirmLabel:LocalizeAndSetText( "TXT_KEY_VO_CONFIRM_REQUEST_INDEPENDENCE", Teams[ Players[iVassalPlayer]:GetTeam() ]:GetName() );
	Controls.Confirm:SetHide( false );
	Controls.BGBlock:SetHide( true );
	
	Controls.Yes:SetVoid1( 2 );
	Controls.Yes:SetVoid2( iVassalPlayer );
	Controls.Yes:RegisterCallback( Mouse.eLClick, OnYes );
end

function UpdateVassalTreatment( ePlayer )
	local pPlayer = Players[ ePlayer ];

	local vassalTreatmentLookup = {
		[0] = "TXT_KEY_VO_TREATMENT_CONTENT",
		[1] = "TXT_KEY_VO_TREATMENT_DISAGREE",
		[2] = "TXT_KEY_VO_TREATMENT_MISTREATED",
		[3] = "TXT_KEY_VO_TREATMENT_UNHAPPY",
		[4] = "TXT_KEY_VO_TREATMENT_ENSLAVED",
	};

	-- Vassal Treatment
	-- probably better to use an array here, but let's be safe :)
    		
	Controls.VassalTreatment:LocalizeAndSetText( "TXT_KEY_VO_TREATMENT", vassalTreatmentLookup[pPlayer:GetVassalTreatmentLevel( g_iPlayer )] );
	Controls.VassalTreatment:SetToolTipString( pPlayer:GetVassalTreatmentToolTip( g_iPlayer ) );
end

function DoVassalStatistics( ePlayer )
	local pPlayer = Players[ ePlayer ];
	
	-- Population
	Controls.VassalStatsPopulation:SetText( pPlayer:GetTotalPopulation() );
	local iHappiness = pPlayer:GetExcessHappiness();
	local szHappinessLabel = "";
	if(iHappiness < 0) then
		szHappinessLabel = "[ICON_HAPPINESS_3] " .. Locale.ConvertTextKey("TXT_KEY_VO_HAPPINESS_STAT");
	else
		szHappinessLabel = "[ICON_HAPPINESS_1] " .. Locale.ConvertTextKey("TXT_KEY_VO_HAPPINESS_STAT");
	end
	Controls.VassalStatsHappyLabel:SetText( szHappinessLabel );
	Controls.VassalStatsHappy:SetText( iHappiness );
	
	-- Economic
	Controls.VassalStatsGross:SetText( pPlayer:CalculateGrossGold() );
	Controls.VassalStatsGold:SetText( pPlayer:CalculateGoldRate() );
	Controls.VassalStatsTradeRoutes:LocalizeAndSetText( "TXT_KEY_VO_TRADE_ROUTES_LABEL", pPlayer:GetNumInternationalTradeRoutesUsed(), pPlayer:GetNumInternationalTradeRoutesAvailable() );

	-- Culture
	local ideologyStr = Locale.ConvertTextKey("TXT_KEY_VO_NO_IDEOLOGY");
	local eIdeology = g_pPlayer:GetLateGamePolicyTree();
	if( eIdeology ~= -1 ) then
		local pIdeology = GameInfo.PolicyBranchTypes[ eIdeology ];
		if( pIdeology ) then
			if( eIdeology == POLICY_BRANCH_ORDER ) then
				ideologyStr = "[ICON_IDEOLOGY_ORDER] ";
			elseif ( eIdeology == POLICY_BRANCH_FREEDOM ) then
				ideologyStr = "[ICON_IDEOLOGY_FREEDOM] ";
			else
				ideologyStr = "[ICON_IDEOLOGY_AUTOCRACY] ";
			end
			ideologyStr = Locale.ConvertTextKey( "TXT_KEY_VO_IDEOLOGY", pIdeology.Description );
		end
	end
	Controls.VassalStatsIdeology:LocalizeAndSetText( "TXT_KEY_VO_IDEOLOGY_STAT", ideologyStr );
	Controls.VassalStatsCulture:SetText( pPlayer:GetTotalJONSCulturePerTurn() );
	Controls.VassalStatsTourism:SetText( pPlayer:GetTourism());
	
	-- Religion
	local eMajorityReligion = pPlayer:GetMajorityReligion();
	local szMajorityReligion = Locale.ConvertTextKey( "TXT_KEY_VO_NO_RELIGION" );
	if(eMajorityReligion ~= -1) then
		local pReligionInfo = GameInfo.Religions[eMajorityReligion];
		szMajorityReligion = Locale.ConvertTextKey( "TXT_KEY_VO_MAJORITY_RELIGION", pReligionInfo.Description );
	end
	Controls.VassalStatsReligion:SetText( szMajorityReligion );
	Controls.VassalStatsFaith:LocalizeAndSetText( pPlayer:GetTotalFaithPerTurn() );

	-- Science
	Controls.VassalStatsScience:SetText( pPlayer:GetScience() );
	DoVassalTechUpdate( ePlayer );
end

-------------------------------------------------
-- Vassal Tech Button
-------------------------------------------------
function DoVassalTechUpdate( iVassalPlayer )
	local pPlayer = Players[ iVassalPlayer ];
	local pTeam = Teams[pPlayer:GetTeam()];
	local pTeamTechs = pTeam:GetTeamTechs();
	
	eCurrentTech = pPlayer:GetCurrentResearch();
	eRecentTech = pTeamTechs:GetLastTechAcquired();
	
	local fResearchProgressPercent = 0;
	local fResearchProgressPlusThisTurnPercent = 0;
	
	local researchStatus = "";
	local szText = "";
	
	-- Are we researching something right now?
	if (eCurrentTech ~= -1) then
		
		local iResearchTurnsLeft = pPlayer:GetResearchTurnsLeft(eCurrentTech, true);
		local iCurrentResearchProgress = pPlayer:GetResearchProgress(eCurrentTech);
		local iResearchNeeded = pPlayer:GetResearchCost(eCurrentTech);
		local iResearchPerTurn = pPlayer:GetScience();
		local iCurrentResearchPlusThisTurn = iCurrentResearchProgress + iResearchPerTurn;
		
		fResearchProgressPercent = iCurrentResearchProgress / iResearchNeeded;
		fResearchProgressPlusThisTurnPercent = iCurrentResearchPlusThisTurn / iResearchNeeded;
		
		if (fResearchProgressPlusThisTurnPercent > 1) then
			fResearchProgressPlusThisTurnPercent = 1
		end
				
		local pTechInfo = GameInfo.Technologies[eCurrentTech];
		if pTechInfo then
			szText = Locale.ConvertTextKey( pTechInfo.Description );
			if iResearchPerTurn > 0 then
				szText = szText .. " (" .. tostring(iResearchTurnsLeft) .. ")";
			end		
			local customHelpString = GetHelpTextForTech(eCurrentTech);
			Controls.TechBox:SetToolTipString( customHelpString );
			Controls.TechLabel:SetText( szText );

			-- if we have one, update the tech picture
			if IconHookup( pTechInfo.PortraitIndex, 64, pTechInfo.IconAtlas, Controls.TechIcon ) then
				Controls.TechIcon:SetHide( false );
			else
				Controls.TechIcon:SetHide( true );
			end			
		end
		--Controls.ResearchLabel:SetText( "" );-- Locale.ConvertTextKey( "TXT_KEY_RESEARCH_ONGOING" ));
		--Controls.TechText:SetHide( false );
		--Controls.FinishedTechText:SetHide( true );
	elseif (eRecentTech ~= -1) then -- maybe we just finished something			
		local pTechInfo = GameInfo.Technologies[eRecentTech];
		if pTechInfo then
			szText = Locale.ConvertTextKey( pTechInfo.Description );
			Controls.TechLabel:SetText( szText );

			-- if we have one, update the tech picture
			if IconHookup( pTechInfo.PortraitIndex, 64, pTechInfo.IconAtlas, Controls.TechIcon ) then
				Controls.TechIcon:SetHide( false );
			else
				Controls.TechIcon:SetHide( true );
			end			
		end
		researchStatus = Locale.ConvertTextKey("TXT_KEY_RESEARCH_FINISHED");
		Controls.TechBox:SetToolTipString( helpTT );
	else
		researchStatus = Locale.ConvertTextKey("TXT_KEY_NOTIFICATION_SUMMARY_NEW_RESEARCH");
		Controls.TechBox:SetToolTipString( helpTT );
	end
	
	-- Research Meter
  	local research = pPlayer:GetCurrentResearch();
  	if( research ~= -1 ) then
    	Controls.ResearchMeter:SetPercents( fResearchProgressPercent, fResearchProgressPlusThisTurnPercent );
	else
    	Controls.ResearchMeter:SetPercents( 1, 0 );
	end
end

-------------------------------------------------
-- Tax Slider
-------------------------------------------------
function PercentToTaxValue(x)
 return math.floor(math.min(1,math.max(0,x))*10+0.5)*5-25
end
function TaxValueToPercent(rate) return math.min(1,math.max(0,(rate+25)/50)) end
S.tip="Left pays a subsidy. Right taxes the vassal. Both use the vassal's gross gold. Each funded 5% adds 1 Food in the capital and 1 temporary Happiness, each capped at the gold paid.[NEWLINE]After the minimum term, a capitulated vassal needs 40% of sponsor citizens. Add paid subsidy points or subtract tax points. A lost capital means immediate freedom if the vassal survives."
function S.label(rate)
 if rate<0 then return "Subsidy  "..rate.."%" end
 if rate==0 then return "No tax or subsidy  0%" end
 return "Tax  +"..rate.."%"
end
function S.preview(v,rate)
 local g,f=S.quote(v,rate)
 return g.." [ICON_GOLD]  +  "..f.." [ICON_FOOD]  +  "..f.." [ICON_HAPPINESS_1]"
end
function S.panel(m,v,recipient)
 local rate,allowed,left,r=S.terms(m,v)
 local C=Controls
 local slider=recipient and C.MasterTaxSlider or C.TaxSlider
 local title=recipient and C.LabelMasterTaxRate or C.TaxSliderValue
 local status=recipient and C.MasterTaxesTurnSet or C.TaxesTurnSet
 local available=recipient and C.MasterAvailableTurn or C.TaxesAvailableTurn
 local amount=recipient and C.MasterTaxesCurrentGPT or C.TaxesCurrentGPT
 slider:SetDisabled(false)
 S.setting=true
 slider:SetValue(TaxValueToPercent(rate))
 S.setting=false
 slider:SetDisabled(recipient or not allowed)
 title:SetText(S.label(rate))
 title:SetToolTipString(S.tip)
 if not recipient then C.TaxSliderValueToolTip:SetToolTipString(S.tip) end
 available:SetText(left>0 and ("Next change on turn "..(Game.GetGameTurn()+left)) or (allowed and "Rate can be changed" or "Rate fixed"))
 local text=rate==0 and "No payments" or "Tax on gross income"
 local desc
 if rate<0 then
  text="Payments start next turn"
  if r.last>r.changed then
   text=r.gold==0 and "Unfunded. Neutral threshold" or ("Paid  "..r.gold.." [ICON_GOLD]  "..r.food.." [ICON_FOOD]  "..r.food.." [ICON_HAPPINESS_1]")

  end
  desc="Est. "..S.preview(v,rate)
 elseif recipient then desc="Tax paid  "..Players[v]:GetExpensePerTurnFromVassalTaxes().." [ICON_GOLD]"
 else desc="Tax received  "..Players[m]:GetVassalTaxContribution(v).." [ICON_GOLD]" end
 status:SetText(text)
 status:SetToolTipString(S.tip)
 amount:SetText(desc)
 amount:SetToolTipString(S.tip)
end
function TaxSliderUpdate(x)
 if S.setting then return end
 if not g_SelectedVassal then return end
 local rate=PercentToTaxValue(x)
 Controls.TaxSliderValue:SetText(S.label(rate))
 local v=g_SelectedVassal
 local old=S.terms(g_iPlayer,v)
 if rate==old then
  if not S.resetting then
   S.resetting=true
   S.panel(g_iPlayer,v,false)
   S.resetting=false
  end
  S.draw(v)
 else
  S.draw(v,rate)
  if rate<0 then Controls.TaxesCurrentGPT:SetText("Est. "..S.preview(v,rate))
  else Controls.TaxesCurrentGPT:SetText("Est. tax  "..math.floor(math.max(0,Players[v]:CalculateGrossGold())*rate/100).." [ICON_GOLD]") end
 end
 UpdateApplyChanges()
end
function UpdateApplyChanges()
 if not g_SelectedVassal then return end
 local old,allowed=S.terms(g_iPlayer,g_SelectedVassal)
 Controls.ApplyChanges:SetDisabled(not allowed or PercentToTaxValue(Controls.TaxSlider:GetValue())==old)
end
Controls.TaxSlider:RegisterSliderCallback(TaxSliderUpdate)

-- Statistics for human vassal
function UpdateMasterStatistics( ePlayer )
--	-- Us icon hookup
--	CivIconHookup(Game.GetActivePlayer(), 32, Controls.UsCivIcon, Controls.UsCivIconBG, Controls.UsCivIconShadow, false, true, Controls.UsCivIconHighlight);
--	CivIconHookup(Game.GetActivePlayer(), 32, Controls.TeamUsCivIcon, Controls.TeamUsCivIconBG, Controls.TeamUsCivIconShadow, false, true, Controls.TeamUsCivIconHighlight);
--
--	-- Master icon hookup
--	CivIconHookup(ePlayer, 32, Controls.MasterCivIcon, Controls.MasterCivIconBG, Controls.MasterCivIconShadow, false, true, Controls.MasterCivIconHighlight);
--	CivIconHookup(ePlayer, 32, Controls.TeamMasterCivIcon, Controls.TeamMasterCivIconBG, Controls.TeamMasterCivIconShadow, false, true, Controls.TeamMasterCivIconHighlight);

	local pMasterPlayer = Players[ePlayer];
	local iMasterTeam = pMasterPlayer:GetTeam();
	local pMasterTeam = Teams[iMasterTeam];

	-- Population
	local iYourPopulation = g_pPlayer:GetTotalPopulation();
	local iYourPopulationTeam = g_pTeam:GetTotalPopulation();
	local iTheirPopulation = pMasterPlayer:GetTotalPopulation();
	local iTheirPopulationTeam = pMasterTeam:GetTotalPopulation();
	
	Controls.MasterStatsYourPopulation:LocalizeAndSetText( "TXT_KEY_VO_MASTER_VALUE_DISPLAY", iYourPopulation, iYourPopulationTeam );
	Controls.MasterStatsYourPopulation:LocalizeAndSetToolTip( "TXT_KEY_VO_MASTER_YOUR_POP_TT" );
	Controls.MasterStatsTheirPopulation:LocalizeAndSetText( "TXT_KEY_VO_MASTER_VALUE_DISPLAY", iTheirPopulation, iTheirPopulationTeam );
	Controls.MasterStatsTheirPopulation:LocalizeAndSetToolTip( "TXT_KEY_VO_MASTER_THEIR_POP_TT" );
	
	local iPopPercent = 0;
	if( iTheirPopulation ~= 0 ) then
		iPopPercent = math.floor(iYourPopulation * 100 / iTheirPopulation);
	end

	local iPopTeamPercent = 0;
	if( iTheirPopulationTeam ~= 0 ) then
		iPopTeamPercent = math.floor(iYourPopulationTeam * 100 / iTheirPopulationTeam);
	end
	Controls.MasterStatsPopulationPercent:LocalizeAndSetText( "TXT_KEY_VO_MASTER_VALUE_DISPLAY_PERCENT_PLAYER", iPopPercent, iPopTeamPercent );
	Controls.MasterStatsPopulationPercent:LocalizeAndSetToolTip( "TXT_KEY_VO_MASTER_VIEW_POP_PERCENT_TT", pMasterPlayer:GetName() );

	local r=S.status(iMasterTeam,g_iTeam)
 Controls.MasterStatsPopStartedPercent:SetText(r.target)
 Controls.MasterStatsPopStartedPercent:SetToolTipString(r.tip)
 
-- Cities
	local iYourCities = g_pPlayer:GetNumCities();
	local iYourCitiesTeam = g_pTeam:GetNumCities();
	local iTheirCities = pMasterPlayer:GetNumCities();
	local iTheirCitiesTeam = pMasterTeam:GetNumCities();
	
	Controls.MasterStatsYourCities:LocalizeAndSetText( "TXT_KEY_VO_MASTER_VALUE_DISPLAY", iYourCities, iYourCitiesTeam  );
	Controls.MasterStatsYourCities:LocalizeAndSetToolTip( "TXT_KEY_VO_MASTER_YOUR_CITIES_TT"  );
	Controls.MasterStatsTheirCities:LocalizeAndSetText( "TXT_KEY_VO_MASTER_VALUE_DISPLAY", iTheirCities, iTheirCitiesTeam );
	Controls.MasterStatsTheirCities:LocalizeAndSetToolTip( "TXT_KEY_VO_MASTER_THEIR_CITIES_TT" );
	
	local iCityPercent = 0;
	if( iTheirCitiesTeam ~= 0 ) then
		iCityPercent = math.floor(iYourCitiesTeam * 100 / iTheirCitiesTeam);
	end

	local iCityTeamPercent = 0;
	if( iTheirCitiesTeam ~= 0 ) then
		iCityTeamPercent = math.floor(iYourCitiesTeam * 100 / iTheirCitiesTeam);
	end
	Controls.MasterStatsCitiesPercent:LocalizeAndSetText( "TXT_KEY_VO_MASTER_VALUE_DISPLAY_PERCENT_PLAYER", iCityPercent, iCityTeamPercent );
	Controls.MasterStatsCitiesPercent:LocalizeAndSetToolTip( "TXT_KEY_VO_MASTER_CITIES_PERCENT_TT", pMasterPlayer:GetName() );
	
	Controls.MasterStatsCitiesStartedPercent:SetText(r.term.." turns")
 Controls.MasterStatsCitiesStartedPercent:SetToolTipString(r.tip)
end

-- Update our master's taxes on us
function UpdateMasterTaxes(ePlayer)
 S.panel(ePlayer,g_iPlayer,true)
end

function OnPopup( popupInfo )
	if( popupInfo.Type == ButtonPopupTypes.BUTTONPOPUP_MODDER_11 ) then
    	m_PopupInfo = popupInfo;
    	
		if(not Game.IsOption(GameOptionTypes.GAMEOPTION_NO_VASSALAGE)) then

			if( m_PopupInfo.Data1 == 1 ) then
        		if( ContextPtr:IsHidden() == false ) then
        			OnClose();
				else
            		UIManager:QueuePopup( ContextPtr, PopupPriority.InGameUtmost );
        		end
    		else
        		UIManager:QueuePopup( ContextPtr, PopupPriority.LoadGameScreen );
    		end

		end
	end
end
Events.SerialEventGameMessagePopup.Add( OnPopup );

-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
function OnClose()
    UIManager:DequeuePopup( ContextPtr );
end
Controls.CloseButton:RegisterCallback( Mouse.eLClick, OnClose);

function OnYes( type, iValue )
	Controls.Confirm:SetHide(true);
	Controls.BGBlock:SetHide(false);
	
	-- Liberation
	if( type == 0 ) then
		g_pTeam:DoLiberateVassal( iValue );
		OnClose();
	-- Apply Tax Change
	elseif ( type == 1 ) then
		local a=S.pending
  S.pending=nil
  if not a or a.turn~=Game.GetGameTurn() or a.v~=iValue or not S.send(a.m,iValue,a.rate) then
   Events.GameplayAlertMessage("Terms unchanged. Check Vassal Overview.")
  end
  if Teams[Players[iValue]:GetTeam()]:IsVassal(g_iTeam) then VassalSelected(iValue);UpdateApplyChanges() else OnClose() end
 
-- Request Independence
	elseif ( type == 2 ) then
  if not Teams[Players[g_iPlayer]:GetTeam()]:CanEndVassal(Players[iValue]:GetTeam()) then OnClose();return end
		Game.DoFromUIDiploEvent( FromUIDiploEventTypes.FROM_UI_DIPLO_EVENT_HUMAN_ENDS_VASSALAGE, iValue, 2, 0 );
		OnClose();
	end
end

function OnNo( )
	Controls.Confirm:SetHide(true);
	Controls.BGBlock:SetHide(false);
end
Controls.No:RegisterCallback( Mouse.eLClick, OnNo );

-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
function InputHandler( uiMsg, wParam, lParam )
    if uiMsg == KeyEvents.KeyDown then
        if wParam == Keys.VK_ESCAPE or wParam == Keys.VK_RETURN then
			if(Controls.Confirm:IsHidden()) then
				OnClose();
			else
				Controls.Confirm:SetHide(true);
				Controls.BGBlock:SetHide(false);
			end
            return true;
        end
    end
end
ContextPtr:SetInputHandler( InputHandler );

-------------------------------------------------------------------------------
-------------------------------------------------------------------------------
function ShowHideHandler( bIsHide, bInitState )

	-- Set player icon at top of screen
	CivIconHookup( Game.GetActivePlayer(), 64, Controls.Icon, Controls.CivIconBG, Controls.CivIconShadow, false, true );
   
    if( not bInitState ) then
        if( not bIsHide ) then
        	UI.incTurnTimerSemaphore();
        	Events.SerialEventGameMessagePopupShown(m_PopupInfo);
			Update();
        else
            UI.decTurnTimerSemaphore();
            Events.SerialEventGameMessagePopupProcessed.CallImmediate(ButtonPopupTypes.BUTTONPOPUP_MODDER_11, 0);
			ResetVassalDescription();
        end
    end
end
ContextPtr:SetShowHideHandler( ShowHideHandler );

-- Build vassal benefit text
local strBenefits = "";
strBenefits = strBenefits .. "[NEWLINE]" .. Locale.ConvertTextKey( "TXT_KEY_VO_BENEFITS_OPEN_BORDERS" );
strBenefits = strBenefits .. "[NEWLINE]" .. "[ICON_BULLET] +10% [ICON_RESEARCH]  [ICON_CULTURE]  [ICON_PEACE]";
strBenefits = strBenefits .. "[NEWLINE]" .. Locale.ConvertTextKey( "TXT_KEY_VO_BENEFITS_RELIGION_MOD" );
strBenefits = strBenefits .. "[NEWLINE]" .. Locale.ConvertTextKey( "TXT_KEY_VO_BENEFITS_TOURISM_MOD" );
strBenefits = strBenefits .. "[NEWLINE]" .. Locale.ConvertTextKey( "TXT_KEY_VO_BENEFITS_DIPLOMAT" );
strBenefits = strBenefits .. "[NEWLINE]" .. Locale.ConvertTextKey( "TXT_KEY_VO_BENEFITS_IDEOLOGY" );
strBenefits = strBenefits .. "[NEWLINE]" .. Locale.ConvertTextKey( "TXT_KEY_VO_BENEFITS_LEVY" );
strBenefits = strBenefits .. "[NEWLINE][ICON_BULLET] All Congress and UN votes"
Controls.VassalBenefits:SetText(strBenefits);
Controls.VassalBenefits:SetToolTipString("At each new session, the master casts the vassal's full delegation. Tax and subsidy rates have no effect. On a shared team the team leader casts the transferred votes.")

-- Just in case :)
LuaEvents.RequestRefreshAdditionalInformationDropdownEntries();

ContextPtr:SetHide(true);