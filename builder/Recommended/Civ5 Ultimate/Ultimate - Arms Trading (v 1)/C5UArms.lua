-- Civ V Ultimate | Arms Trading 1 | VMC v92
-- Native command delivery. Only tagged orders are consumed. The UI never
-- changes a treasury or transfers a unit. State is saved per selling player.
local MAX = GameDefines.MAX_MAJOR_CIVS
local WAKE, GIFT = CommandTypes.COMMAND_WAKE, CommandTypes.COMMAND_GIFT
local MSG = GameMessageTypes.GAMEMESSAGE_DO_COMMAND
local BASE, YES, NO, CANCEL = 1460000000,1470000000,1470000100,1470000200
local function log(s) print("[C5UArms1] " .. s) end
local function yes(x) return x == true or x == 1 end
local function human(i)
    if not i or i < 0 or i >= MAX then return false end
    local p = Players[i]
    return p and p:IsAlive() and p:IsHuman() and not p:IsMinorCiv() and not p:IsBarbarian()
end
local function notify(a,b,msg)
    local p = Game.GetActivePlayer()
    if p == a or p == b then Events.GameplayAlertMessage("Arms Trading - " .. msg) end
end
local function saleUnit(u)
    if not u or u:IsDelayedDeath() or not u:IsCombatUnit() then return false end
    local domain = u:GetDomainType()
    return domain == DomainTypes.DOMAIN_LAND or domain == DomainTypes.DOMAIN_SEA
end
local function carrier(u)
    return u and not u:IsDelayedDeath() and not u:IsBusy() and not u:IsTrade()
end

local store,book = nil,{}
local function db()
    if not store then store = Modding.OpenSaveData() end
    return store
end
local function key(s) return "C5UArms1_S" .. s end
local fields = {"seq","turn","s","b","id","born","kind","x","y","hp","price"}
local function encode(o)
    local part = {}
    for i,k in ipairs(fields) do part[i] = tostring(o[k]) end
    return table.concat(part,":")
end
-- The token binds a reply to these exact terms and this offer sequence.
-- Only a command from the buyer's own unit can accept.
local function token(o)
    local raw,h = encode(o),859
    for i=1,#raw do h = (h*131 + raw:byte(i)) % 2147483629 end
    return h+1
end
local function slot(s)
    if book[s] then return book[s] end
    local raw = db().GetValue(key(s))
    local item = {seq=0}
    if raw ~= nil and raw ~= "" then
        raw = tostring(raw)
        if raw:match("^X%d+$") then
            item.seq = tonumber(raw:sub(2))
        else
            local o,n = {},0
            for v in raw:gmatch("[^:]+") do
                n=n+1
                if not fields[n] then error("Invalid offer length") end
                o[fields[n]]=tonumber(v)
            end
            assert(n==#fields and encode(o)==raw and o.s==s and o.b>=0 and o.b<MAX
                and o.b~=s and o.price>=1 and o.price<=99999,"Invalid saved offer")
            o.token=token(o)
            item={seq=o.seq,offer=o}
        end
    end
    book[s]=item
    return item
end
local function save(s,o)
    local seq = o and o.seq or slot(s).seq
    local raw = o and encode(o) or ("X" .. seq)
    local d = db()
    d.SetValue(key(s),raw)
    assert(d.GetValue(key(s))==raw,"Offer save failed")
    book[s]={seq=seq,offer=o}
end
local function eligible(s,b,u)
    if not human(s) or not human(b) or s==b then return "Move into another human player's territory." end
    if not saleUnit(u) or u:GetOwner()~=s then return "Choose a land or naval combat unit." end
    if GameInfoTypes and GameInfoTypes.PROMOTION_C5U_RESERVE and u:IsHasPromotion(GameInfoTypes.PROMOTION_C5U_RESERVE) then return "Mobilise this unit first." end
    local plot=u:GetPlot()
    if not plot or plot:GetOwner()~=b then return "Deliver the unit to the buyer's territory." end
    local st,bt=Players[s]:GetTeam(),Players[b]:GetTeam()
    if st~=bt and (not Teams[st]:IsHasMet(bt) or Teams[st]:IsAtWar(bt)) then
        return "You must have met and be at peace."
    end
    if u:IsEmbarked() or u:IsCargo() or u:HasCargo() then return "Disembark and unload all cargo first." end
    if u:IsBusy() or u:IsInCombat() or u:IsAttacking() then return "Wait for the unit to finish its orders." end
    if not u:CanGift(0,1) then return "Civ V does not allow a gift here." end
    local stamp = db().GetValue("C5UFM3_" .. s .. "_" .. u:GetID() .. "_" .. u:GetGameTurnCreated())
    if stamp and tonumber(tostring(stamp):match("^(%d+):"))==Game.GetGameTurn() then
        return "Wait until next turn after Forced March."
    end
end
local function snapshot(s,b,u,price)
    local o={s=s,b=b,id=u:GetID(),kind=u:GetUnitType(),born=u:GetGameTurnCreated(),
        x=u:GetX(),y=u:GetY(),hp=u:GetCurrHitPoints(),price=price,
        seq=slot(s).seq+1,turn=Game.GetGameTurn()}
    o.token=token(o)
    return o
end
local function unitFor(o)
    if not human(o.s) or not human(o.b) then return nil,"A player left the trade." end
    local u=Players[o.s]:GetUnitByID(o.id)
    if not u or u:IsDelayedDeath() or u:GetGameTurnCreated()~=o.born or u:GetUnitType()~=o.kind
        or u:GetX()~=o.x or u:GetY()~=o.y or u:GetCurrHitPoints()~=o.hp then
        return nil,"The unit changed or moved."
    end
    local reason=eligible(o.s,o.b,u)
    if reason then return nil,reason end
    return u
end
local function endOffer(o,msg)
    save(o.s,nil)
    notify(o.s,o.b,msg)
    log("Closed " .. o.token .. " " .. msg)
end
local function transfer(o)
    local u,why=unitFor(o)
    if not u then endOffer(o,why); return end
    local buyer,seller=Players[o.b],Players[o.s]
    local funds,income=buyer:GetGold(),seller:GetGold()
    if funds<o.price then endOffer(o,"Insufficient gold. No sale."); return end
    if not u:CanDoCommand(GIFT,-1,-1,0,1) then endOffer(o,"Gift unavailable. No sale."); return end
    local plot=u:GetPlot()
    local existing={}
    for i=0,plot:GetNumUnits()-1 do
        local v=plot:GetUnit(i)
        if v and v:GetOwner()==o.b then existing[v:GetID()]=true end
    end
    -- Close first to prevent a re-entrant or duplicate reply settling twice.
    -- Use the stock gift routine so the game handles conversion and promotions.
    save(o.s,nil)
    u:DoCommand(GIFT,-1,-1)
    local received
    for i=0,plot:GetNumUnits()-1 do
        local v=plot:GetUnit(i)
        if v and v:GetOwner()==o.b and not existing[v:GetID()] and v:GetUnitType()==o.kind
            and not v:IsDelayedDeath() then received=v; break end
    end
    if not received then
        log("Gift not confirmed " .. o.token)
        notify(o.s,o.b,"Gift unconfirmed. No gold taken.")
        return
    end
    buyer:ChangeGold(-o.price)
    seller:ChangeGold(o.price)
    received:SetMoves(0)
    log("Sold " .. o.token .. " unit " .. o.id .. " from " .. o.s .. " to " .. o.b ..
        " new unit " .. received:GetID() .. " price " .. o.price)
    if buyer:GetGold()~=funds-o.price or seller:GetGold()~=income+o.price then
        log("Treasury mismatch " .. o.token)
        notify(o.s,o.b,"Check both treasuries before continuing.")
        return
    end
    notify(o.s,o.b,"Unit sold for " .. o.price .. " [ICON_GOLD].")
end

local flight,probe,handling=nil,false,false
local function process(p,id,code,t)
    if flight and flight.p==p and flight.code==code and flight.token==t then flight=nil end
    if not human(p) or not Players[p]:IsTurnActive() then return end
    local u=Players[p]:GetUnitByID(id)
    if not carrier(u) or u:GetOwner()~=p then return end
    if code>=BASE and code<BASE+MAX*100000 then
        local b=math.floor((code-BASE)/100000)
        local price=(code-BASE)%100000
        if price==0 or slot(p).offer then return end
        local reason=eligible(p,b,u)
        if reason then notify(p,p,reason); return end
        local o=snapshot(p,b,u,price)
        if o.token~=t then notify(p,p,"Offer changed. Please reopen it."); return end
        save(p,o)
        log("Offer " .. t .. " from " .. p .. " to " .. b .. " price " .. price)
        notify(p,p,"Offer sent.")
        notify(b,b,"New unit offer. Select a unit and open Additional Actions to review it.")
        return
    end
    local s=(code-YES)%100
    if s>=MAX or code<YES or code>CANCEL+MAX-1 then return end
    local o=slot(s).offer
    if not o or o.token~=t then return end
    if code==CANCEL+s and p==s then endOffer(o,"Offer withdrawn.")
    elseif code==NO+s and p==o.b then endOffer(o,"Offer declined.")
    elseif code==YES+s and p==o.b then transfer(o) end
end

-- VMC calls CanDoCommand before executing an incoming unit command. Reserve
-- a range of data values on WAKE, veto that action, and allow normal orders.
-- A local test-visible probe first checks the hook without issuing any order.
local function onCommand(p,id,cmd,a,b,x,y,visible)
    if cmd~=WAKE or not a or a<BASE-1 or a>=CANCEL+MAX then return true end
    if a==BASE-1 then probe=true; return false end
    if yes(visible) or handling then return false end
    handling=true
    local ok,err=pcall(process,p,id,a,b)
    handling=false
    if not ok then
        log("Order error " .. tostring(err))
        notify(p,p,"Order error. Check the game log before retrying.")
    end
    return false
end
GameEvents.CanDoCommand.Add(onCommand)
GameEvents.PlayerDoTurn.Add(function(p)
    if p<0 or p>=MAX then return end
    local ok,err=pcall(function()
        local o=slot(p).offer
        if o and o.turn<Game.GetGameTurn() then endOffer(o,"Offer expired.") end
    end)
    if not ok then log("Expiry error " .. tostring(err)) end
end)

-- Interface state is local. No gameplay effects are applied on button click.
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

local Sell=unitAction("Sell Unit","Sell")
local Inbox=unitAction("Review Offer","Offer")
local C=Controls
local mode,shown,viewer,elapsed,checked=nil,nil,nil,0,false
local function selected(p)
    local u=UI.GetHeadSelectedUnit()
    if u and u:GetOwner()==p and carrier(u) then return u end
end
local function close()
    mode,shown=nil,nil
    C.Panel:SetHide(true)
end
dismissOnScreenChange(function() close();Sell:SetHide(true);Inbox:SetHide(true) end)
if LuaEvents then LuaEvents.C5UCloseTradeAndReserves.Add(close) end
local function civ(i) return Players[i]:GetCivilizationShortDescription() end
local function cost(s,u)
    local city=Players[s]:GetCapitalCity()
    if city then
        local n=city:GetUnitPurchaseCost(u:GetUnitType())
        if n and n>0 and n<=99999 then return tostring(n) end
    end
    return ""
end
local function price()
    local text=C.Price:GetText() or ""
    if text:match("^%d+$") and #text<=5 and tonumber(text)>0 then return tonumber(text) end
end
local function available(u)
    if not u then return "Select one of your own idle units to send a reply." end
    if not checked then
        probe=false
        u:CanDoCommand(WAKE,BASE-1,0,1,0)
        checked=probe
        if not checked then return "Command hook unavailable. Check DLL v92 and the pack version." end
        log("Command hook confirmed")
    end
end
local function inbox(p)
    for s=0,MAX-1 do
        local o=slot(s).offer
        if o and o.b==p then return o end
    end
end
local function details(o)
    local row=GameInfo.Units[o.kind]
    local name=row and Locale.ConvertTextKey(row.Description) or "Unit"
    return name .. "   /   " .. o.hp .. " HP   /   Tile " .. o.x .. ", " .. o.y
end
local function open(which,o)
    if LuaEvents then LuaEvents.C5UCloseTradeAndReserves() end
    mode,shown=which,o
    C.Heading:SetText(which=="sell" and "Sell Unit" or which=="buy" and "Unit Offer" or "Your Offer")
    C.Parties:SetText("Seller " .. civ(o.s) .. "    /    Buyer " .. civ(o.b))
    C.Unit:SetText(details(o))
    C.Edit:SetHide(which~="sell")
    C.Cost:SetHide(which=="sell")
    if which=="sell" then C.Price:SetText(cost(o.s,Players[o.s]:GetUnitByID(o.id))) end
    C.Confirm:SetText(which=="sell" and "Send Offer" or which=="buy" and "Accept" or "Withdraw")
    C.Reject:SetText(which=="buy" and "Decline" or "Close")
    C.Panel:SetHide(false)
end
-- Civ V owns the whole action area while a promotion is pending.
-- Only touch the local shortcut buttons. Preserve offers and network orders.
local function promotionPending()
    local unit=UI.GetHeadSelectedUnit()
    return unit~=nil and yes(unit:IsPromotionReady())
end
local function clearPromotionArea()
    if promotionPending() then
        Sell:SetHide(true); Inbox:SetHide(true)
    end
end
Events.UnitSelectionChanged.Add(clearPromotionArea)
Events.SerialEventUnitInfoDirty.Add(clearPromotionArea)
local function refresh()
    local p=Game.GetActivePlayer()
    if viewer~=p then close(); viewer=p end
    if not human(p) or not Players[p]:IsTurnActive() or covered()
        or not (yes(Game.IsNetworkMultiPlayer()) or yes(Game.IsHotSeat())) then
        Sell:SetHide(true); Inbox:SetHide(true); close(); return
    end
    local u=selected(p)
    local own=slot(p).offer
    local incoming=inbox(p)
    local visible=own or saleUnit(u)
    local promoting=promotionPending()
    Sell:SetHide(promoting or not visible)
    Inbox:SetHide(promoting or not incoming)
    if visible then
        local why
        if not own then why=eligible(p,u:GetPlot():GetOwner(),u) end
        why=why or available(u)
        Sell:SetText(own and "View Offer" or "Sell Unit")
        Sell:SetToolTipString(why or (own and "View or withdraw your offer." or "Offer this unit to the owner of this tile."))
        Sell:SetDisabled(flight~=nil or (not own and why~=nil))
    end
    Inbox:SetToolTipString(incoming and ("Review a unit offered for "..incoming.price.." [ICON_GOLD].") or "Review a unit offer.")
    Inbox:SetDisabled(flight~=nil)
    if not shown then return end
    local o=shown
    if mode=="sell" then
        if not u or own or p~=o.s or u:GetID()~=o.id or u:GetX()~=o.x or u:GetY()~=o.y
            or u:GetUnitType()~=o.kind or u:GetCurrHitPoints()~=o.hp or u:GetGameTurnCreated()~=o.born then close(); return end
    elseif slot(o.s).offer~=o or (mode=="buy" and o.b~=p) or (mode=="own" and o.s~=p) then close(); return end
    local why=available(u)
    local blockReply=why~=nil
    if mode=="sell" then
        why=why or eligible(p,o.b,u)
        if not price() then why=why or "Enter a price from 1 to 99,999 gold." end
    else
        local line=o.price .. " [ICON_GOLD]"
        if mode=="buy" then
            local _,reason=unitFor(o)
            local funds=Players[p]:GetGold()
            line=line .. "    /    Treasury " .. funds .. " [ICON_GOLD]"
            why=why or reason
            if funds<o.price then why=why or "You do not have enough gold." end
        end
        C.Cost:SetText(line)
    end
    C.Confirm:SetDisabled(why~=nil or flight~=nil)
    C.Reject:SetDisabled(mode=="buy" and (blockReply or flight~=nil))
    C.Hint:SetText(why or "The unit stays on this tile and ends its move.[NEWLINE]Offer expires when the seller's next turn starts.")
end
local function send(p,code,t)
    if flight or not Players[p]:IsTurnActive() then return end
    local why=available(selected(p))
    if why then notify(p,p,why); return end
    flight={p=p,code=code,token=t,age=0}
    close()
    log("Send " .. p .. " " .. code .. " " .. t)
    local ok,err=pcall(Game.SelectionListGameNetMessage,MSG,WAKE,code,t,0,false,false)
    if not ok then flight=nil; log(tostring(err)); notify(p,p,"Order could not be sent.") end
end
local function sell()
    if promotionPending() then return end
    refresh()
    local p=Game.GetActivePlayer()
    if not human(p) or not Players[p]:IsTurnActive() or flight then return end
    local own=slot(p).offer
    if own then open("own",own)
    else
        local u=selected(p)
        if not saleUnit(u) then return end
        local b=u:GetPlot():GetOwner()
        local why=eligible(p,b,u) or available(u)
        if why then notify(p,p,why); return end
        open("sell",snapshot(p,b,u,1))
    end
    refresh()
end
local function review()
    if promotionPending() then return end
    local p=Game.GetActivePlayer()
    local o=inbox(p)
    if o and not flight then open("buy",o); refresh() end
end
local function reply(positive)
    refresh()
    if not shown or flight then return end
    local p,o=Game.GetActivePlayer(),shown
    if not positive and mode~="buy" then close(); return end
    if mode=="sell" then
        local n,u=price(),selected(p)
        if not n or not u or eligible(p,o.b,u) then return end
        local terms=snapshot(p,o.b,u,n)
        send(p,BASE+o.b*100000+n,terms.token)
    elseif mode=="own" then send(p,CANCEL+p,o.token)
    else
        if positive and (Players[p]:GetGold()<o.price or not unitFor(o)) then return end
        send(p,(positive and YES or NO)+o.s,o.token)
    end
end
local lastError
local function protect(f)
    local ok,err=pcall(f)
    if not ok and err~=lastError then
        lastError=err
        log("UI error " .. tostring(err))
        Events.GameplayAlertMessage("Arms Trading - interface unavailable. Check Lua.log.")
    end
end
local function bind(c,f)
    c:RegisterCallback(Mouse.eLClick,function() protect(f) end)
end
bind(Sell,sell)
bind(Inbox,review)
bind(C.Confirm,function() reply(true) end)
bind(C.Reject,function() reply(false) end)
ContextPtr:SetInputHandler(function(msg,k)
    if shown and msg==KeyEvents.KeyDown and k==Keys.VK_ESCAPE then close(); return true end
    return false
end)
ContextPtr:SetUpdate(function(dt)
    if flight then
        flight.age=flight.age+dt
        if flight.age>=8 then
            local p=flight.p
            flight=nil
            notify(p,p,"No confirmation. Check the offer and treasury before retrying.")
        end
    end
    elapsed=elapsed+dt
    if elapsed>=0.3 and not handling then elapsed=0; protect(refresh) end
end)
Events.GameplaySetActivePlayer.Add(function() close(); protect(refresh) end)
log("Loaded")
