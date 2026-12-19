-- Territorial Expansion | DLL-VMC 92. No plot ownership, gold or culture writes.
local C,MAX=Controls,GameDefines.MAX_MAJOR_CIVS
local AUTO=-2
local RANGE=GameDefines.MAXIMUM_ACQUIRE_PLOT_DISTANCE or 5
local function yes(v) return v==true or v==1 end
local function log(s) print("[C5UTE1] "..s) end
local function tell(i,s) if i==Game.GetActivePlayer() then Events.GameplayAlertMessage(s) end end
local function cityKey(i,c)
    return table.concat({"C5UTE1",i,c:GetID(),c:GetX(),c:GetY(),c:GetGameTurnFounded()},"_")
end
local store
local function db() store=store or Modding.OpenSaveData();return store end
-- The DLL asks once per candidate. Limit save reads to once per city per
-- turn and invalidate immediately after any local or remote order.
local cache,cacheTurn={}
local function state(i,c)
    local turn=Game.GetGameTurn()
    if cacheTurn~=turn then cache={};cacheTurn=turn end
    local k=cityKey(i,c)
    local raw=cache[k]
    if raw==nil then raw=db().GetValue(k) or "";cache[k]=raw end
    if raw==nil or raw=="" then return AUTO,-1,0 end
    local a,b,v=tostring(raw):match("^(%-?%d+):(%-?%d+):(%d+)$")
    if not a then return AUTO,-1,0 end
    -- Older saves used -1 for an unticked city without a target.
    -- Keep its revision and any real plot index (including plot zero).
    local n=tonumber(a)
    return n<0 and AUTO or n,tonumber(b),tonumber(v)
end
local function save(i,c,n,seq)
    local k=cityKey(i,c)
    local raw=table.concat({n,n>=0 and c:GetJONSCultureLevel() or -1,seq+1},":")
    cache[k]=nil
    db().SetValue(k,raw)
    assert(db().GetValue(k)==raw,"Save write failed")
end
local function player(i)
    local p=i and i>=0 and i<MAX and Players[i]
    if p and p:IsAlive() and p:IsHuman() then return p end
end
local function available(i,c)
    return c and c:GetOwner()==i and not yes(c:IsPuppet()) and not yes(c:IsRazing()) and not yes(c:IsResistance())
end
-- Never consult local UI visibility when deciding a border for another player.
local function eligible(i,c,t)
    if not t or t:GetOwner()~=-1 or yes(t:IsCity()) then return false end
    local x,y=t:GetX(),t:GetY()
    if Map.PlotDistance(c:GetX(),c:GetY(),x,y)>RANGE or not yes(t:IsRevealed(Players[i]:GetTeam(),false)) then return false end
    for d=0,5 do
        local q=Map.PlotDirection(x,y,d)
        if q and q:GetOwner()==i and q:GetCityPurchaseID()==c:GetID() then return true end
    end
    return false
end
local function plot(n)
    if n and n>=0 and n<Map.GetNumPlots() then return Map.GetPlotByIndex(n) end
end
-- Validate the requested plot through the non-random native shortlist before
-- accepting a selection. Never call GetNextBuyablePlot from Lua (shared RNG).
local trial
local function allow(i,id,x,y)
    if trial and trial.i==i and trial.id==id then
        trial.called=true
        return trial.x==x and trial.y==y
    end
    local p=player(i)
    if not p then return true end
    local c=p:GetCityByID(id)
    if not available(i,c) then return true end
    local n,level=state(i,c)
    -- VMC increments the culture level immediately before choosing a plot.
    -- Leave normal previews, purchase prices and all other levels untouched.
    if n<0 or c:GetJONSCultureLevel()~=level+1 then return true end
    local t=plot(n)
    if not eligible(i,c,t) then return true end
    return x==t:GetX() and y==t:GetY()
end
local warned
GameEvents.CityCanAcquirePlot.Add(function(...)
    local ok,val=pcall(allow,...)
    if ok then return val end
    if not warned then log("Order error "..tostring(val));warned=true end
    return true
end)
local function native(i,c,t)
    local q={i=i,id=c:GetID(),x=t:GetX(),y=t:GetY()}
    trial=q
    local ok,first=pcall(function() return c:GetBuyablePlotList() end)
    trial=nil
    return ok and q.called and first and first:GetPlotIndex()==t:GetPlotIndex()
end
local function guarded(fn)
    return function(...)
        local ok,err=pcall(fn,...)
        if not ok then log("Order error "..tostring(err)) end
    end
end
GameEvents.CityBoughtPlot.Add(guarded(function(i,id,x,y,gold,culture)
    local p=player(i)
    local c=p and p:GetCityByID(id)
    if not c then return end
    local n,level,v=state(i,c)
    local t=plot(n)
    if n>=0 and (yes(culture) or c:GetJONSCultureLevel()>level or not t or t:GetOwner()~=-1) then save(i,c,AUTO,v) end
end))
GameEvents.CityCaptureComplete.Add(guarded(function(old,capital,x,y,new)
    local p=Map.GetPlot(x,y)
    local c=p and p:GetPlotCity()
    if c and c:GetOwner()==new and player(new) then
        local n,_,v=state(new,c)
        if n~=AUTO then save(new,c,AUTO,v) end
    end
end))
-- Network orders use the same city message mechanism as Emergency Powers.
-- Preserve the full raw key. Checksum covers owner, city, turn, level and revision.
local function checksum(i,c,n,raw)
    local _,_,v=state(i,c)
    local s=table.concat({cityKey(i,c),Game.GetGameTurn(),c:GetJONSCultureLevel(),v,n,raw},"/")
    local h=73
    for j=1,#s do h=(h*131+s:byte(j))%2147483629 end
    return h
end
local function execute(i,c,n,token,name)
    local p=player(i)
    if not p or not p:IsTurnActive() or not available(i,c) or (n<0 and n~=AUTO) or checksum(i,c,n,name)~=token then return false end
    local _,_,v=state(i,c)
    if n>=0 then
        local target=plot(n)
        if not eligible(i,c,target) or not native(i,c,target) then
            tell(i,"Tile unavailable. Your previous choice is unchanged.")
            return false
        end
    end
    save(i,c,n,v)
    log("Choice "..Game.GetGameTurn().." "..i.." "..c:GetID().." "..n)
    return true
end
local flight,handling,picking,other
local function finish()
    flight=nil
    LuaEvents.C5UCityDialog("C5TE1",false)
end
local function accepted(i,c,ok)
    if ok and i==Game.GetActivePlayer() and picking==cityKey(i,c) then
        picking=nil
    end
end
local function receive(i,c)
    local raw=c:GetNameKey() or ""
    if raw:sub(1,5)~="C5TE1" then return end
    local n,sig,name,check=raw:match("^C5TE1P(%-?%d+)T(%d+)N(.+)Z(%d+)$")
    if not name or #n>9 or #sig>10 or #name>64 then return end
    local h=53
    local b="C5TE1P"..n.."T"..sig.."N"..name
    for k=1,#b do h=(h*131+b:byte(k))%65521 end
    if tostring(h)~=check then return end
    if flight and flight.raw==raw then finish() end
    c:SetName(name,false)
    assert(c:GetNameKey()==name,"Could not restore city name")
    n=tonumber(n)
    accepted(i,c,execute(i,c,n,tonumber(sig),name))
end
local function net() return yes(Game.IsNetworkMultiPlayer()) end
local function poll()
    if handling or not net() then return end
    handling=true
    guarded(function()
        for i=0,MAX-1 do
            local p=player(i)
            if p then for c in p:Cities() do receive(i,c) end end
        end
    end)()
    handling=false
end
local function active()
    if not yes(UI.IsCityScreenUp()) or yes(UI.IsCityScreenViewingMode()) or other then return end
    local i=Game.GetActivePlayer()
    local p=player(i)
    local c=UI.GetHeadSelectedCity()
    if p and p:IsTurnActive() and available(i,c) then return i,c,cityKey(i,c) end
end
local function send(i,c,n)
    if flight or other then return end
    local name=c:GetNameKey() or ""
    local sig=checksum(i,c,n,name)
    if not net() then accepted(i,c,execute(i,c,n,sig,name));return end
    if not Network.SendRenameCity or #name==0 or #name>64 or name:match("^C5%u%u1") then
        tell(i,"Wait for pending city orders or check the city name.");return
    end
    local b="C5TE1P"..n.."T"..sig.."N"..name
    local h=53
    for k=1,#b do h=(h*131+b:byte(k))%65521 end
    local raw=b.."Z"..h
    flight={raw=raw,age=0,i=i}
    LuaEvents.C5UCityDialog("C5TE1",true)
    local ok,val=pcall(Network.SendRenameCity,c:GetID(),raw)
    if not ok or val==false then finish();tell(i,"Tile order not sent.");return end
    poll()
end

-- Keep the picker inside the city interface. Never take over purchase mode.
local row,stack,bound,layout,refresh
local pins={}
local function clearPins(used)
    for j=(used or 0)+1,#pins do
        pins[j].Pin:SetHide(true)
        pins[j].key=nil
    end
end
local function resize(height)
    if layout==height then return end
    layout=height
    if stack then
        stack:CalculateSize()
        stack:ReprocessAnchoring()
        local right=ContextPtr:LookUpControl("/InGame/CityView/RightStack")
        local scroll=ContextPtr:LookUpControl("/InGame/CityView/ScrollPanel")
        if right then right:CalculateSize();right:ReprocessAnchoring() end
        if scroll then scroll:CalculateInternalSize();scroll:ReprocessAnchoring() end
        Events.SerialEventCityScreenDirty()
    end
end
-- Replace the purple automatic preview only in this local city view.
-- Do not narrow the DLL shortlist outside the actual growth event.
local shown,dirty=nil,true
local function highlight(t,on)
    Events.SerialEventHexHighlight(ToHexFromGrid(Vector2(t:GetX(),t:GetY())),on,Vector4(1,0,1,1))
end
local function preview(c,t)
    if not (ToHexFromGrid and Vector2 and Vector4) then return end
    local n=t and t:GetPlotIndex() or nil
    if shown==n and (not n or not dirty) then return end
    if shown and shown~=n then highlight(plot(shown),false) end
    shown=n
    dirty=false
    if c then
        for _,q in ipairs({c:GetBuyablePlotList()}) do highlight(q,not t) end
        if t then highlight(t,true) end
    end
end
local function hide()
    preview(yes(UI.IsCityScreenUp()) and UI.GetHeadSelectedCity() or nil,nil)
    picking,bound=nil,nil
    clearPins()
    if row then row.Row:SetHide(true);C.Fallback:SetHide(true);resize(0) end
end
local function purchase()
    return UI.GetInterfaceMode()==InterfaceModeTypes.INTERFACEMODE_PURCHASE_PLOT
end
local function setup()
    if row then return end
    local view=ContextPtr:LookUpControl("/InGame/CityView")
    stack=ContextPtr:LookUpControl("/InGame/CityView/WorkerManagementBox") or (view and view:LookUpControl("WorkerManagementBox"))
    local r={}
    ContextPtr:BuildInstanceForControl("C5UTileRow",r,stack or C.Fallback)
    r.Choose:RegisterCallback(Mouse.eLClick,guarded(function()
        local i,c,k=active()
        if not c or k~=bound or flight or purchase() then return end
        if picking==k then picking=nil else picking=k end
        refresh()
    end))
    row=r
end
local function pin(j,k,t,selected)
    local slot=pins[j]
    if not slot then
        slot={}
        ContextPtr:BuildInstanceForControl("C5UTilePin",slot,C.TileLayer)
        pins[j]=slot
        slot.Pick:RegisterCallback(Mouse.eLClick,guarded(function()
            local i,c,key=active()
            if not c or flight or key~=bound or key~=slot.key or key~=picking or purchase() then return end
            local n=state(i,c)
            if eligible(i,c,plot(slot.n)) then
                send(i,c,n==slot.n and AUTO or slot.n)
            end
            refresh()
        end))
    end
    slot.key,slot.n=k,t:GetPlotIndex()
    local x,y,z=GridToWorld(t:GetX(),t:GetY())
    slot.Pin:SetWorldPositionVal(x,y,z+35)
    slot.Symbol:SetText(selected and "[COLOR_POSITIVE_TEXT]X[ENDCOLOR]" or "[ICON_CULTURE]")
    slot.Pick:SetHide(picking~=k)
    slot.Pick:SetToolTipString(selected and "Clear the next tile. The city will choose automatically." or "Choose this tile for the next border growth. No gold cost.")
    slot.Pin:SetHide(false)
end
-- Visit hex neighbours rather than assuming the map is rectangular or wraps.
local function candidates(i,c,k,n)
    local origin=Map.GetPlot(c:GetX(),c:GetY())
    local front,seen,count={origin},{[origin:GetPlotIndex()]=true},0
    for radius=1,RANGE do
        local nextRing={}
        for _,q in ipairs(front) do
            for d=0,5 do
                local t=Map.PlotDirection(q:GetX(),q:GetY(),d)
                if t and not seen[t:GetPlotIndex()] then
                    local idx=t:GetPlotIndex()
                    seen[idx]=true
                    nextRing[#nextRing+1]=t
                    if eligible(i,c,t) then count=count+1;pin(count,k,t,idx==n) end
                end
            end
        end
        front=nextRing
    end
    clearPins(count)
    return count
end
refresh=function()
    local i,c,k=active()
    if not c or purchase() then hide();return end
    if bound~=k then clearPins();picking=nil;bound=k end
    setup()
    local n,l=state(i,c)
    row.Row:SetHide(false)
    C.Fallback:SetHide(stack~=nil)
    row.Choose:SetDisabled(flight~=nil)
    resize(34)
    local t=plot(n)
    local valid=t and l==c:GetJONSCultureLevel() and eligible(i,c,t)
    preview(c,valid and t or nil)
    if flight or (stack and stack:IsHidden()) then clearPins();return end
    if picking==k then
        local count=candidates(i,c,k,valid and n or AUTO)
        row.Choose:SetText(count==0 and "No tiles available" or "Done choosing")
    else
        if valid then pin(1,k,t,true);clearPins(1) else clearPins() end
        row.Choose:SetText(valid and "Change next tile" or "Choose next tile")
    end
    row.Choose:SetToolTipString("Click a culture icon to mark your next tile. Click the green X while choosing to clear it. If no valid tile is marked, the city decides.")
end
LuaEvents.C5UCityDialog.Add(function(who,on)
    if who~="C5TE1" then
        if on then other=who;hide() elseif who==other then other=nil end
    end
end)
Events.SerialEventCityInfoDirty.Add(poll)
Events.SerialEventCityScreenDirty.Add(function() dirty=true;poll() end)
Events.SerialEventCityHexHighlightDirty.Add(function() dirty=true end)
Events.SerialEventEnterCityScreen.Add(guarded(refresh))
Events.SerialEventExitCityScreen.Add(guarded(hide))
ContextPtr:SetInputHandler(function(msg,key)
    if picking and msg==KeyEvents.KeyDown and key==Keys.VK_ESCAPE then
        picking=nil;guarded(refresh)();return true
    end
    return false
end)
local elapsed=0
ContextPtr:SetUpdate(guarded(function(dt)
    elapsed=elapsed+dt
    if elapsed<0.25 then return end
    poll()
    if flight then
        flight.age=flight.age+elapsed
        if flight.age>8 then
            tell(flight.i,"No confirmation. Check your city's border selection.")
            log("No echo");finish()
        end
    end
    elapsed=0
    if bound or yes(UI.IsCityScreenUp()) then refresh() end
end))
