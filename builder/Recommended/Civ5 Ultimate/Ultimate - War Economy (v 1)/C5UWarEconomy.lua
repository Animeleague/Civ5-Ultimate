-- Independent city panel. UI callbacks only originate orders. On network
-- games each peer restores the city name before revalidating the order.
local C,MAX=Controls,GameDefines.MAX_MAJOR_CIVS
local function yes(v) return v==true or v==1 end
local function tell(i,text)
    if Game.GetActivePlayer()==i then Events.GameplayAlertMessage(text) end
end
local function log(text) print("[C5WE1] "..text) end
local store
local function db() store=store or Modding.OpenSaveData();return store end
local function read(k) return tostring(db().GetValue(k) or "") end
local function write(k,s)
    db().SetValue(k,s)
    assert(read(k)==s,"Save write failed")
end
local function guard(fn)
    return function(...)
        local ok,err=pcall(fn,...)
        if not ok then log("Order error "..tostring(err)) end
    end
end
-- War Economy | all state changes run on the owner and on each peer.
local tag,title="C5WE1","War Economy"
local marker=GameInfoTypes.BUILDING_C5U_WAR_ECONOMY
local function key(i) return "C5UWE1_"..i end
local function state(i)
    local raw=read(key(i))
    if raw=="" then return false,0 end
    local flag,deadline=raw:match("^([01]):(%d+)$")
    assert(flag and tonumber(deadline),"Invalid War Economy record")
    return flag=="1",tonumber(deadline)
end
local function quote(i,p,c)
    if not marker or marker<0 then return nil,"War Economy data missing." end
    local active,deadline=state(i)
    local wait=deadline-Game.GetGameTurn()
    local label=active and "War Economy ON" or title
    if wait>0 then
        return nil,(active and "Minimum term" or "Cooldown").." ends on turn "..deadline..".",label
    end
    local description=active and "Restore normal production, science and culture across your empire."
        or "Apply these modifiers in every city, including new cities."
    local terms=active and "You cannot reactivate for 10 turns." or "Minimum 10 turns. Remains active until you switch it off."
    return {code=active and 2 or 1,stamp=deadline,label=label,
      heading=active and "End War Economy?" or "Enact War Economy?",
      sub="Empire-wide   [ICON_BULLET]   No gold cost",
      body=description.."[NEWLINE][NEWLINE][COLOR_POSITIVE_TEXT]+25% military unit production[ENDCOLOR][NEWLINE][COLOR_WARNING_TEXT]-25% science and culture[ENDCOLOR]",
      footer=terms.."[NEWLINE]"..(active and "Available again" or "Earliest end").." on turn "..(Game.GetGameTurn()+10)..".",
      button=active and "End War Economy" or "Enact War Economy"},nil,label
end
local function setCity(c,want)
    if c:GetNumRealBuilding(marker)~=want then
        c:SetNumRealBuilding(marker,want)
        assert(c:GetNumRealBuilding(marker)==want,"City rejected War Economy modifier")
    end
end
local function apply(i,p,c,q)
    local old=read(key(i))
    local want=q.code==1 and 1 or 0
    local changed={}
    local ok,err=pcall(function()
        for city in p:Cities() do
            local before=city:GetNumRealBuilding(marker)
            if before~=want then
                changed[#changed+1]={city,before}
                setCity(city,want)
            end
        end
        write(key(i),want..":"..(Game.GetGameTurn()+10))
    end)
    if not ok then
        for j=#changed,1,-1 do
            local pair=changed[j]
            pcall(setCity,pair[1],pair[2])
        end
        if read(key(i))~=old then write(key(i),old) end
        error(err)
    end
    tell(i,want==1 and "War Economy is active in every city." or "War Economy ended. Cooldown started.")
end
local function refreshCities(i)
    local p=Players[i]
    if marker and marker>=0 and i>=0 and i<MAX and p and p:IsAlive() then
        local want=state(i) and 1 or 0
        for c in p:Cities() do setCity(c,want) end
    end
end
GameEvents.PlayerCityFounded.Add(guard(refreshCities))
GameEvents.CityCaptureComplete.Add(guard(function(old,capital,x,y,new)
    local plot=Map.GetPlot(x,y)
    local city=plot and plot:GetPlotCity()
    if marker and marker>=0 and city then
        local i=city:GetOwner()
        setCity(city,i>=0 and i<MAX and state(i) and 1 or 0)
    end
end))
GameEvents.PlayerDoTurn.Add(guard(refreshCities))

local opened,flight,elapsed,busy,other=nil,nil,0,false,nil
local function eligible(i)
    local p=i and i>=0 and i<MAX and Players[i]
    if p and p:IsAlive() and p:IsHuman() and p:IsTurnActive() then return p end
end
local function active()
    if not yes(UI.IsCityScreenUp()) or yes(UI.IsCityScreenViewingMode()) then return end
    local i=Game.GetActivePlayer()
    local p=eligible(i)
    local c=UI.GetHeadSelectedCity()
    if p and c and c:GetOwner()==i then return i,p,c end
end
local function net() return yes(Game.IsNetworkMultiPlayer()) end
local function token(i,c,q)
    local h=199
    for _,x in ipairs({i,c:GetID(),c:GetX(),c:GetY(),c:GetGameTurnFounded(),Game.GetGameTurn(),q.code,q.stamp,q.serial or 0}) do
        h=(h*65599+x+101)%2147483629
    end
    return h+1
end
local function execute(i,c,code,sig)
    local p=eligible(i)
    if not p or c:GetOwner()~=i then return end
    local q,reason=quote(i,p,c)
    if not q or q.code~=code or token(i,c,q)~=sig then
        tell(i,reason or "Order expired. Review the city again.")
        return
    end
    apply(i,p,c,q)
    log("Applied "..Game.GetGameTurn().." "..i.." "..c:GetID().." "..code)
    if Events.SerialEventCityInfoDirty then Events.SerialEventCityInfoDirty() end
    if Events.SerialEventGameDataDirty then Events.SerialEventGameDataDirty() end
end
-- Same transport as Emergency Powers. Bind the checksum to the plot,
-- preserve localisation keys, and reserve a distinct prefix per action.
local function packet(c,code,sig,name)
    local body=tag..code.."T"..sig.."N"..name
    local h=c:GetX()*177+c:GetY()
    for k=1,#body do h=(h*131+body:byte(k))%65521 end
    return body.."Z"..h
end
local function receive(i,c)
    local raw=c:GetNameKey() or ""
    if raw:sub(1,5)~=tag then return end
    local code,sig,name=raw:match("^"..tag.."([12])T(%d+)N(.+)Z%d+$")
    if not name or #sig>10 or #name>64 then return end
    code,sig=tonumber(code),tonumber(sig)
    if packet(c,code,sig,name)~=raw then return end
    if flight and flight.raw==raw then flight=nil;if LuaEvents then LuaEvents.C5UCityDialog(tag,false) end end
    c:SetName(name,false)
    assert(c:GetNameKey()==name,"Could not restore city name")
    execute(i,c,code,sig)
end
local function poll()
    if busy or not net() then return end
    busy=true
    local ok,err=pcall(function()
        for i=0,MAX-1 do
            local p=Players[i]
            if p and p:IsAlive() and p:IsHuman() then
                for c in p:Cities() do receive(i,c) end
            end
        end
    end)
    busy=false
    if not ok then log("Order error "..tostring(err)) end
end
local function announce(on)
    if LuaEvents then LuaEvents.C5UCityDialog(tag,on) end
end
local function close()
    local wasOpen=opened
    opened=nil
    C.Panel:SetHide(true)
    C.Confirm:SetHide(true)
    C.Cancel:SetHide(true)
    if wasOpen and not flight then announce(false) end
end
local function unavailable(c)
    if not net() then return end
    local name=c:GetNameKey() or ""
    if not Network.SendRenameCity then return "Multiplayer command unavailable." end
    if #name==0 or #name>64 or name:match("^C5%u%u1[12]T%d+N") then return "Check the city name or wait for the other order." end
end
local function refresh()
    local i,p,c=active()
    if not i or other or flight then close();C.Action:SetHide(true);return end
    local q,why,label=quote(i,p,c)
    why=why or unavailable(c)
    if opened and (not q or why or opened.i~=i or token(i,c,q)~=opened.sig) then close() end
    C.Action:SetHide(opened~=nil or not label)
    if not label then return end
    C.Action:SetText(label)
    C.Action:SetDisabled(not q or why~=nil)
    C.Action:SetToolTipString(why or q and (q.heading.."[NEWLINE]"..q.body.."[NEWLINE]"..q.footer) or title)
end
local function open()
    local i,p,c=active()
    if not i or opened or other or flight or unavailable(c) then return end
    local q=quote(i,p,c)
    if not q then return end
    opened={i=i,code=q.code,sig=token(i,c,q)}
    announce(true)
    C.Heading:SetText(q.heading)
    C.Sub:SetText(q.sub)
    C.Body:SetText(q.body)
    C.Footer:SetText(q.footer)
    C.Confirm:SetText(q.button)
    C.Action:SetHide(true)
    C.Panel:SetHide(false)
    C.Cancel:SetHide(false)
    C.Confirm:SetHide(false)
end
local function confirm()
    refresh()
    local i,p,c=active()
    local q=opened
    if not q or not i or q.i~=i or other or flight then return end
    if not net() then
        close()
        execute(i,c,q.code,q.sig)
        refresh()
        return
    end
    local raw=packet(c,q.code,q.sig,c:GetNameKey())
    flight={raw=raw,age=0,i=i}
    close()
    local ok,result=pcall(Network.SendRenameCity,c:GetID(),raw)
    if not ok or result==false then
        flight=nil
        tell(i,"Could not send the order.")
    else poll() end
    if not flight then announce(false) end
end
local lastError
local function safe(fn)
    return function(...)
        local ok,err=pcall(fn,...)
        if not ok then
            close()
            C.Action:SetHide(true)
            if err~=lastError then log("UI error "..tostring(err));lastError=err end
        end
    end
end
if LuaEvents then
    LuaEvents.C5UCityDialog.Add(function(who,on)
        if who~=tag then
            if on then other=who;C.Action:SetHide(true) elseif other==who then other=nil end
        end
    end)
end
C.Action:RegisterCallback(Mouse.eLClick,safe(open))
C.Confirm:RegisterCallback(Mouse.eLClick,safe(confirm))
C.Cancel:RegisterCallback(Mouse.eLClick,safe(function() close();refresh() end))
ContextPtr:SetInputHandler(function(msg,key)
    if opened and msg==KeyEvents.KeyDown and key==Keys.VK_ESCAPE then close();return true end
    return false
end)
local update=safe(refresh)
ContextPtr:SetUpdate(function(dt)
    elapsed=elapsed+dt
    if elapsed<0.25 then return end
    local f=flight
    poll()
    if flight then
        flight.age=flight.age+elapsed
        if flight.age>8 then
            tell(flight.i,"Order unconfirmed. Check the city before trying again.")
            log("No echo")
            flight=nil
        end
    end
    if f and not flight then announce(false) end
    elapsed=0
    update()
end)
Events.SerialEventCityInfoDirty.Add(poll)
Events.SerialEventCityScreenDirty.Add(poll)
Events.SerialEventEnterCityScreen.Add(update)
Events.SerialEventExitCityScreen.Add(function() close();C.Action:SetHide(true) end)
Events.GameplaySetActivePlayer.Add(function() flight=nil;other=nil;close();announce(false);update() end)
log("Loaded")
