-- Civilization V Ultimate | Frontier Development 1 | Fortress Borders 3 + VMC 92
-- No timers, stored prices or unit consumption. Only the command callback settles.
local POST = GameInfoTypes.IMPROVEMENT_C5U_OUTPOST
local PRICE, CODE, PROBE = 500,1493000000,1492999999
local WAKE, MSG = CommandTypes.COMMAND_WAKE, GameMessageTypes.GAMEMESSAGE_DO_COMMAND
local function log(s) print("[C5UFD1] "..s) end
if not POST then log("Missing database rows") return end
local function yes(x) return x==true or x==1 end
local function tell(i,s)
    if Game.GetActivePlayer()==i then Events.GameplayAlertMessage("Frontier Development - "..s) end
end
local function entry(i,id)
    if not i or i<0 or i>=GameDefines.MAX_MAJOR_CIVS then return end
    local p=Players[i]
    if not p or not p:IsAlive() or not p:IsHuman() or not p:IsTurnActive() then return end
    local u=p:GetUnitByID(id)
    if not u or u:GetOwner()~=i or not u:IsCombatUnit() or u:IsDelayedDeath()
        or u:GetDomainType()~=DomainTypes.DOMAIN_LAND or u:IsEmbarked() or u:IsCargo() then return end
    if GameInfoTypes.PROMOTION_C5U_RESERVE and u:IsHasPromotion(GameInfoTypes.PROMOTION_C5U_RESERVE) then return end
    local q=u:GetPlot()
    if not q or q:IsCity() or q:GetImprovementType()~=POST or q:GetOwner()~=i
        or q:GetCityPurchaseID()>=0 then return end
    local marker=(q:GetScriptData() or ""):match("%[C5UFB1:(%-?%d+):%d+:%-?%d+:[%d,]*%]")
    if tonumber(marker)~=i then return end
    return p,u,q
end
local function check(p,q)
    if q:IsImprovementPillaged() then return "Repair the outpost first." end
    if yes(Game.IsOption(GameOptionTypes.GAMEOPTION_ONE_CITY_CHALLENGE)) and p:GetNumCities()>0 then
        return "One City Challenge prevents another city."
    end
    if p:IsEmpireVeryUnhappy() then return "Your empire is too unhappy to found a city." end
    if not yes(p:CanFound(q:GetX(),q:GetY(),false)) then
        return "You cannot found a city here. Check the distance to nearby cities."
    end
    if p:GetGold()<PRICE then return "You need 500 gold. You have "..p:GetGold().."." end
end
-- Bind the order to the selected garrison, turn and site. Never use UI state at delivery.
local function token(u,q)
    local h=CODE
    for _,v in ipairs({Game.GetGameTurn(),u:GetOwner(),u:GetID(),u:GetGameTurnCreated(),
            u:GetUnitType(),q:GetPlotIndex(),PRICE}) do h=(h*65599+v+101)%2147483629 end
    return h+1
end
local function settle(i,id,t,x,y)
    local p,u,q=entry(i,id)
    if not q or x~=q:GetX() or y~=q:GetY() or token(u,q)~=t then
        return "The garrison or outpost changed. Order cancelled."
    end
    local why=check(p,q)
    if why then return why end
    local before=p:GetGold()
    local paid=pcall(p.ChangeGold,p,-PRICE)
    local delta=before-p:GetGold()
    if not paid or delta~=PRICE then
        if delta~=0 then p:ChangeGold(delta) end
        log("Treasury mismatch")
        return "Payment failed. Check the treasury."
    end
    -- Found returns void and can quietly refuse. The city on this plot is the receipt.
    -- Native founding assigns the ring and fires PlayerCityFounded for the other mods.
    local ok,err=pcall(function() p:Found(x,y,-1) end)
    local city=q:IsCity() and q:GetPlotCity()
    if not city or city:GetOwner()~=i then
        p:ChangeGold(PRICE)
        if p:GetGold()~=before then log("Treasury mismatch") end
        if not ok then log("Order error "..tostring(err)) end
        return "City could not be founded. Payment returned."
    end
    if not ok then log("Order error after city creation "..tostring(err)) end
    log(table.concat({"Establish",Game.GetGameTurn(),i,q:GetPlotIndex(),city:GetID(),PRICE}," "))
    return "City established for 500 gold."
end
local flight,handling,probed,shown
GameEvents.CanDoCommand.Add(function(i,id,cmd,a,b,x,y,visible)
    if cmd~=WAKE or (a~=CODE and a~=PROBE) then return true end
    if a==PROBE then probed=true return false end
    if yes(visible) or handling then return false end
    handling=true
    local ok,msg=pcall(settle,i,id,b,x,y)
    handling=false
    if flight and flight.i==i and flight.id==id and flight.t==b then flight=nil end
    if not ok then log("Order error "..tostring(msg)) msg="Check the city and game log." end
    pcall(tell,i,msg)
    return false
end)
-- Embedded in each standalone mod. All actions belong to Civ V's UnitPanel.
-- Use the same stock button, tooltip and stack as Forced March.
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
        stack=ContextPtr:LookUpControl(panelPath.."/PrimaryStack") or panel:LookUpControl("PrimaryStack")
        if not stack then return end
        frame=ContextPtr:LookUpControl(panelPath.."/PrimaryStretchy")
        local instance={}
        panel:BuildInstanceForControl("UnitAction",instance,stack)
        button,icon=instance.UnitActionButton,instance.UnitActionIcon
        if not button then return end
        button:SetHide(true)
        button:RegisterCallback(Mouse.eLClick,function()
            if a.hidden or a.disabled or covered() or not a.bound or a.bound~=selectedKey() then return end
            if panel:IsHidden() then return end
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

local B=unitAction("Establish City","Establish")
dismissOnScreenChange(function() shown=nil;B:SetHide(true) end)
local function current()
    if covered() then return end
    local u=UI.GetHeadSelectedUnit()
    local i=Game.GetActivePlayer()
    if u and u:GetOwner()==i then return entry(i,u:GetID()) end
end
-- Civ V owns the whole action area while a promotion is pending.
-- Only touch the local shortcut buttons. Preserve offers and network orders.
local function promotionPending()
    local unit=UI.GetHeadSelectedUnit()
    return unit~=nil and yes(unit:IsPromotionReady())
end
local function clearPromotionArea()
    if promotionPending() then
        B:SetHide(true)
    end
end
Events.UnitSelectionChanged.Add(clearPromotionArea)
Events.SerialEventUnitInfoDirty.Add(clearPromotionArea)
local function refresh()
    local p,u,q=current()
    shown=nil
    if not q or promotionPending() then B:SetHide(true); return end
    B:SetHide(false)
    local why=check(p,q)
    if not why and not flight then shown=token(u,q) end
    B:SetDisabled(not shown)
    B:SetToolTipString("Spend 500 [ICON_GOLD] to establish a city here.[NEWLINE]"..
        (flight and "Awaiting order." or why or "Your unit stays here. Outpost upkeep ends."))
end
local function send()
    if flight or not shown or promotionPending() then return end
    local p,u,q=current()
    if not q or token(u,q)~=shown or check(p,q) then refresh() return end
    probed=false
    u:CanDoCommand(WAKE,PROBE,0,1,0)
    local i=u:GetOwner()
    if not probed then tell(i,"Command unavailable. Check DLL v92 and the pack version.") return end
    flight={i=i,id=u:GetID(),t=shown,age=0}
    local ok,err=pcall(Game.SelectionListGameNetMessage,MSG,WAKE,CODE,shown,0,false,false)
    if not ok then flight=nil log("Order error "..tostring(err)) tell(i,"Order could not be sent.") end
    refresh()
end
local last
local function safe(fn)
    local ok,err=pcall(fn)
    if not ok then
        shown=nil B:SetHide(true)
        if err~=last then log("UI error "..tostring(err)) last=err end
    end
end
B:RegisterCallback(Mouse.eLClick,function() safe(send) end)
local elapsed=0
ContextPtr:SetUpdate(function(dt)
    elapsed=elapsed+dt
    if elapsed<0.15 then return end
    if flight then
        flight.age=flight.age+elapsed
        if flight.i~=Game.GetActivePlayer() then flight=nil
        elseif flight.age>=10 then
            local i=flight.i
            flight=nil log("No echo") tell(i,"Check whether the city appeared before trying again.")
        end
    end
    elapsed=0
    safe(refresh)
end)
log("Frontier Development ready")
