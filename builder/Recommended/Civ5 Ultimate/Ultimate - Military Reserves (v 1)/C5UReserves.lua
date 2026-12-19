-- Military Reserves | VMC v92 | No per-frame gameplay writes.
local C,MAX=Controls,GameDefines.MAX_MAJOR_CIVS
local MARK=GameInfoTypes.PROMOTION_C5U_RESERVE
local WAKE=CommandTypes.COMMAND_WAKE
local MSG=GameMessageTypes.GAMEMESSAGE_DO_COMMAND
local PROBE,STAND,FREE,RUSH=1486000000,1486000001,1486000002,1486000003
local function mobilisationTime()
    local id=Game.GetGameSpeedType and Game.GetGameSpeedType()
    if id==nil and PreGame and PreGame.GetGameSpeed then id=PreGame.GetGameSpeed() end
    local row=id and GameInfo.GameSpeeds[id]
    local times={GAMESPEED_QUICK=8,GAMESPEED_STANDARD=12,GAMESPEED_EPIC=18,GAMESPEED_MARATHON=36}
    return row and times[row.Type] or 12
end
local DELAY=mobilisationTime()
local bits={}
local function log(s) print("[C5UR1] "..s) end
local function yes(x) return x==true or x==1 end
local function tell(i,s)
    if Game.GetActivePlayer()==i then Events.GameplayAlertMessage("Military Reserves - "..s) end
end
if not MARK or MARK<0 then log("Missing database rows");return end
for j=0,13 do
    local id=GameInfoTypes["POLICY_C5U_RESERVE_"..j]
    if not id or id<0 then log("Missing database rows");return end
    bits[j]=id
end
local function owner(i)
    if not i or i<0 or i>=MAX then return end
    local p=Players[i]
    if p and p:IsAlive() and not p:IsMinorCiv() and not p:IsBarbarian() then return p end
end
local store
local function db()
    if not store then store=Modding.OpenSaveData() end
    return store
end
local function key(u)
    return "C5UR1_"..u:GetOwner().."_"..u:GetID().."_"..u:GetGameTurnCreated()
end
local function raw(u) return tostring(db().GetValue(key(u)) or "") end
local function save(u,s)
    db().SetValue(key(u),s)
    assert(raw(u)==s,"Save write failed")
end
local function marked(u) return u and yes(u:IsHasPromotion(MARK)) end
-- VMC 92 reports the role DEALING damage. Never write game state from
-- the damage getter. Repeated preview reads must return the same result.
local battle
local ATK=GameInfoTypes.BATTLEROLE_ATTACKER or 0
local DEF=GameInfoTypes.BATTLEROLE_DEFENDER or 1
GameEvents.BattleStarted.Add(function(kind)
    battle=nil
    if kind==0 or kind==1 or kind==2 then battle={} end
end)
GameEvents.BattleJoined.Add(function(player,id,role,city)
    local b=battle
    if not b or (role~=ATK and role~=DEF) then return end
    local p=Players[player]
    if role==ATK then
        b.source=player
        b.sourceID=yes(city) and -1 or id
        b.cap=nil
        if p and yes(city) then
            local c=p:GetCityByID(id)
            if c then b.cap=c:GetMaxHitPoints()-c:GetDamage() end
        elseif p then
            local a=p:GetUnitByID(id)
            if a then b.cap=a:GetCurrHitPoints() end
        end
        return
    end
    b.target=nil
    if not p or yes(city) then return end
    local u=p:GetUnitByID(id)
    if marked(u) and not u:IsDelayedDeath() then
        b.target=player
        b.id=id
        b.born=u:GetGameTurnCreated()
        b.before=u:GetCurrHitPoints()
    end
end)
GameEvents.BattleDamageDelta.Add(function(role,base)
    local b=battle
    if role~=ATK or not b or not b.target or not b.cap or base<=0 then return 0 end
    -- VMC caps positive deltas against the SOURCE's remaining HP. Never
    -- let that cap reduce a hit when the attacker is seriously wounded.
    local extra=math.min(base,math.max(0,b.cap-base))
    b.base,b.extra=base,extra
    return extra
end)
GameEvents.BattleFinished.Add(function()
    local b=battle
    battle=nil
    if not b or not b.base or b.extra>=b.base or not b.target then return end
    local p=Players[b.target]
    local u=p and p:GetUnitByID(b.id)
    if not u or u:IsDelayedDeath() or u:GetGameTurnCreated()~=b.born or not marked(u) then return end
    local hp=u:GetCurrHitPoints()
    -- Only make up a verified shortfall on this exact surviving defender.
    if hp>0 and b.before-hp==b.base+b.extra then
        u:ChangeDamage(math.min(hp,b.base-b.extra),b.source,b.sourceID)
    end
end)

local function state(u)
    local v=raw(u)
    if v=="" then
        assert(not marked(u),"Missing reserve record")
        return 0,0,0,-1,v
    end
    local mode,due,cost,turn,unit=v:match("^([012]):(%d+):(%d+):(%d+):(%d+)$")
    assert(mode and (mode~="0")==marked(u),"Reserve marker mismatch")
    if tonumber(unit)~=u:GetUnitType() then
        assert(mode=="0","Reserve type changed")
        return 0,0,0,-1,v
    end
    return tonumber(mode),tonumber(due),tonumber(cost),tonumber(turn),v
end
local function write(u,mode,due,cost)
    save(u,table.concat({mode,due,cost,Game.GetGameTurn(),u:GetUnitType()},":"))
end
local function home(u)
    local plot=u:GetPlot()
    return plot and plot:GetOwner()==u:GetOwner()
end
local function price(p,u)
    local city=p:GetCapitalCity()
    local n=city and city:GetUnitPurchaseCost(u:GetUnitType())
    return n and n>0 and math.ceil(n*35/100) or 0
end
local function eligible(u)
    if not u or u:IsDelayedDeath() or not u:IsCombatUnit() then return false end
    local d=u:GetDomainType()
    return d==DomainTypes.DOMAIN_LAND or d==DomainTypes.DOMAIN_SEA
end
-- The treasury charges a single empire-wide bill. Count eligible units
-- for 65% relief. Oligarchy already exempts city garrisons.
local function exemptions(p,skip)
    local n=0
    local ol=GameInfoTypes.POLICY_OLIGARCHY
    local free=ol and p:HasPolicy(ol) and not p:IsPolicyBlocked(ol)
    for u in p:Units() do
        -- Both R and M are immobilised. Only R (saved mode 1) gets relief.
        if u:GetID()~=skip and not u:IsDelayedDeath() and marked(u) and raw(u):match("^1:") then
            local info=GameInfo.Units[u:GetUnitType()]
            if not yes(info.NoMaintenance) and not (free and u:IsGarrisoned()) then n=n+1 end
        end
    end
    -- Civ V supports whole free-unit slots. Distribute 13 slots per
    -- 20 eligible unit-turns, monotonically within each turn. This is
    -- deterministic across peers, reloads, deaths and repeated UI orders.
    n=math.floor((13*n+((Game.GetGameTurn()*13+8)%20))/20)
    assert(n<16384,"Reserve limit")
    for j=0,13 do
        local id=bits[j]
        local want=math.floor(n/(2^j))%2==1
        if yes(p:HasPolicy(id))~=want then
            if want then p:GrantPolicy(id,true) else p:RevokePolicy(id) end
            assert(yes(p:HasPolicy(id))==want,"Maintenance update failed")
        end
    end
end
local function order(p,u,code)
    if not p or not p:IsHuman() or not p:IsTurnActive() or not eligible(u) then return nil,"Select your own combat unit." end
    if u:IsInCombat() or u:IsAttacking() or u:IsBusy() then return nil,"Wait for current orders to finish." end
    local mode,due,cost,last,old=state(u)
    local t=Game.GetGameTurn()
    local fee=0
    if code==STAND then
        if mode~=0 or last==t then return nil,"Already mobilised this turn." end
        if not home(u) then return nil,"Move into your own territory first." end
        -- Check the tile, including ships in port. Earlier saves must still allow recall.
        if yes(u:GetPlot():IsCity()) then
            return nil,"Move to a tile you own outside the city. Enter reserve next turn with full movement."
        end
        if u:IsEmbarked() or u:IsCargo() or u:HasCargo() or u:IsAutomated() then return nil,"Disembark, unload and cancel automation first." end
        if u:MaxMoves()<=0 or u:GetMoves()~=u:MaxMoves() or u:HasMoved() or u:IsOutOfAttacks() then return nil,"Use before moving or attacking." end
        local stamp=db().GetValue("C5UFM3_"..u:GetOwner().."_"..u:GetID().."_"..u:GetGameTurnCreated())
        if stamp and tonumber(tostring(stamp):match("^(%d+):"))==t then return nil,"Wait until next turn after Forced March." end
        cost=price(p,u)
    elseif code==FREE then
        if mode~=1 then return nil,"Already mobilising." end
    elseif code==RUSH then
        if mode==0 or cost<=0 then return nil,"No gold purchase price." end
        if p:GetGold()<cost then return nil,"Requires "..cost.." gold." end
        fee=cost
    else return nil,"Invalid order." end
    local token=3700+DELAY
    for _,v in ipairs({u:GetOwner(),u:GetID(),u:GetGameTurnCreated(),u:GetUnitType(),u:GetX(),u:GetY(),t,code,mode,due,cost,last}) do
        token=(token*65599+v+101)%2147483629
    end
    return {code=code,token=token+1,cost=cost,fee=fee,old=old}
end
local function apply(i,p,u,q)
    local t=Game.GetGameTurn()
    local was,move,cash=marked(u),u:GetMoves(),p:GetGold()
    local code=q.code
    local kind
    local ok,err=pcall(function()
        if code==FREE then
            write(u,2,t+DELAY,q.cost)
            exemptions(p)
            kind="Mobilise"
        else
            local lock=code==STAND
            write(u,lock and 1 or 0,0,lock and q.cost or 0)
            u:SetHasPromotion(MARK,lock)
            assert(marked(u)==lock,"Promotion rejected")
            local moves=lock and 0 or u:MaxMoves()
            u:SetMoves(moves)
            assert(u:GetMoves()==moves,"Movement rejected")
            exemptions(p)
            if q.fee>0 then
                p:ChangeGold(-q.fee)
                assert(p:GetGold()==cash-q.fee,"Payment rejected")
            end
            kind=lock and "Reserve" or code==RUSH and "Rush" or "Ready"
        end
    end)
    if not ok then
        if q.fee>0 and p:GetGold()==cash-q.fee then p:ChangeGold(q.fee) end
        if marked(u)~=was then u:SetHasPromotion(MARK,was) end
        if u:GetMoves()~=move then u:SetMoves(move) end
        if raw(u)~=q.old then save(u,q.old) end
        exemptions(p)
        error(err)
    end
    if code~=FREE and u.SetActivityType and ActivityTypes and ActivityTypes.ACTIVITY_AWAKE then
        pcall(u.SetActivityType,u,ActivityTypes.ACTIVITY_AWAKE)
    end
    log(table.concat({kind,t,i,u:GetID(),q.fee,code==FREE and t+DELAY or 0}," "))
    local text=code==STAND and "in reserve." or code==FREE and ("ready on turn "..(t+DELAY)..". Full upkeep resumes now.") or code==RUSH and ("ready for "..q.fee.." gold.") or "back on active duty."
    tell(i,u:GetName().." "..text)
end

-- VMC command hook. Keep the numeric interval disjoint from Arms Trading.
local handling,probe,flight=false,false,nil
local function receive(i,id,code,token)
    if flight and flight.i==i and flight.id==id and flight.code==code and flight.token==token then flight=nil end
    local p=owner(i)
    local u=p and p:GetUnitByID(id)
    if not u or u:GetOwner()~=i then return end
    local q,why=order(p,u,code)
    if not q or q.token~=token then
        log("Order check failed "..i.." "..id)
        tell(i,why or "Unit or turn changed. Check the unit again.")
        return
    end
    apply(i,p,u,q)
end
local function command(i,id,cmd,a,b,x,y,visible)
    if cmd==WAKE and a and a>=PROBE and a<=RUSH then
        if a==PROBE then probe=true;return false end
        if handling or yes(visible) then return false end
        handling=true
        local ok,err=pcall(receive,i,id,a,b)
        handling=false
        if not ok then log("Order error "..tostring(err));tell(i,"Order failed. Check Lua.log.") end
        return false
    end
    if cmd==CommandTypes.COMMAND_GIFT or cmd==CommandTypes.COMMAND_UPGRADE or cmd==CommandTypes.COMMAND_AUTOMATE then
        local p=owner(i)
        if p and marked(p:GetUnitByID(id)) then return false end
    end
    return true
end
GameEvents.CanDoCommand.Add(command)
local function turn(i)
    local p=owner(i)
    if not p then return end
    local t=Game.GetGameTurn()
    for u in p:Units() do
        if not u:IsDelayedDeath() and marked(u) then
            u:SetMoves(0)
            local ok,err=pcall(function()
                local mode,due,cost,last,old=state(u)
                if mode==2 and t>=due then
                    apply(i,p,u,{code=0,old=old,cost=0,fee=0})
                elseif mode==1 and (not home(u) or not p:IsHuman()) then
                    -- Do not strand a unit after border loss or an AI takeover.
                    apply(i,p,u,{code=FREE,old=old,cost=cost,fee=0})
                end
            end)
            if not ok then log("Order error "..tostring(err)) end
        end
    end
    exemptions(p)
end
GameEvents.PlayerDoTurn.Add(function(i)
    local ok,err=pcall(turn,i)
    if not ok then log("Order error "..tostring(err)) end
end)
GameEvents.UnitPrekill.Add(function(i,id)
    local p=owner(i)
    if not p or not marked(p:GetUnitByID(id)) then return end
    local ok,err=pcall(exemptions,p,id)
    if not ok then log("Order error "..tostring(err)) end
end)

-- Embedded in each standalone mod. All actions belong to Civ V's UnitPanel.
-- Use the native Additional Actions stack. Civ V controls its open state.
local panelPath="/InGame/WorldView/UnitPanel"
local function covered()
    if UI.IsCityScreenUp() then return true end
    if UIManager and UIManager.IsPopupUp then
        local ok,up=pcall(UIManager.IsPopupUp,UIManager)
        if ok and yes(up) then return true end
    end
    return false
end
local function dismissOnScreenChange(fn)
    for _,name in ipairs({"SerialEventGameMessagePopupShown","SerialEventEnterCityScreen",
            "AILeaderMessage","GameplaySetActivePlayer"}) do
        if Events[name] then Events[name].Add(fn) end
    end
end
local function selectedKey()
    local u=UI.GetHeadSelectedUnit()
    if not u or u:GetOwner()~=Game.GetActivePlayer() or u:IsDelayedDeath() or yes(u:IsPromotionReady()) then return end
    return u:GetOwner().."/"..u:GetID().."/"..u:GetGameTurnCreated()
end
local function unitAction(title,art)
    local a={title=title,art=art,help="",disabled=false,hidden=true}
    local button,icon,stack,frame,panel,native,oldArt,previousError
    local function tooltip()
        if button and not native then
            button:SetToolTipString("[COLOR_POSITIVE_TEXT]"..a.title.."[ENDCOLOR][NEWLINE]"..a.help)
        end
    end
    local function attach()
        panel=ContextPtr:LookUpControl(panelPath)
        if not panel then return end
        stack=ContextPtr:LookUpControl(panelPath.."/SecondaryStack") or panel:LookUpControl("SecondaryStack")
        if not stack then return end
        frame=ContextPtr:LookUpControl(panelPath.."/SecondaryStretchy")
        local instance={}
        panel:BuildInstanceForControl("UnitAction",instance,stack)
        button,icon=instance.UnitActionButton,instance.UnitActionIcon
        if not button then return end
        button:SetHide(true)
        button:RegisterCallback(Mouse.eLClick,function()
            if a.hidden or a.disabled or covered() or not a.bound or a.bound~=selectedKey() then return end
            if panel:IsHidden() or stack:IsHidden() then return end
            a.click()
        end)
        native=pcall(function()
            local tip={}
            TTManager:GetTypeControlTable("TypeUnitAction",tip)
            assert(tip.UnitActionMouseover and tip.UnitActionText and tip.UnitActionHotKey and tip.UnitActionHelp)
            button:SetToolTipCallback(function()
                tip.UnitActionText:SetText("[COLOR_POSITIVE_TEXT]"..a.title.."[ENDCOLOR]")
                tip.UnitActionHotKey:SetText("")
                tip.UnitActionHelp:SetText(a.help)
                local box=tip.UnitActionMouseover
                box:DoAutoSize()
                local size=box:GetSize()
                if size.x<350 then box:SetSizeVal(350,size.y) end
            end)
        end)
        tooltip()
    end
    local function paint()
        if not icon then return end
        local size=OptionsManager.GetSmallUIAssets() and not UI.IsTouchScreenEnabled() and 45 or 64
        local file="C5U"..a.art..size..".dds"
        if file==oldArt then return end
        icon:SetTexture(file)
        if icon.SetTextureOffsetVal then icon:SetTextureOffsetVal(0,0) end
        oldArt=file
    end
    local function layout(hide)
        if not hide and not button then attach() end
        if not button then return end
        if not hide then
            a.bound=selectedKey()
            hide=not a.bound or covered() or panel:IsHidden()
        end
        if hide then a.bound=nil else paint() end
        if a.hidden==hide then return end
        local before=stack:GetSize().y
        a.hidden=hide
        button:SetHide(hide)
        stack:CalculateSize()
        stack:ReprocessAnchoring()
        local delta=stack:GetSize().y-before
        if frame and delta~=0 then
            local sz=frame:GetSize()
            frame:SetSizeVal(sz.x,sz.y+delta)
        end
    end
    function a:SetHide(hide)
        local ok,err=pcall(layout,hide)
        if not ok and err~=previousError then previousError=err;log("Unit action "..self.title.." "..tostring(err)) end
    end
    function a:RegisterCallback(_,fn) self.click=fn end
    function a:SetText(text) self.title=text;tooltip() end
    function a:SetToolTipString(text) self.help=text;tooltip() end
    function a:SetDisabled(disabled)
        self.disabled=disabled
        if button then button:SetDisabled(disabled);button:SetAlpha(disabled and 0.46 or 1) end
    end
    return a
end

local Reserve=unitAction("Military Reserves","StandDown")
-- A separate world layer keeps stock flags and other UI add-ins intact.
-- Only the selected owner's badge can reopen the dialogue after Cancel.
-- Pool entries are reused, so revalidate the binding when clicked.
local reviewBadge
local pool,shown,previousBadgeError={},0,nil
local function clearBadges()
    for i=1,shown do
        pool[i].bound=nil
        pool[i].MapAnchor:SetHide(true)
    end
    shown=0
end
local function drawBadges()
    local viewer=Game.GetActivePlayer()
    local p=viewer and viewer>=0 and Players[viewer]
    if not p or covered() or (InStrategicView and yes(InStrategicView())) then clearBadges();return end
    local team=p:GetTeam()
    if not team or team<0 then clearBadges();return end
    local count,stack=0,{}
    local selected=UI.GetHeadSelectedUnit()
    local selectedID=selected and selected:GetOwner()==viewer and selected:GetID()
    for i=0,MAX-1 do
        local civ=owner(i)
        if civ then
            for u in civ:Units() do
                if not u:IsDelayedDeath() and marked(u) and not u:IsCargo() then
                    local plot=u:GetPlot()
                    if plot and yes(plot:IsVisible(team,false)) and not yes(u:IsInvisible(team,false,1)) then
                        local mode=raw(u):match("^([12]):")
                        if mode then
                            count=count+1
                            local slot=pool[count]
                            if not slot then
                                slot={}
                                ContextPtr:BuildInstanceForControl("C5UReserveBadge",slot,C.ReserveLayer)
                                slot.MapAnchor:SetHide(true)
                                slot.Recall:RegisterCallback(Mouse.eLClick,function()
                                    if slot.bound then reviewBadge(slot.bound) end
                                end)
                                pool[count]=slot
                            end
                            local x,y,z=GridToWorld(u:GetX(),u:GetY())
                            local idx=plot:GetPlotIndex()
                            local col=stack[idx] or 0
                            stack[idx]=col+1
                            local dx,dy=31,0
                            if plot:IsCity() then dx,dy=u:IsGarrisoned() and -72 or 72,-37 end
                            slot.Badge:SetOffsetVal(dx+col*25,dy)
                            slot.MapAnchor:SetWorldPositionVal(x,y,z+35)
                            slot.Grey:SetHide(mode~="1")
                            slot.Amber:SetHide(mode~="2")
                            slot.bound=i==viewer and selectedID==u:GetID() and p:IsTurnActive()
                                and not yes(u:IsPromotionReady()) and key(u) or nil
                            slot.Recall:SetHide(not slot.bound)
                            shown=math.max(shown,count)
                            slot.MapAnchor:SetHide(false)
                        end
                    end
                end
            end
        end
    end
    for j=count+1,shown do
        pool[j].bound=nil
        pool[j].MapAnchor:SetHide(true)
    end
    shown=count
end
local function refreshBadges()
    local ok,err=pcall(drawBadges)
    if not ok then
        clearBadges()
        if previousBadgeError~=err then log("UI error badges "..tostring(err));previousBadgeError=err end
    end
end
-- Remove stale information immediately when visibility changes. Rebuild
-- with current sight on the next refresh, outside the event callback.
if Events.HexFOWStateChanged then Events.HexFOWStateChanged.Add(function(_,fog) if fog~=2 then clearBadges() end end) end
if Events.UnitVisibilityChanged then Events.UnitVisibilityChanged.Add(function(_,_,visible) if not yes(visible) then clearBadges() end end) end
if Events.StrategicViewStateChanged then Events.StrategicViewStateChanged.Add(clearBadges) end
if Events.SerialEventEnterCityScreen then Events.SerialEventEnterCityScreen.Add(clearBadges) end

-- Only the local interface knows the selected unit. The message carries
-- the unit id and a quote bound to the turn, price, location and state.
local view,elapsed=nil,0
local function close()
    view=nil
    for _,c in ipairs({C.Panel,C.Standard,C.Rush,C.Cancel}) do c:SetHide(true) end
end
dismissOnScreenChange(function() close();clearBadges();Reserve:SetHide(true) end)
if LuaEvents then LuaEvents.C5UCloseTradeAndReserves.Add(close) end
local function current()
    local i=Game.GetActivePlayer()
    local p=owner(i)
    if not p or not p:IsHuman() or not p:IsTurnActive() or covered() then return end
    local u=UI.GetHeadSelectedUnit()
    if eligible(u) and u:GetOwner()==i then return p,u end
end
local function describe(mode,due)
    if mode==0 then return "Military Reserves" end
    if mode==1 then return "Mobilise" end
    local wait=math.max(0,due-Game.GetGameTurn())
    return "Mobilising ("..wait..")"
end
-- Civ V owns the whole action area while a promotion is pending.
-- Only touch the local shortcut buttons. Preserve offers and network orders.
local function promotionPending()
    local unit=UI.GetHeadSelectedUnit()
    return unit~=nil and yes(unit:IsPromotionReady())
end
local function clearPromotionArea()
    if promotionPending() then
        Reserve:SetHide(true)
    end
end
Events.UnitSelectionChanged.Add(clearPromotionArea)
Events.SerialEventUnitInfoDirty.Add(clearPromotionArea)
local function refresh()
    local p,u=current()
    if not u then Reserve:SetHide(true);close();return end
    local mode,due,cost=state(u)
    if view and (view.key~=key(u) or view.turn~=Game.GetGameTurn() or view.mode~=mode) then close() end
    Reserve.art=mode==0 and "StandDown" or "CallUp"
    Reserve:SetHide(view~=nil or promotionPending())
    Reserve:SetText(flight and "Awaiting order" or describe(mode,due))
    local q,why=order(p,u,mode==0 and STAND or FREE)
    local blocked=mode==0 and not q
    Reserve:SetDisabled(flight~=nil or blocked)
    local fee=mode==0 and (q and q.cost or 0) or cost
    local delay=mode==2 and math.max(0,due-Game.GetGameTurn()) or DELAY
    local recall=(mode==2 and "Ready in " or "Mobilise in ")..delay..(delay==1 and " turn" or " turns")..
        (fee>0 and (" or now for "..fee.." [ICON_GOLD].") or ".")
    local upkeep=mode==2 and "Full upkeep while mobilising."
        or "35% in reserve. Full upkeep when mobilisation starts."
    Reserve:SetToolTipString(upkeep.."[NEWLINE]Double damage until active duty.[NEWLINE]"..
        (blocked and why or recall))
    if not view then return end
    local r,reason=order(p,u,RUSH)
    C.Name:SetText(u:GetName())
    C.Status:SetText(mode==0 and "Active duty" or mode==1 and "In reserve" or ("Free mobilisation completes on turn "..due))
    C.Details:SetText(upkeep)
    C.Hint:SetText(mode==0 and (why or recall) or (reason or recall))
    C.Standard:SetOffsetVal(mode==0 and 0 or -123,79)
    C.Standard:SetHide(false)
    C.Standard:SetDisabled(not q)
    C.Standard:SetText(mode==0 and "Place in reserve" or mode==1 and "No fee  ("..DELAY.." turns)" or ("Ready on turn "..due))
    C.Rush:SetHide(mode==0)
    C.Rush:SetDisabled(not r)
    C.Rush:SetText(fee>0 and ("Mobilise now  "..fee.." [ICON_GOLD]") or "Unavailable")
    view.q,view.r=q,r
end
local function open()
    if flight or view or promotionPending() then return end
    local p,u=current()
    if not u then return end
    probe=false
    u:CanDoCommand(WAKE,PROBE,0,1,0)
    if not probe then tell(u:GetOwner(),"Command hook unavailable. Check DLL v92.");return end
    if LuaEvents then LuaEvents.C5UCloseTradeAndReserves() end
    view={key=key(u),mode=state(u),turn=Game.GetGameTurn()}
    C.Panel:SetHide(false)
    C.Cancel:SetHide(false)
    refresh()
end
local function send(rush)
    if not view or flight then return end
    local q
    if rush then q=view.r else q=view.q end
    if not q then return end
    local p,u=current()
    if not u or view.key~=key(u) or promotionPending() then close();return end
    local now=order(p,u,q.code)
    if not now or now.token~=q.token then close();tell(u:GetOwner(),"Order changed. Review the unit again.");return end
    local i=u:GetOwner()
    flight={i=i,id=u:GetID(),code=q.code,token=q.token,age=0}
    close()
    local ok,err=pcall(Game.SelectionListGameNetMessage,MSG,WAKE,q.code,q.token,0,false,false)
    if not ok then flight=nil;log("Order error "..tostring(err));tell(i,"Unable to send order.") end
end
local previous
local function safe(fn)
    local ok,err=pcall(fn)
    if not ok then
        close()
        Reserve:SetHide(true)
        if err~=previous then log("UI error "..tostring(err));previous=err end
    end
end
-- The engine hides both action stacks at zero movement. Detect a new
-- selection independently of UnitPanel. Only present the existing quote.
-- A state change on the same selection (stand down, echo, Cancel, timer)
-- must never open another dialogue.
local lastSelection
local function canReview(u)
    return u and marked(u) and not promotionPending() and not flight and not view
        and not (InStrategicView and yes(InStrategicView()))
end
reviewBadge=function(bound)
    safe(function()
        local _,u=current()
        if canReview(u) and key(u)==bound then
            lastSelection=bound
            open()
        end
    end)
end
local function updateSelection()
    local u=UI.GetHeadSelectedUnit()
    local id=u and u:GetOwner()==Game.GetActivePlayer() and not u:IsDelayedDeath() and key(u) or nil
    local changed=id~=lastSelection
    lastSelection=id
    if view and (changed or promotionPending()) then close() end
    if changed and id and canReview(u) then open() end
end
local function bind(c,fn) c:RegisterCallback(Mouse.eLClick,function() safe(fn) end) end
bind(Reserve,open)
bind(C.Standard,function() send(false) end)
bind(C.Rush,function() send(true) end)
bind(C.Cancel,close)
ContextPtr:SetInputHandler(function(msg,k)
    if view and msg==KeyEvents.KeyDown and k==Keys.VK_ESCAPE then close();return true end
    return false
end)
ContextPtr:SetUpdate(function(dt)
    if flight then
        flight.age=flight.age+dt
        if flight.age>=8 then
            log("No echo")
            tell(flight.i,"No confirmation. Check the unit before retrying.")
            flight=nil
        end
    end
    elapsed=elapsed+dt
    if elapsed>=0.25 then elapsed=0;safe(updateSelection);safe(refresh);refreshBadges() end
end)
Events.GameplaySetActivePlayer.Add(function() clearBadges();close();Reserve:SetHide(true);flight=nil end)
log("Loaded")
